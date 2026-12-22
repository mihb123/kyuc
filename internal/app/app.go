package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/daemon"
	"github.com/mihb123/kyuc/internal/ingest"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

type App struct {
	Store  *store.Store
	Cfg    config.Config
	Client *daemon.Client
	Roots  *ingest.Roots
	Home   string
}

func Open(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	st, err := store.Open(ctx, config.DB())
	if err != nil {
		return nil, err
	}
	return &App{Store: st, Cfg: cfg, Client: daemon.NewClient(), Roots: ingest.NewRoots(), Home: home}, nil
}

func (a *App) Close() error { return a.Store.Close() }

func (a *App) Ingester() (*ingest.Ingester, error) { return ingest.New(a.Store, a.Cfg, a.Home) }

func (a *App) Refresh(ctx context.Context) error {
	err := a.Client.Sync(ctx)
	if !errors.Is(err, daemon.ErrDown) {
		return nil
	}
	in, err := a.Ingester()
	if err != nil {
		return err
	}
	_, err = in.Run(ctx)
	return err
}

func (a *App) Here(ctx context.Context) (store.Project, bool, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return store.Project{}, false, err
	}
	root, _ := a.Roots.Resolve(cwd)
	if root == a.Home {
		return store.Project{}, false, nil
	}
	p, err := a.Store.Project(ctx, a.Cfg.Host, root)
	if errors.Is(err, store.ErrNotFound) {
		return p, false, nil
	}
	return p, err == nil, err
}

type Scope struct {
	Project string
	All     bool
	Agent   string
	Roles   []string
	Session string
	File    string
	From    string
	To      string
}

func (a *App) Filter(ctx context.Context, s Scope) (store.Filter, error) {
	f := store.Filter{Agent: s.Agent, Roles: s.Roles, File: s.File}
	var err error
	if f.From, err = parseDay(s.From, 0); err != nil {
		return f, err
	}
	if f.To, err = parseDay(s.To, 1); err != nil {
		return f, err
	}
	switch {
	case s.Session != "":
		v, err := a.Store.Session(ctx, s.Session)
		if err != nil {
			return f, err
		}
		f.SessionUID = v.UID
	case s.Project != "":
		p, err := a.Store.Project(ctx, a.Cfg.Host, s.Project)
		if err != nil {
			return f, err
		}
		f.ProjectUID = p.UID
	case !s.All:
		p, ok, err := a.Here(ctx)
		if err != nil {
			return f, err
		}
		if ok {
			f.ProjectUID = p.UID
		}
	}
	return f, nil
}

var ago = regexp.MustCompile(`^(\d+)d$`)

func parseDay(s string, plus int) (int64, error) {
	if s == "" {
		return 0, nil
	}
	if m := ago.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return time.Now().AddDate(0, 0, -n).UnixMilli(), nil
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return 0, fmt.Errorf("ngày %q phải có dạng YYYY-MM-DD hoặc 30d", s)
	}
	return t.AddDate(0, 0, plus).UnixMilli(), nil
}

func (a *App) Search(ctx context.Context, q string, s Scope, limit int) ([]search.Result, string, error) {
	if err := a.Refresh(ctx); err != nil {
		return nil, "", err
	}
	f, err := a.Filter(ctx, s)
	if err != nil {
		return nil, "", err
	}
	if limit <= 0 {
		limit = 10
	}
	var em search.Embedder
	if a.Cfg.EmbeddingOn() {
		em = a.Client
	}
	return search.Run(ctx, a.Store, em, q, f, min(limit, 100))
}

func SplitRef(ref string) (string, int, error) {
	uid, n, ok := strings.Cut(strings.TrimPrefix(ref, "kyuc://"), "#")
	if !ok {
		return uid, 0, nil
	}
	v, err := strconv.Atoi(n)
	if err != nil {
		return "", 0, fmt.Errorf("ref %q phải có dạng agent:id#số", ref)
	}
	return uid, v, nil
}

type View struct {
	Session  store.Session
	Parent   string
	Children []store.Session
	Messages []store.Message
	Total    int
}

func (a *App) Show(ctx context.Context, ref string, from, to int, tools bool) (View, error) {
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
		if !tools {
			from, to, err = a.around(ctx, v.Session.ID, n)
			if err != nil {
				return v, err
			}
		}
	}
	if v.Messages, err = a.Store.Messages(ctx, v.Session.ID, from, to, tools); err != nil {
		return v, err
	}
	if v.Session.ParentUID != "" {
		v.Parent = v.Session.ParentUID
		if p, err := a.Store.Session(ctx, v.Session.ParentUID); err == nil {
			if k, err := a.Store.MessageN(ctx, p.ID, v.Session.ParentKey); err == nil && k > 0 {
				v.Parent = search.Ref(p.UID, k)
			}
		}
	}
	v.Children, err = a.Store.Children(ctx, v.Session.UID)
	return v, err
}

func (a *App) around(ctx context.Context, session int64, n int) (int, int, error) {
	all, err := a.Store.Messages(ctx, session, 0, 0, false)
	if err != nil || len(all) == 0 {
		return n, n, err
	}
	at := 0
	for i, m := range all {
		if m.N <= n {
			at = i
		}
	}
	return all[max(0, at-2)].N, max(n, all[min(len(all)-1, at+2)].N), nil
}

type DecisionInput struct {
	Title, Choice, Why, Rejected, Replaces, Ref string
}

func (a *App) Decide(ctx context.Context, in DecisionInput) (store.Decision, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Choice) == "" {
		return store.Decision{}, errors.New("cần tiêu đề và lựa chọn đã chốt")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return store.Decision{}, err
	}
	root, _ := a.Roots.Resolve(cwd)
	red, err := redact.New(a.Cfg.RedactExtra)
	if err != nil {
		return store.Decision{}, err
	}
	d := store.Decision{Host: a.Cfg.Host, Root: root, Title: red.Clean(in.Title, root), Choice: red.Clean(in.Choice, root), Why: red.Clean(in.Why, root), Rejected: red.Clean(in.Rejected, root)}
	if in.Ref != "" {
		uid, n, err := SplitRef(in.Ref)
		if err != nil {
			return d, err
		}
		v, err := a.Store.Session(ctx, uid)
		if err != nil {
			return d, err
		}
		d.Session, d.N = v.UID, n
	} else {
		if err := a.Refresh(ctx); err != nil {
			return d, err
		}
		if d.Session, d.N, err = a.Store.FindCall(ctx, needle(in.Title), time.Now().Add(-3*time.Minute).UnixMilli()); err != nil {
			return d, err
		}
		if id := os.Getenv("CLAUDE_CODE_SESSION_ID"); d.Session == "" && id != "" {
			d.Session = "claude:" + id
			if v, err := a.Store.Session(ctx, d.Session); err == nil {
				d.N = v.Messages
			}
		}
	}
	return a.Store.AddDecision(ctx, d, in.Replaces)
}

func needle(s string) string {
	best := ""
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune("\"'`\\$<>&\n", r) }) {
		if len(p) > len(best) {
			best = p
		}
	}
	return best
}

func (a *App) Blame(ctx context.Context, target string) ([]blame.Range, error) {
	path, from, to := target, 0, 0
	if i := strings.LastIndex(target, ":"); i > 0 {
		x, y, dash := strings.Cut(target[i+1:], "-")
		if n, err := strconv.Atoi(x); err == nil {
			path, from, to = target[:i], n, n
			if dash {
				if to, err = strconv.Atoi(y); err != nil {
					return nil, fmt.Errorf("khoảng dòng %q không hợp lệ", target[i+1:])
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
