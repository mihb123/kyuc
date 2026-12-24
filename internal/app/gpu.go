package app

import (
	"context"

	"github.com/mihb123/kyuc/internal/worker"
)

func (a *App) GPUWork() *worker.Source {
	c := connect(a.Cfg)
	if c == nil {
		return nil
	}
	return &worker.Source{
		Next: func(ctx context.Context, ask worker.Ask) (worker.Job, error) {
			var j worker.Job
			err := c.Call(ctx, "/rpc/gpu/next", ask, &j)
			return j, err
		},
		Done: func(ctx context.Context, r worker.Result) error { return c.Call(ctx, "/rpc/gpu/done", r, nil) },
	}
}
