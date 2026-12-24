package app

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/daemon"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/ingest"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

var ErrNoCentral = i18n.Errorf("chưa có server trung tâm, chạy: kyuc install --central <ssh host>", "no central server set, run: kyuc install --central <ssh host>")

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

func (a *App) Search(ctx context.Context, q string, s Scope, limit int) ([]search.Result, i18n.Text, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var em search.Embedder
	if a.Cfg.EmbeddingOn() {
		em = a.Client
	}
	text, _ := search.Parse(q)
	mean := search.Understand(ctx, a.Store, em, text)
	if err := a.Refresh(ctx); err != nil {
		return nil, i18n.Text{}, err
	}
	parsed, f, err := a.query(ctx, q, s)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	if limit <= 0 {
		limit = 10
	}
	return search.Run(ctx, a.Store, mean, parsed, f, min(limit, 100))
}

func SplitRef(ref string) (string, int, error) {
	uid, n, ok := strings.Cut(strings.TrimPrefix(ref, "kyuc://"), "#")
	if !ok {
		return uid, 0, nil
	}
	v, err := strconv.Atoi(n)
	if err != nil {
		return "", 0, i18n.Errorf("ref %q phải có dạng agent:id#số", "ref %q must look like agent:id#number", ref)
	}
	return uid, v, nil
}

type DecisionInput struct {
	Title, Choice, Why, Rejected, Replaces, Ref string
}

func (a *App) Decide(ctx context.Context, in DecisionInput) (store.Decision, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Choice) == "" {
		return store.Decision{}, i18n.Errorf("cần tiêu đề và lựa chọn đã chốt", "a title and the choice are required")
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
