package web

import (
	"context"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

type endpoint struct {
	run     func(ctx context.Context, q url.Values) (any, error)
	out     reflect.Type
	central bool
}

func shared[T any](fn func(ctx context.Context, q url.Values) (T, error)) endpoint {
	e := get(fn)
	e.central = true
	return e
}

func get[T any](fn func(ctx context.Context, q url.Values) (T, error)) endpoint {
	return endpoint{out: reflect.TypeFor[T](), run: func(ctx context.Context, q url.Values) (any, error) {
		v, err := fn(ctx, q)
		if err != nil {
			return nil, err
		}
		fill(reflect.ValueOf(&v).Elem())
		return v, nil
	}}
}

func routes(a *app.App) map[string]endpoint {
	return map[string]endpoint{
		"projects": shared(func(ctx context.Context, _ url.Values) ([]projectItem, error) {
			_ = a.Refresh(ctx)
			ps, err := a.Projects(ctx)
			if err != nil {
				return nil, err
			}
			var out []projectItem
			for _, p := range ps {
				v := projectItem{UID: p.UID, Name: p.Name}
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
		}),
		"overview": shared(func(ctx context.Context, q url.Values) (overview, error) {
			v := overview{Days: number(q, "days", 60, 400)}
			var err error
			if v.Summary, err = a.Store.Summary(ctx, q.Get("project")); err != nil {
				return v, err
			}
			since := time.Now().AddDate(0, 0, 1-v.Days)
			since = time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, time.Local)
			v.Activity, err = a.Store.Activity(ctx, q.Get("project"), since.UnixMilli())
			return v, err
		}),
		"sessions": shared(func(ctx context.Context, q url.Values) (sessionPage, error) {
			var v sessionPage
			if err := a.Refresh(ctx); err != nil {
				return v, err
			}
			f, err := a.Filter(ctx, scope(q))
			if err != nil {
				return v, err
			}
			limit, offset := page(q)
			if v.Items, v.Total, err = a.Store.SessionPage(ctx, f, limit, offset); err != nil {
				return v, err
			}
			return v, name(ctx, a, v.Items)
		}),
		"session": shared(func(ctx context.Context, q url.Values) (app.View, error) {
			uid, _, err := app.SplitRef(q.Get("ref"))
			if err != nil {
				return app.View{}, err
			}
			if err := a.Refresh(ctx); err != nil {
				return app.View{}, err
			}
			from := number(q, "from", 1, 1<<30)
			v, err := a.Show(ctx, uid, from, number(q, "to", from+149, 1<<30), true, nil)
			if err != nil {
				return v, err
			}
			one := []store.Session{v.Session}
			if err := name(ctx, a, one); err != nil {
				return v, err
			}
			v.Session = one[0]
			return v, name(ctx, a, v.Children)
		}),
		"search": get(func(ctx context.Context, q url.Values) (searchPage, error) {
			rs, note, err := a.Search(ctx, q.Get("q"), scope(q), number(q, "limit", 40, 100))
			if err != nil {
				return searchPage{}, err
			}
			uids := make([]string, len(rs))
			for i, r := range rs {
				if r.Title == "" {
					uids[i], _, _ = strings.Cut(r.Ref, "#")
				}
			}
			titles, err := a.Titles(ctx, uids)
			for i, uid := range uids {
				if uid != "" {
					rs[i].Title = titles[uid]
				}
			}
			return searchPage{Results: rs, Note: note.In(Language(q))}, err
		}),
		"decisions": shared(func(ctx context.Context, q url.Values) ([]store.Decision, error) {
			return a.Decisions(ctx, scope(q), true, -1)
		}),
		"commits": get(func(ctx context.Context, q url.Values) (commitPage, error) {
			var v commitPage
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return v, err
			}
			limit, offset := page(q)
			v.Items, v.Total, err = app.Commits(ctx, dir, limit, offset)
			return v, err
		}),
		"range": get(func(ctx context.Context, q url.Values) (app.RangeView, error) {
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return app.RangeView{}, err
			}
			v, err := a.Range(ctx, dir, q.Get("range"), "outline", nil)
			if err != nil {
				return v, err
			}
			list := make([]store.Session, len(v.Sessions))
			for i, s := range v.Sessions {
				list[i] = s.Session
			}
			err = name(ctx, a, list)
			for i := range list {
				v.Sessions[i].Session = list[i]
			}
			return v, err
		}),
		"diff": get(func(ctx context.Context, q url.Values) (patch, error) {
			dir, err := a.Repo(ctx, q.Get("project"))
			if err != nil {
				return patch{}, err
			}
			s, err := app.Diff(ctx, dir, q.Get("range"), q.Get("path"))
			return patch{Patch: s}, err
		}),
	}
}

type projectItem struct {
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

type sessionPage struct {
	Items []store.Session `json:"items"`
	Total int             `json:"total"`
}

type commitPage struct {
	Items []app.Commit `json:"items"`
	Total int          `json:"total"`
}

type searchPage struct {
	Results []app.SearchResult `json:"results"`
	Note    string             `json:"note"`
}

type patch struct {
	Patch string `json:"patch"`
}

func name(ctx context.Context, a *app.App, sessions []store.Session) error {
	var uids []string
	for _, s := range sessions {
		if s.Title == "" {
			uids = append(uids, s.UID)
		}
	}
	titles, err := a.Titles(ctx, uids)
	for i, s := range sessions {
		if s.Title == "" {
			sessions[i].Title = titles[s.UID]
		}
	}
	return err
}

func Language(q url.Values) i18n.Lang {
	if l, ok := i18n.Parse(q.Get("lang")); ok {
		return l
	}
	return i18n.Current()
}

func scope(q url.Values) app.Scope {
	p := q.Get("project")
	return app.Scope{Project: p, All: p == "", Agent: q.Get("agent"), Title: q.Get("title")}
}

func page(q url.Values) (int, int) {
	limit := number(q, "limit", 25, 100)
	return limit, (number(q, "page", 1, 1<<20) - 1) * limit
}

func number(q url.Values, key string, def, most int) int {
	n, err := strconv.Atoi(q.Get(key))
	if err != nil || n < 1 {
		return def
	}
	return min(n, most)
}
