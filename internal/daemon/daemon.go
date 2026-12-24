package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/ingest"
	"github.com/mihb123/kyuc/internal/meili"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/worker"
)

const (
	scanEvery = 15 * time.Second
	pushWait  = time.Second
	pushRetry = 30 * time.Second
	pushEvery = 10 * time.Minute
)

type server struct {
	st   *store.Store
	cfg  config.Config
	in   *ingest.Ingester
	em   *embed.Engine
	find *meili.Engine
	mu   sync.Mutex

	wake, wakeFind, wakeFine chan struct{}

	hub *worker.Hub

	push    func(context.Context) error
	pushing sync.Mutex
	asked   chan chan struct{}
	dirty   atomic.Bool
	pushAt  time.Time
	pushed  time.Time
}

func Lock() (io.Closer, error) {
	f, err := os.OpenFile(filepath.Join(config.DataDir(), "run", "daemon.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, errors.Join(i18n.Errorf("kyuc serve đang chạy rồi", "kyuc serve is already running"), f.Close())
	}
	return f, nil
}

func Run(ctx context.Context, st *store.Store, cfg config.Config, in *ingest.Ingester, push func(context.Context) error, central *worker.Source) error {
	if err := os.MkdirAll(filepath.Join(config.DataDir(), "log"), 0o700); err != nil {
		return err
	}
	s := &server{st: st, cfg: cfg, in: in, em: embed.New(config.DataDir(), cfg.Threads), find: meili.New(config.DataDir()),
		wake: make(chan struct{}, 1), wakeFind: make(chan struct{}, 1), wakeFine: make(chan struct{}, 1), hub: worker.NewHub(), asked: make(chan chan struct{}), push: push}
	defer s.em.Close()
	defer s.find.Close()
	_ = os.Remove(config.Socket())
	ln, err := (&net.ListenConfig{}).Listen(ctx, "unix", config.Socket())
	if err != nil {
		return err
	}
	if err := os.Chmod(config.Socket(), 0o600); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	wg.Go(func() { s.scanLoop(ctx) })
	wg.Go(func() { s.sendLoop(ctx) })
	if cfg.EmbeddingOn() {
		wg.Go(func() { s.embedLoop(ctx) })
		wg.Go(func() { s.fineLoop(ctx) })
		wg.Go(func() { s.work(ctx, central) })
	}
	wg.Go(func() { s.findLoop(ctx) })
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sync", s.handleSync)
	mux.HandleFunc("POST /embed", s.handleEmbed)
	mux.HandleFunc("POST /find", s.handleFind)
	s.gpuRoutes(mux)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	slog.Info("kyuc serve", "socket", config.Socket(), "embedding", cfg.EmbeddingOn())
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *server) sync(ctx context.Context) (ingest.Stats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.in.Run(ctx)
	if st.Files > 0 || st.Linked > 0 {
		s.dirty.Store(true)
	}
	if st.Messages > 0 {
		slog.Info(i18n.T("nạp", "loaded"), "files", st.Files, "messages", st.Messages, "children", st.Linked)
		for _, c := range []chan struct{}{s.wake, s.wakeFind, s.wakeFine} {
			select {
			case c <- struct{}{}:
			default:
			}
		}
	}
	return st, err
}

func (s *server) send(ctx context.Context) {
	if !s.pushing.TryLock() {
		return
	}
	defer s.pushing.Unlock()
	if time.Now().Before(s.pushAt) || !s.dirty.Load() && time.Since(s.pushed) < pushEvery {
		return
	}
	s.dirty.Store(false)
	if err := s.push(ctx); err != nil {
		s.dirty.Store(true)
		if ctx.Err() == nil {
			slog.Warn(i18n.T("đẩy lên server trung tâm", "pushing to the central server failed"), "err", err)
			s.pushAt = time.Now().Add(pushRetry)
		}
		return
	}
	s.pushed = time.Now()
}

func (s *server) scanLoop(ctx context.Context) {
	tick := time.NewTicker(scanEvery)
	defer tick.Stop()
	var pruned time.Time
	for {
		if _, err := s.sync(ctx); err != nil && ctx.Err() == nil {
			slog.Error(i18n.T("nạp log", "reading logs failed"), "err", err)
		}
		s.send(ctx)
		if s.cfg.KeepDays > 0 && time.Since(pruned) > 24*time.Hour {
			pruned = time.Now()
			if err := s.st.Prune(ctx, pruned.AddDate(0, 0, -s.cfg.KeepDays).UnixMilli()); err != nil {
				slog.Error(i18n.T("xoá phiên quá hạn", "deleting expired sessions failed"), "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *server) embedLoop(ctx context.Context) {
	retry := time.NewTicker(time.Minute)
	defer retry.Stop()
	if err := s.st.UseModel(ctx, store.Light, embed.Model); err != nil {
		slog.Error(i18n.T("đổi model", "switching model failed"), "err", err)
		return
	}
	for {
		if done, err := s.st.LearnAccents(ctx); err != nil && ctx.Err() == nil {
			slog.Warn(i18n.T("học dấu", "learning accents failed"), "err", err)
		} else if done {
			slog.Info(i18n.T("đã học lại thống kê dấu", "relearned accent statistics"))
		}
		if err := s.fill(ctx, store.Light, embed.Batch, s.em.Documents); err != nil && ctx.Err() == nil {
			slog.Warn(i18n.T("tạo vector", "creating vectors failed"), "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-retry.C:
		}
	}
}

func (s *server) fill(ctx context.Context, sp store.Space, batch int, embedAll func(context.Context, []string) ([][]byte, error)) error {
	for ctx.Err() == nil {
		todo, err := s.st.PendingVectors(ctx, sp, batch)
		if err != nil || len(todo) == 0 {
			return err
		}
		ids, texts := make([]int64, len(todo)), make([]string, len(todo))
		for i, t := range todo {
			ids[i], texts[i] = t.ID, t.Text
		}
		vecs, err := embedAll(ctx, texts)
		if err != nil {
			return err
		}
		if err := s.st.SaveVectors(ctx, sp, ids, vecs); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (s *server) sendLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case done := <-s.asked:
			s.send(ctx)
			close(done)
		}
	}
}

func (s *server) awaitSend(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, pushWait)
	defer cancel()
	done := make(chan struct{})
	select {
	case s.asked <- done:
	case <-ctx.Done():
		return
	}
	select {
	case <-done:
	case <-ctx.Done():
	}
}

func (s *server) handleSync(w http.ResponseWriter, r *http.Request) {
	st, err := s.sync(context.WithoutCancel(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.awaitSend(r.Context())
	_ = json.NewEncoder(w).Encode(st)
}

func (s *server) handleEmbed(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.EmbeddingOn() {
		http.Error(w, i18n.T("embedding đang tắt trong config", "embedding is off in the config"), http.StatusServiceUnavailable)
		return
	}
	q, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	v, err := s.em.Query(r.Context(), string(q))
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write(v)
}

type Client struct{ http *http.Client }

func NewClient() *Client {
	d := net.Dialer{Timeout: time.Second}
	return &Client{&http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return d.DialContext(ctx, "unix", config.Socket())
	}}}}
}

func (c *Client) post(ctx context.Context, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://kyuc"+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		var op *net.OpError
		if errors.As(err, &op) && op.Op == "dial" {
			return nil, ErrDown
		}
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s", bytes.TrimSpace(b))
	}
	return b, nil
}

var ErrDown = i18n.Errorf("kyuc serve chưa chạy (systemctl --user start kyuc)", "kyuc serve is not running (systemctl --user start kyuc)")

func (c *Client) Sync(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := c.post(ctx, "/sync", nil)
	return err
}

func (c *Client) Query(ctx context.Context, q string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return c.post(ctx, "/embed", []byte(q))
}
