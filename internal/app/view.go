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
	uid, _, err := SplitRef(ref)
	if err != nil {
		return store.Session{}, err
	}
	return a.Store.Session(ctx, uid)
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
	tools = tools || slices.Contains(roles, "tool")
	uid, n, err := SplitRef(ref)
	if err != nil {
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
	v, err := a.Show(ctx, ref, from, to, format != "prose", roles)
	if err != nil {
		return v, err
	}
	switch format {
	case "steps":
		for i := range v.Messages {
			v.Messages[i].Output = ""
		}
	case "raw":
		err = a.uncut(v)
	}
	return v, err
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
	s, err := a.Session(ctx, ref)
	if err != nil {
		return View{}, err
	}
	v, err := a.Show(ctx, s.UID, 0, 0, false, roles)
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
	s, err := a.Session(ctx, ref)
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

func (a *App) Blame(ctx context.Context, target string) ([]blame.Range, error) {
	path, from, to := target, 0, 0
	if i := strings.LastIndex(target, ":"); i > 0 {
		x, y, dash := strings.Cut(target[i+1:], "-")
		if n, err := strconv.Atoi(x); err == nil {
			path, from, to = target[:i], n, n
			if dash {
				if to, err = strconv.Atoi(y); err != nil {
					return nil, i18n.Errorf("khoảng dòng %q không hợp lệ", "invalid line range %q", target[i+1:])
				}
			}
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := a.Refresh(ctx); err != nil {
		return nil, err
	}
	root, _ := a.Roots.Resolve(filepath.Dir(abs))
	p, err := a.Store.Project(ctx, a.Cfg.Host, root)
	if err != nil {
		return nil, err
	}
	return blame.File(ctx, a.Store, p, root, abs, from, to)
}
