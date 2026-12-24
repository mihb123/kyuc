package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/worker"
)

const (
	gpuWait  = 12 * time.Second
	gpuRetry = 5 * time.Second
	maxWork  = 32 << 20
)

func (s *server) gpuRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /gpu/next", func(w http.ResponseWriter, r *http.Request) {
		var a worker.Ask
		if read(w, r, &a) {
			_ = json.NewEncoder(w).Encode(s.hub.Next(r.Context(), a))
		}
	})
	mux.HandleFunc("POST /gpu/done", func(w http.ResponseWriter, r *http.Request) {
		var v worker.Result
		if read(w, r, &v) {
			s.hub.Done(v)
			_, _ = io.WriteString(w, "{}")
		}
	})
	mux.HandleFunc("POST /gpu/do", func(w http.ResponseWriter, r *http.Request) {
		var j worker.Job
		if !read(w, r, &j) {
			return
		}
		v, err := s.hub.Do(r.Context(), j)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	})
	mux.HandleFunc("GET /gpu/live", func(w http.ResponseWriter, _ *http.Request) { _ = json.NewEncoder(w).Encode(s.hub.Live()) })
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxWork)).Decode(v); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func (s *server) work(ctx context.Context, central *worker.Source) {
	if !s.cfg.GPU {
		return
	}
	if !embed.GPUInstalled(config.DataDir()) {
		slog.Warn(embed.ErrNoGPU.Error())
		return
	}
	gpu := embed.NewGPU(config.DataDir())
	defer gpu.Close()
	var wg sync.WaitGroup
	wg.Go(func() { worker.Work(ctx, "local", s.hub.Source(), gpu) })
	if central != nil {
		wg.Go(func() { worker.Work(ctx, "central", *central, gpu) })
	}
	wg.Wait()
}

func (s *server) fineLoop(ctx context.Context) {
	for {
		wait := gpuRetry
		if s.hub.Live() {
			wait = time.Minute
			if err := s.finePending(ctx); err != nil && ctx.Err() == nil && !errors.Is(err, worker.ErrNone) {
				slog.Warn(i18n.T("tạo vector bằng GPU", "creating vectors on the GPU failed"), "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wakeFine:
		case <-time.After(wait):
		}
	}
}

func (s *server) finePending(ctx context.Context) error {
	if err := s.st.UseModel(ctx, store.Fine, embed.FineModel); err != nil {
		return err
	}
	return s.fill(ctx, store.Fine, embed.FineBatch, s.hub.Documents)
}

func (c *Client) do(ctx context.Context, j worker.Job) (worker.Result, error) {
	var r worker.Result
	ctx, cancel := context.WithTimeout(ctx, gpuWait)
	defer cancel()
	b, err := json.Marshal(j)
	if err != nil {
		return r, err
	}
	if b, err = c.post(ctx, "/gpu/do", b); err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

func (c *Client) Fine(ctx context.Context, q string) ([]byte, error) {
	r, err := c.do(ctx, worker.Job{Kind: worker.KindQuery, Query: q})
	if err == nil && len(r.Vectors) != 1 {
		err = worker.ErrNone
	}
	if err != nil {
		return nil, err
	}
	return r.Vectors[0], nil
}

func (c *Client) Rank(ctx context.Context, q string, docs []string) ([]float64, error) {
	r, err := c.do(ctx, worker.Job{Kind: worker.KindRank, Query: q, Docs: docs})
	return r.Scores, err
}

func (c *Client) GPU(ctx context.Context, op string, body []byte) (json.RawMessage, error) {
	return c.post(ctx, "/gpu/"+op, body)
}

func (c *Client) GPULive(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://kyuc/gpu/live", nil)
	if err != nil {
		return false
	}
	res, err := c.http.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var live bool
	return json.NewDecoder(res.Body).Decode(&live) == nil && live
}
