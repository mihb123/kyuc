package meili

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	index     = "chunks"
	startWait = 60 * time.Second
	taskWait  = 5 * time.Minute
)

var ErrNotInstalled = i18n.Errorf("chưa cài Meilisearch, chạy: kyuc model pull", "Meilisearch is not installed, run: kyuc model pull")

type Doc struct {
	ID      int64  `json:"id"`
	Text    string `json:"text"`
	Place   string `json:"place"`
	Role    string `json:"role"`
	Agent   string `json:"agent"`
	Session string `json:"session"`
	TS      int64  `json:"ts"`
}

type Query struct {
	Text   string `json:"q"`
	Filter []any  `json:"filter,omitempty"`
	Limit  int    `json:"limit"`
}

type endpoint struct{ url, key string }

type Engine struct {
	dir    string
	mu     sync.Mutex
	cmd    *exec.Cmd
	exited chan struct{}
	at     atomic.Pointer[endpoint]
	client *http.Client
}

func New(dir string) *Engine {
	return &Engine{dir: dir, client: &http.Client{Timeout: 30 * time.Second}}
}

var settings = map[string]any{
	"searchableAttributes": []string{"text"},
	"displayedAttributes":  []string{"id"},
	"filterableAttributes": []string{"place", "role", "agent", "session", "ts"},
	"rankingRules":         []string{"words", "typo", "proximity", "exactness", "ts:desc"},
	"typoTolerance":        map[string]any{"disableOnNumbers": true},
	"facetSearch":          false,
}

func (e *Engine) Open(ctx context.Context, stamp string) (string, error) {
	if err := e.ensure(ctx); err != nil {
		return "", err
	}
	have, err := e.stamp(ctx)
	if err != nil {
		return "", err
	}
	if have != "" && have == stamp {
		return have, nil
	}
	if have != "" {
		if err := e.task(ctx, http.MethodDelete, "/indexes/"+index, nil); err != nil {
			return "", err
		}
	}
	if err := e.task(ctx, http.MethodPost, "/indexes", map[string]string{"uid": index, "primaryKey": "id"}); err != nil {
		return "", err
	}
	if err := e.task(ctx, http.MethodPatch, "/indexes/"+index+"/settings", settings); err != nil {
		return "", err
	}
	return e.stamp(ctx)
}

func (e *Engine) stamp(ctx context.Context) (string, error) {
	var v struct {
		CreatedAt string `json:"createdAt"`
	}
	err := e.call(ctx, http.MethodGet, "/indexes/"+index, nil, &v)
	var api *apiError
	if errors.As(err, &api) && api.Code == "index_not_found" {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	rules, err := json.Marshal(settings)
	return fmt.Sprintf("%s %s %08x", tag, v.CreatedAt, crc32.ChecksumIEEE(rules)), err
}

func (e *Engine) Update(ctx context.Context, put []Doc, gone []int64) error {
	if err := e.ensure(ctx); err != nil {
		return err
	}
	if len(gone) > 0 {
		if err := e.task(ctx, http.MethodPost, "/indexes/"+index+"/documents/delete-batch", gone); err != nil {
			return err
		}
	}
	if len(put) == 0 {
		return nil
	}
	return e.task(ctx, http.MethodPost, "/indexes/"+index+"/documents", put)
}

func (e *Engine) Search(ctx context.Context, q Query) ([]int64, error) {
	if err := e.ensure(ctx); err != nil {
		return nil, err
	}
	var out struct {
		Hits []struct {
			ID int64 `json:"id"`
		} `json:"hits"`
	}
	in := struct {
		Query
		Strategy string `json:"matchingStrategy"`
	}{q, "frequency"}
	if err := e.call(ctx, http.MethodPost, "/indexes/"+index+"/search", in, &out); err != nil {
		return nil, err
	}
	ids := make([]int64, len(out.Hits))
	for i, h := range out.Hits {
		ids[i] = h.ID
	}
	return ids, nil
}

type apiError struct {
	Status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *apiError) Error() string {
	return fmt.Sprintf("meilisearch %d: %s", e.Status, e.Message)
}

func (e *Engine) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	at := e.at.Load()
	req, err := http.NewRequestWithContext(ctx, method, at.url+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+at.key)
	res, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		bad := &apiError{Status: res.StatusCode}
		_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(bad)
		return bad
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (e *Engine) task(ctx context.Context, method, path string, in any) error {
	ctx, cancel := context.WithTimeout(ctx, taskWait)
	defer cancel()
	var t struct {
		UID int64 `json:"taskUid"`
	}
	if err := e.call(ctx, method, path, in, &t); err != nil {
		return err
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		var v struct {
			Status string    `json:"status"`
			Error  *apiError `json:"error"`
		}
		if err := e.call(ctx, http.MethodGet, fmt.Sprintf("/tasks/%d", t.UID), nil, &v); err != nil {
			return err
		}
		switch v.Status {
		case "succeeded":
			return nil
		case "failed", "canceled":
			if v.Error == nil {
				v.Error = &apiError{Message: v.Status}
			}
			return v.Error
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func (e *Engine) running() bool {
	if e.cmd == nil {
		return false
	}
	select {
	case <-e.exited:
		return false
	default:
		return true
	}
}

func (e *Engine) ensure(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running() {
		return nil
	}
	return e.start(ctx)
}

func (e *Engine) start(ctx context.Context) error {
	if !Installed(e.dir) {
		return ErrNotInstalled
	}
	addr, err := freeAddr(ctx)
	if err != nil {
		return err
	}
	key := make([]byte, 24)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	at := &endpoint{"http://" + addr, hex.EncodeToString(key)}
	e.at.Store(at)
	if err := os.MkdirAll(filepath.Join(e.dir, "log"), 0o700); err != nil {
		return err
	}
	log, err := os.OpenFile(filepath.Join(e.dir, "log", "meili.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	home := filepath.Join(e.dir, "meili")
	cmd := exec.CommandContext(context.WithoutCancel(ctx), binary(e.dir), "--db-path", filepath.Join(home, "data-"+tag), "--dump-dir", filepath.Join(home, "dumps"),
		"--snapshot-dir", filepath.Join(home, "snapshots"), "--http-addr", addr, "--env", "production", "--no-analytics", "--log-level", "WARN",
		"--max-indexing-memory", "256MiB", "--max-indexing-threads", "2")
	cmd.Dir = home
	cmd.Env = append(os.Environ(), "MEILI_MASTER_KEY="+at.key)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, 10)
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	e.cmd, e.exited = cmd, exited
	deadline := time.After(startWait)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			e.stop()
			return ctx.Err()
		case <-exited:
			return i18n.Errorf("Meilisearch dừng ngay khi chạy, xem %s", "Meilisearch stopped right after starting, see %s", log.Name())
		case <-deadline:
			e.stop()
			return i18n.Errorf("Meilisearch không sẵn sàng sau %s", "Meilisearch was not ready after %s", startWait)
		case <-tick.C:
			var v any
			if e.call(ctx, http.MethodGet, "/health", nil, &v) == nil {
				return nil
			}
		}
	}
}

func freeAddr(ctx context.Context) (string, error) {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	return ln.Addr().String(), ln.Close()
}

func (e *Engine) stop() {
	if !e.running() {
		return
	}
	_ = e.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-e.exited:
	case <-time.After(10 * time.Second):
		_ = e.cmd.Process.Kill()
		<-e.exited
	}
	e.client.CloseIdleConnections()
}

func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stop()
}
