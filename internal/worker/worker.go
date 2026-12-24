package worker

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	KindQuery = "query"
	KindDocs  = "docs"
	KindRank  = "rank"

	poll    = 25 * time.Second
	grace   = 5 * time.Second
	docWait = 5 * time.Minute
	pause   = 15 * time.Second
)

var ErrNone = i18n.Errorf("không có máy GPU nào đang nối", "no GPU machine is connected")

type Job struct {
	ID    int64    `json:"id"`
	Kind  string   `json:"kind"`
	Query string   `json:"query,omitempty"`
	Docs  []string `json:"docs,omitempty"`
}

type Result struct {
	ID      int64     `json:"id"`
	Vectors [][]byte  `json:"vectors,omitempty"`
	Scores  []float64 `json:"scores,omitempty"`
	Error   string    `json:"error,omitempty"`
}

type Ask struct {
	Docs bool `json:"docs"`
}

type Hub struct {
	fast, slow chan Job
	next       atomic.Int64
	mu         sync.Mutex
	waiting    map[int64]chan Result
	polling    int
	busy       int
	left       time.Time
}

func NewHub() *Hub {
	return &Hub{fast: make(chan Job), slow: make(chan Job), waiting: map[int64]chan Result{}}
}

func (h *Hub) Live() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.polling > 0 || h.busy > 0 || time.Since(h.left) < grace
}

func (h *Hub) Next(ctx context.Context, a Ask) Job {
	queue := h.fast
	if a.Docs {
		queue = h.slow
	}
	h.mu.Lock()
	h.polling++
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.polling--
		h.left = time.Now()
	}()
	wait := time.NewTimer(poll)
	defer wait.Stop()
	select {
	case j := <-queue:
		return j
	case <-wait.C:
	case <-ctx.Done():
	}
	return Job{}
}

func (h *Hub) Done(r Result) {
	h.mu.Lock()
	c, ok := h.waiting[r.ID]
	delete(h.waiting, r.ID)
	h.mu.Unlock()
	if ok {
		c <- r
	}
}

func (h *Hub) Do(ctx context.Context, j Job) (Result, error) {
	if !h.Live() {
		return Result{}, ErrNone
	}
	j.ID = h.next.Add(1)
	got := make(chan Result, 1)
	h.mu.Lock()
	h.waiting[j.ID] = got
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.waiting, j.ID)
	}()
	queue := h.fast
	if j.Kind == KindDocs {
		queue = h.slow
	}
	select {
	case queue <- j:
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
	h.working(1)
	defer h.working(-1)
	select {
	case r := <-got:
		if r.Error != "" {
			return r, i18n.Errorf("máy GPU: %s", "GPU machine: %s", r.Error)
		}
		return r, nil
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}

func (h *Hub) working(n int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.busy += n
}

func (h *Hub) Documents(ctx context.Context, docs []string) ([][]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, docWait)
	defer cancel()
	r, err := h.Do(ctx, Job{Kind: KindDocs, Docs: docs})
	if err == nil && len(r.Vectors) != len(docs) {
		err = i18n.Errorf("máy GPU trả %d vector cho %d đoạn", "the GPU machine returned %d vectors for %d chunks", len(r.Vectors), len(docs))
	}
	return r.Vectors, err
}

type Source struct {
	Next func(context.Context, Ask) (Job, error)
	Done func(context.Context, Result) error
}

func (h *Hub) Source() Source {
	return Source{
		Next: func(ctx context.Context, a Ask) (Job, error) { return h.Next(ctx, a), ctx.Err() },
		Done: func(_ context.Context, r Result) error { h.Done(r); return nil },
	}
}

func Work(ctx context.Context, name string, src Source, gpu *embed.GPU) {
	var wg sync.WaitGroup
	for _, a := range []Ask{{}, {}, {Docs: true}} {
		wg.Go(func() { loop(ctx, name, src, gpu, a) })
	}
	wg.Wait()
}

func loop(ctx context.Context, name string, src Source, gpu *embed.GPU, a Ask) {
	broken := false
	for ctx.Err() == nil {
		j, err := src.Next(ctx, a)
		if err == nil && j.ID != 0 {
			err = src.Done(ctx, run(ctx, gpu, j))
		}
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			broken = false
			continue
		}
		if !broken && !a.Docs {
			slog.Warn(i18n.T("nhận việc GPU", "taking GPU work failed"), "from", name, "err", err)
		}
		broken = true
		select {
		case <-ctx.Done():
		case <-time.After(pause):
		}
	}
}

func run(ctx context.Context, gpu *embed.GPU, j Job) Result {
	r := Result{ID: j.ID}
	var err error
	switch j.Kind {
	case KindQuery:
		r.Vectors, err = gpu.Query(ctx, j.Query)
	case KindDocs:
		r.Vectors, err = gpu.Documents(ctx, j.Docs)
	case KindRank:
		r.Scores, err = gpu.Rank(ctx, j.Query, j.Docs)
	default:
		err = i18n.Errorf("không biết việc %q", "unknown job %q", j.Kind)
	}
	if err != nil {
		r.Error = err.Error()
	}
	return r
}
