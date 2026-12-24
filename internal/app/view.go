package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

func (a *App) Session(ctx context.Context, ref string) (store.Session, error) {
	return sessionOp.read(ctx, a, refIn{Ref: ref})
}

func (a *App) session(ctx context.Context, in refIn) (store.Session, error) {
	uid, _, err := SplitRef(in.Ref)
	if err != nil {
		return store.Session{}, err
	}
	return a.Store.Session(ctx, uid)
}

func (a *App) Children(ctx context.Context, uid string) ([]store.Session, error) {
	return childrenOp.read(ctx, a, refIn{Ref: uid})
}

func (a *App) children(ctx context.Context, in refIn) ([]store.Session, error) {
	return a.Store.Children(ctx, in.Ref)
}

func (a *App) Sessions(ctx context.Context, s Scope, children bool, limit int) ([]store.Session, error) {
	return sessionsOp.read(ctx, a, sessionsIn{s, children, limit})
}

func (a *App) sessions(ctx context.Context, in sessionsIn) ([]store.Session, error) {
	if err := a.Refresh(ctx); err != nil {
		return nil, err
	}
	f, err := a.Filter(ctx, in.Scope)
	if err != nil {
		return nil, err
	}
	return a.Store.Sessions(ctx, f, in.Children, in.Limit)
}

func CurrentSession() (string, error) {
	if id := os.Getenv("CLAUDE_CODE_SESSION_ID"); id != "" {
		return "claude:" + id, nil
	}
	return "", i18n.Errorf("--current chỉ dùng được khi chạy bên trong Claude Code", "--current only works inside Claude Code")
}

type View struct {
	Session   store.Session
	Parent    string
	Children  []store.Session
	Messages  []store.Message
	Files     []string         `json:",omitempty"`
	Decisions []store.Decision `json:",omitempty"`
}

func (a *App) Show(ctx context.Context, ref string, from, to int, tools bool, roles []string) (View, error) {
	return showOp.read(ctx, a, showIn{Ref: ref, From: from, To: to, Tools: tools, Roles: roles})
}

func (a *App) show(ctx context.Context, in showIn) (View, error) {
	from, to, roles := in.From, in.To, in.Roles
	tools := in.Tools || slices.Contains(roles, "tool")
	uid, n, err := SplitRef(in.Ref)
	if err != nil {
		return View{}, err
	}
	if err := a.Refresh(ctx); err != nil {
		return View{}, err
	}
	v := View{}
	if v.Session, err = a.Store.Session(ctx, uid); err != nil {
		return v, err
	}
	if n > 0 && from == 0 && to == 0 {
		from, to = max(1, n-3), n+3
		if !tools || len(roles) > 0 {
			from, to, err = a.around(ctx, v.Session.ID, n, roles)
			if err != nil {
				return v, err
			}
		}
	}
	if v.Messages, err = a.Store.Messages(ctx, v.Session.ID, from, to, tools); err != nil {
		return v, err
	}
	v.Messages = only(v.Messages, roles)
	if in.Short {
		for i, m := range v.Messages {
			if m.Role == "tool" {
				v.Messages[i].Output = ""
			}
		}
	}
	if v.Session.ParentUID != "" {
		v.Parent = v.Session.ParentUID
		if p, err := a.Store.Session(ctx, v.Session.ParentUID); err == nil {
			if k, err := a.Store.MessageN(ctx, p.ID, v.Session.ParentKey); err == nil && k > 0 {
				v.Parent = search.Ref(p.UID, k)
			}
		}
	}
	if len(roles) == 0 {
		v.Children, err = a.Store.Children(ctx, v.Session.UID)
	}
	return v, err
}

var ShowFormats = []string{"prose", "steps", "full", "raw"}

func (a *App) ShowAs(ctx context.Context, ref string, from, to int, format string, roles []string) (View, error) {
	v, err := showOp.read(ctx, a, showIn{ref, from, to, format != "prose", format == "steps", roles})
	if err != nil || format != "raw" {
		return v, err
	}
	if v.Session.Host != a.Cfg.Host {
		return v, i18n.Errorf("log gốc của phiên này nằm ở máy %s, máy này không đọc được; hãy dùng --format full", "the original log of this session is on %s and cannot be read here; use --format full", v.Session.Host)
	}
	return v, a.uncut(v)
}

func (a *App) uncut(v View) error {
	in, err := a.Ingester()
	if err != nil {
		return err
	}
	raw, err := in.Original(v.Session.UID, v.Session.Root)
	if err != nil {
		return err
	}
	for i, m := range v.Messages {
		if o, ok := raw[m.Key]; ok && m.Role == "tool" {
			v.Messages[i].Input, v.Messages[i].Output = o.Input, o.Output
		}
	}
	return nil
}

func (a *App) Outline(ctx context.Context, ref string, roles []string) (View, error) {
	return outlineOp.read(ctx, a, refIn{ref, roles})
}

func (a *App) outline(ctx context.Context, in refIn) (View, error) {
	roles := in.Roles
	s, err := a.session(ctx, in)
	if err != nil {
		return View{}, err
	}
	v, err := a.show(ctx, showIn{Ref: s.UID, Roles: roles})
	if err != nil {
		return v, err
	}
	if len(roles) == 0 {
		v.Messages = only(v.Messages, []string{"user", "agent"})
	} else if !slices.Contains(roles, "decision") {
		return v, nil
	}
	if v.Files, err = a.Store.EditedFiles(ctx, s.ID, 0, 0); err != nil {
		return v, err
	}
	if len(roles) > 0 {
		v.Files = nil
	}
	ds, err := a.Store.Decisions(ctx, "", true, -1)
	for _, d := range ds {
		if d.Session == s.UID {
			v.Decisions = append(v.Decisions, d)
		}
	}
	return v, err
}

func (a *App) around(ctx context.Context, session int64, n int, roles []string) (int, int, error) {
	all, err := a.Store.Messages(ctx, session, 0, 0, slices.Contains(roles, "tool"))
	all = only(all, roles)
	if err != nil || len(all) == 0 {
		return n, n, err
	}
	at := 0
	for i, m := range all {
		if m.N <= n {
			at = i
		}
	}
	return min(n, all[max(0, at-2)].N), max(n, all[min(len(all)-1, at+2)].N), nil
}

type Node struct {
	Session  store.Session
	Children []Node `json:",omitempty"`
}

func (a *App) Tree(ctx context.Context, ref string) (Node, error) {
	return treeOp.read(ctx, a, refIn{Ref: ref})
}

func (a *App) tree(ctx context.Context, in refIn) (Node, error) {
	if err := a.Refresh(ctx); err != nil {
		return Node{}, err
	}
	s, err := a.session(ctx, in)
	if err != nil {
		return Node{}, err
	}
	seen := map[string]bool{s.UID: true}
	for s.ParentUID != "" && !seen[s.ParentUID] {
		p, err := a.Store.Session(ctx, s.ParentUID)
		if errors.Is(err, store.ErrNotFound) {
			break
		}
		if err != nil {
			return Node{}, err
		}
		seen[p.UID], s = true, p
	}
	return a.node(ctx, s, map[string]bool{})
}

func (a *App) node(ctx context.Context, s store.Session, seen map[string]bool) (Node, error) {
	n := Node{Session: s}
	if seen[s.UID] {
		return n, nil
	}
	seen[s.UID] = true
	kids, err := a.Store.Children(ctx, s.UID)
	if err != nil {
		return n, err
	}
	for _, k := range kids {
		c, err := a.node(ctx, k, seen)
		if err != nil {
			return n, err
		}
		n.Children = append(n.Children, c)
	}
	return n, nil
}

func (a *App) source(ctx context.Context, target string) (blame.Source, error) {
	path, from, to := target, 0, 0
	if i := strings.LastIndex(target, ":"); i > 0 {
		x, y, dash := strings.Cut(target[i+1:], "-")
		if n, err := strconv.Atoi(x); err == nil {
			path, from, to = target[:i], n, n
			if dash {
				if to, err = strconv.Atoi(y); err != nil {
					return blame.Source{}, i18n.Errorf("khoảng dòng %q không hợp lệ", "invalid line range %q", target[i+1:])
				}
			}
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return blame.Source{}, err
	}
	root, _ := a.Roots.Resolve(filepath.Dir(abs))
	return blame.Read(ctx, root, abs, from, to)
}

func (a *App) match(ctx context.Context, src blame.Source) ([]blame.Range, error) {
	if err := a.Refresh(ctx); err != nil {
		return nil, err
	}
	p, err := a.Store.Project(ctx, a.place().Host, src.Root)
	if err != nil {
		return nil, err
	}
	return blame.Match(ctx, a.Store, p, src)
}
