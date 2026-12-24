package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	Model   = "bekko-embedding-v1-a25m-q8"
	Dim     = 384
	Batch   = 16
	idleOff = 30 * time.Minute
)

var ErrNotInstalled = i18n.Errorf("chưa cài model embedding, chạy: kyuc model pull", "the embedding model is not installed, run: kyuc model pull")

type Engine struct {
	dir     string
	threads int
	mu      sync.Mutex
	cmd     *exec.Cmd
	exited  chan struct{}
	client  *http.Client
	idle    *time.Timer
	busy    int
	asking  atomic.Int32
}

func New(dir string, threads int) *Engine {
	e := &Engine{dir: dir, threads: threads}
	d := net.Dialer{}
	e.client = &http.Client{Timeout: 5 * time.Minute, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return d.DialContext(ctx, "unix", e.socket())
	}}}
	return e
}

func (e *Engine) socket() string { return filepath.Join(e.dir, "run", "llama.sock") }

func (e *Engine) Query(ctx context.Context, q string) ([]byte, error) {
	e.asking.Add(1)
	defer e.asking.Add(-1)
	v, err := e.embed(ctx, []string{q})
	if err != nil {
		return nil, err
	}
	return v[0], nil
}

func (e *Engine) Documents(ctx context.Context, docs []string) ([][]byte, error) {
	out := make([][]byte, len(docs))
	for i, d := range docs {
		if err := e.giveWay(ctx); err != nil {
			return nil, err
		}
		v, err := e.embed(ctx, []string{d})
		if err != nil {
			return nil, err
		}
		out[i] = v[0]
	}
	return out, nil
}

func (e *Engine) giveWay(ctx context.Context) error {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for e.asking.Load() > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
	return nil
}

func (e *Engine) embed(ctx context.Context, in []string) ([][]byte, error) {
	if err := e.acquire(ctx); err != nil {
		return nil, err
	}
	defer e.release()
	body, err := json.Marshal(map[string]any{"input": in})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://llama/v1/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return nil, fmt.Errorf("llama-server %d: %s", res.StatusCode, msg)
	}
	var out struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, err
	}
	vecs := make([][]byte, len(in))
	for _, d := range out.Data {
		if d.Index < 0 || d.Index >= len(in) || len(d.Embedding) != Dim {
			return nil, i18n.Errorf("llama-server trả vector %d chiều ở vị trí %d", "llama-server returned a vector with %d dimensions at position %d", len(d.Embedding), d.Index)
		}
		vecs[d.Index] = quantize(d.Embedding)
	}
	for _, v := range vecs {
		if v == nil {
			return nil, i18n.Errorf("llama-server trả thiếu vector", "llama-server returned too few vectors")
		}
	}
	return vecs, nil
}

func (e *Engine) acquire(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.idle != nil {
		e.idle.Stop()
	}
	if !e.running() {
		if err := e.start(ctx); err != nil {
			return err
		}
	}
	e.busy++
	return nil
}

func (e *Engine) release() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.busy--
	if e.busy == 0 {
		e.idle = time.AfterFunc(idleOff, func() {
			e.mu.Lock()
			defer e.mu.Unlock()
			if e.busy == 0 {
				e.stop()
			}
		})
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

func (e *Engine) start(ctx context.Context) error {
	if !Installed(e.dir) {
		return ErrNotInstalled
	}
	_ = os.Remove(e.socket())
	log, err := os.Create(filepath.Join(e.dir, "log", "llama.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	cmd := exec.CommandContext(context.WithoutCancel(ctx), serverPath(e.dir), "-m", modelPath(e.dir), "--embeddings", "--pooling", "mean",
		"-c", "2048", "-b", "2048", "-ub", "2048", "-np", "1", "--no-warmup", "-t", strconv.Itoa(e.threads), "--host", e.socket(), "--offline")
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, 15)
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	e.cmd, e.exited = cmd, exited
	deadline := time.After(60 * time.Second)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			e.stop()
			return ctx.Err()
		case <-exited:
			return i18n.Errorf("llama-server dừng ngay khi chạy, xem %s", "llama-server stopped right after starting, see %s", log.Name())
		case <-deadline:
			e.stop()
			return i18n.Errorf("llama-server không sẵn sàng sau 60 giây", "llama-server was not ready after 60 seconds")
		case <-tick.C:
			if e.healthy(ctx) {
				return nil
			}
		}
	}
}

func (e *Engine) healthy(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://llama/health", nil)
	if err != nil {
		return false
	}
	res, err := e.client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func (e *Engine) stop() {
	if !e.running() {
		return
	}
	_ = e.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-e.exited:
	case <-time.After(5 * time.Second):
		_ = e.cmd.Process.Kill()
		<-e.exited
	}
	e.client.CloseIdleConnections()
}

func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.idle != nil {
		e.idle.Stop()
	}
	e.stop()
}

func quantize(v []float32) []byte {
	var top float64
	for _, x := range v {
		top = max(top, math.Abs(float64(x)))
	}
	out := make([]byte, len(v))
	if top == 0 {
		return out
	}
	for i, x := range v {
		out[i] = byte(int8(math.Round(float64(x) / top * 127)))
	}
	return out
}

func Cosine(a, b []byte) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, na, nb int32
	for i := range a {
		x, y := int32(int8(a[i])), int32(int8(b[i]))
		dot += x * y
		na += x * x
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return float64(dot) / math.Sqrt(float64(na)*float64(nb))
}
