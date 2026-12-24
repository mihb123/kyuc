package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

var agents = []string{"claude", "codex", "agy"}

type Scope struct {
	Project  string
	All      bool
	Agent    string
	Roles    []string
	Session  string
	Sessions []string
	File     string
	Title    string
	From     string
	To       string
	Archived bool
}

func (a *App) Filter(ctx context.Context, s Scope) (store.Filter, error) {
	f := store.Filter{Agent: s.Agent, File: s.File, Title: s.Title, Sessions: s.Sessions, Archived: s.Archived}
	if s.Agent != "" && !slices.Contains(agents, s.Agent) {
		return f, i18n.Errorf("agent %q phải là %s", "agent %q must be one of: %s", s.Agent, strings.Join(agents, ", "))
	}
	var err error
	if f.Roles, err = ExpandRoles(s.Roles, FindRoles); err != nil {
		return f, err
	}
	if f.From, err = since(s.From); err != nil {
		return f, err
	}
	if f.To, err = until(s.To); err != nil {
		return f, err
	}
	if s.Session != "" {
		v, err := a.Session(ctx, s.Session)
		if err != nil {
			return f, err
		}
		f.SessionUID = v.UID
	}
	switch {
	case s.Project != "":
		p, err := a.Project(ctx, s.Project)
		if err != nil {
			return f, err
		}
		f.ProjectUID = p.UID
	case !s.All && s.Session == "" && s.Sessions == nil:
		p, ok, err := a.here(ctx)
		if err != nil {
			return f, err
		}
		if ok {
			f.ProjectUID = p.UID
		}
	}
	return f, nil
}

func (a *App) Project(ctx context.Context, ref string) (store.Project, error) {
	return projectOp.read(ctx, a, refIn{Ref: ref})
}

func (a *App) project(ctx context.Context, in refIn) (store.Project, error) {
	at, ref := a.place(), in.Ref
	if strings.HasPrefix(ref, "~/") {
		ref = filepath.Join(at.Home, ref[2:])
	}
	if len(ref) > 1 {
		ref = strings.TrimSuffix(ref, "/")
	}
	return a.Store.Project(ctx, at.Host, ref)
}

func (a *App) inRepo(s Scope) Scope {
	dir := s.Project
	if strings.HasPrefix(dir, "~/") {
		dir = filepath.Join(a.Home, dir[2:])
	}
	if !filepath.IsAbs(dir) {
		return s
	}
	if _, err := os.Stat(dir); err == nil {
		s.Project, _ = a.Roots.Resolve(dir)
	}
	return s
}

func (a *App) Projects(ctx context.Context) ([]store.Project, error) {
	return projectsOp.read(ctx, a, done{})
}

func (a *App) projects(ctx context.Context, _ done) ([]store.Project, error) {
	return a.Store.Projects(ctx)
}

func (a *App) query(ctx context.Context, in searchIn) (search.Query, store.Filter, error) {
	s := in.Scope
	parsed, terms := search.Parse(in.Query)
	if strings.TrimSpace(parsed.Text) == "" && len(terms) == 0 {
		return parsed, store.Filter{}, i18n.Errorf("thiếu nội dung tìm", "nothing to search for")
	}
	var from, to int64
	var not []store.Filter
	for _, t := range terms {
		if isTime(t.Key) {
			if t.Not {
				return parsed, store.Filter{}, i18n.Errorf("không loại trừ được theo %s, hãy dùng after:… hoặc before:…", "%s cannot be excluded, use after:… or before:…", t.Key)
			}
			x, y, err := period(t.Value)
			if err != nil {
				return parsed, store.Filter{}, err
			}
			if t.Key != "before" {
				from = max(from, x.UnixMilli())
			}
			if t.Key == "before" {
				y = x
			}
			if t.Key != "after" && (to == 0 || y.UnixMilli() < to) {
				to = y.UnixMilli()
			}
			continue
		}
		if t.Key == "is" {
			if t.Value != "archived" {
				return parsed, store.Filter{}, i18n.Errorf("is:%s không có, chỉ có is:archived", "no filter is:%s, only is:archived", t.Value)
			}
			s.Archived = !t.Not
			continue
		}
		target := &s
		if t.Not {
			target = &Scope{All: true}
		}
		if err := a.apply(ctx, target, t, in.Sources); err != nil {
			return parsed, store.Filter{}, err
		}
		if t.Not {
			f, err := a.Filter(ctx, *target)
			if err != nil {
				return parsed, f, err
			}
			not = append(not, f)
		}
	}
	f, err := a.Filter(ctx, s)
	if err != nil {
		return parsed, f, err
	}
	f.Not, f.From = not, max(f.From, from)
	if to > 0 && (f.To == 0 || to < f.To) {
		f.To = to
	}
	return parsed, f, nil
}

func isTime(key string) bool { return key == "after" || key == "before" || key == "during" }

func (a *App) wrote(ctx context.Context, q string) (map[string]blame.Source, error) {
	_, terms := search.Parse(q)
	out := map[string]blame.Source{}
	for _, t := range terms {
		if t.Key != "wrote" {
			continue
		}
		path, lines, _ := strings.Cut(t.Value, "#L")
		if lines != "" {
			path += ":" + strings.ReplaceAll(lines, "L", "")
		}
		src, err := a.source(ctx, path)
		if err != nil {
			return nil, err
		}
		out[t.Value] = src
	}
	return out, nil
}

func (a *App) apply(ctx context.Context, s *Scope, t search.Term, files map[string]blame.Source) error {
	switch t.Key {
	case "project":
		s.Project = t.Value
	case "agent":
		s.Agent = t.Value
	case "role":
		s.Roles = append(s.Roles, strings.Split(t.Value, ",")...)
	case "session":
		s.Session = t.Value
	case "title":
		s.Title = t.Value
	case "file":
		s.File = t.Value
	case "wrote":
		rs, err := a.match(ctx, files[t.Value])
		if err != nil {
			return err
		}
		s.Sessions = []string{}
		for _, r := range rs {
			uid, _, err := SplitRef(r.Ref)
			if err != nil {
				return err
			}
			if uid != "" && !slices.Contains(s.Sessions, uid) {
				s.Sessions = append(s.Sessions, uid)
			}
		}
	}
	return nil
}
