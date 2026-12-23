package web

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/store"
)

type route func(ctx context.Context, q url.Values) (any, error)

func routes(a *app.App) map[string]route {
	return map[string]route{
		"projects": func(ctx context.Context, _ url.Values) (any, error) {
			_ = a.Refresh(ctx)
			ps, err := a.Store.Projects(ctx)
			if err != nil {
				return nil, err
			}
			out := make([]project, 0, len(ps))
			for _, p := range ps {
				v := project{UID: p.UID, Name: p.Name}
				for _, pp := range p.Paths {
					v.Sessions += pp.Sessions
					v.LastAt = max(v.LastAt, pp.LastAt)
					v.Paths = append(v.Paths, pp.Host+":"+pp.Path)
				}
				if v.Sessions > 0 {
					out = append(out, v)
				}
			}
			return out, nil
		},
		"overview": func(ctx context.Context, q url.Values) (any, error) {
			s, err := a.Store.Summary(ctx, q.Get("project"))
			if err != nil {
				return nil, err
			}
			days := number(q, "days", 60, 400)
			since := time.Now().AddDate(0, 0, 1-days)
			since = time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, time.Local)
			act, err := a.Store.Activity(ctx, q.Get("project"), since.UnixMilli())
			return overview{Summary: s, Activity: act, Days: days}, err
		},
		"sessions": func(ctx context.Context, q url.Values) (any, error) {
			if err := a.Refresh(ctx); err != nil {
				return nil, err
			}
			f, err := a.Filter(ctx, scope(q))
			if err != nil {
				return nil, err
			}
			l, err := a.Store.Sessions(ctx, f, false, number(q, "limit", 50, 2000))
			return some(l), err
		},
		"session": func(ctx context.Context, q url.Values) (any, error) {
			uid, _, err := app.SplitRef(q.Get("ref"))
			if err != nil {
				return nil, err
			}
			if err := a.Refresh(ctx); err != nil {
				return nil, err
			}
			from := number(q, "from", 1, 1<<30)
			return a.Show(ctx, uid, from, number(q, "to", from+149, 1<<30), true)
		},
		"search": func(ctx context.Context, q url.Values) (any, error) {
			rs, note, err := a.Search(ctx, q.Get("q"), scope(q), number(q, "limit", 30, 100))
			return found{Results: some(rs), Note: note}, err
		},
		"decisions": func(ctx context.Context, q url.Values) (any, error) {
			ds, err := a.Store.Decisions(ctx, q.Get("project"), true, -1)
			return some(ds), err
		},
		"commits": func(ctx context.Context, q url.Values) (any, error) {
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return nil, err
			}
			l, err := app.Commits(ctx, dir, number(q, "limit", 50, 2000))
			return some(l), err
		},
		"range": func(ctx context.Context, q url.Values) (any, error) {
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return nil, err
			}
			return a.Range(ctx, dir, q.Get("range"), "outline")
		},
		"diff": func(ctx context.Context, q url.Values) (any, error) {
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return nil, err
			}
			patch, err := app.Diff(ctx, dir, q.Get("range"), q.Get("path"))
			return map[string]string{"patch": patch}, err
		},
	}
}

type project struct {
	UID      string   `json:"uid"`
	Name     string   `json:"name"`
	Paths    []string `json:"paths"`
	Sessions int      `json:"sessions"`
	LastAt   int64    `json:"last_at"`
}

type overview struct {
	Summary  store.Summary    `json:"summary"`
	Activity []store.Activity `json:"activity"`
	Days     int              `json:"days"`
}

type found struct {
	Results any    `json:"results"`
	Note    string `json:"note,omitempty"`
}

func scope(q url.Values) app.Scope {
	p := q.Get("project")
	return app.Scope{Project: p, All: p == "", Agent: q.Get("agent")}
}

func number(q url.Values, key string, def, most int) int {
	n, err := strconv.Atoi(q.Get(key))
	if err != nil || n < 1 {
		return def
	}
	return min(n, most)
}

func some[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}
