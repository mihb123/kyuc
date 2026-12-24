package app

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/daemon"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/ingest"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/remote"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/transfer"
)

var ErrNoCentral = i18n.Errorf("chưa đăng nhập server trung tâm, chạy: kyuc login", "not signed in to a central server, run: kyuc login")

const freshFor = time.Second

type App struct {
	Store  *store.Store
	Cfg    config.Config
	Client *daemon.Client
	Roots  *ingest.Roots
	Home   string

	Central *remote.Client
	pusher  *transfer.Pusher
	notes   *notes
	fresh   *atomic.Int64
	at      *Place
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
	a := &App{Store: st, Cfg: cfg, Client: daemon.NewClient(), Roots: ingest.NewRoots(), Home: home,
		Central: connect(cfg), pusher: transfer.NewPusher(), notes: &notes{}, fresh: &atomic.Int64{}}
	if cfg.LoggedIn() && a.Central == nil {
		a.note(i18n.T("chưa có token của server trung tâm, chạy: kyuc login; đang đọc dữ liệu trên máy này", "no token for the central server, run: kyuc login; reading the data on this machine"))
	}
	return a, nil
}

func (a *App) Close() error { return a.Store.Close() }

func (a *App) Ingester() (*ingest.Ingester, error) { return ingest.New(a.Store, a.Cfg, a.Home) }

func (a *App) Refresh(ctx context.Context) error {
	if time.Since(time.UnixMilli(a.fresh.Load())) < freshFor {
		return nil
	}
	err := a.refresh(ctx)
	if err == nil {
		a.fresh.Store(time.Now().UnixMilli())
	}
	return err
}

func (a *App) refresh(ctx context.Context) error {
	err := a.Client.Sync(ctx)
	if !errors.Is(err, daemon.ErrDown) {
		return nil
	}
	in, err := a.Ingester()
	if err != nil {
		return err
	}
	if _, err = in.Run(ctx); err != nil {
		return err
	}
	if a.Central != nil && a.Cfg.AutoPushOn() {
		a.pushNow(ctx)
	}
	return nil
}

func (a *App) here(ctx context.Context) (store.Project, bool, error) {
	at := a.place()
	if at.Root == "" || at.Root == at.Home {
		return store.Project{}, false, nil
	}
	p, err := a.Store.Project(ctx, at.Host, at.Root)
	if errors.Is(err, store.ErrNotFound) {
		return p, false, nil
	}
	return p, err == nil, err
}

func (a *App) Search(ctx context.Context, q string, s Scope, limit int) ([]search.Result, i18n.Text, error) {
	files, err := a.wrote(ctx, q)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	out, err := searchOp.read(ctx, a, searchIn{q, a.inRepo(s), limit, files})
	return out.Results, out.Note, err
}

func (a *App) search(ctx context.Context, in searchIn) (searchOut, error) {
	var out searchOut
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var em search.Embedder
	if a.Cfg.EmbeddingOn() {
		em = a.Client
	}
	text, _ := search.Parse(in.Query)
	mean := search.Understand(ctx, a.Store, em, text)
	if err := a.Refresh(ctx); err != nil {
		return out, err
	}
	parsed, f, err := a.query(ctx, in)
	if err != nil {
		return out, err
	}
	if in.Limit <= 0 {
		in.Limit = 10
	}
	out.Results, out.Note, err = search.Run(ctx, a.Store, mean, parsed, f, min(in.Limit, 100))
	out.Note = a.scoped(ctx, in.Scope, f, len(out.Results), out.Note)
	return out, err
}

func (a *App) Find(ctx context.Context, q string, s Scope, limit int) ([]search.Result, i18n.Text, error) {
	files, err := a.wrote(ctx, q)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	out, err := findOp.read(ctx, a, searchIn{q, a.inRepo(s), limit, files})
	return out.Results, out.Note, err
}

func (a *App) find(ctx context.Context, in searchIn) (searchOut, error) {
	var out searchOut
	parsed, f, err := a.query(ctx, in)
	if err != nil {
		return out, err
	}
	if in.Limit <= 0 {
		in.Limit = 10
	}
	out.Results, out.Note, err = search.Quick(ctx, a.Store, a.Client, parsed, f, min(in.Limit, 100))
	out.Note = a.scoped(ctx, in.Scope, f, len(out.Results), out.Note)
	return out, err
}

func (a *App) scoped(ctx context.Context, s Scope, f store.Filter, found int, note i18n.Text) i18n.Text {
	switch {
	case f.ProjectUID != "" && found == 0:
		p, err := a.Store.Project(ctx, a.place().Host, f.ProjectUID)
		if err != nil {
			return note
		}
		return note.And(i18n.Textf("đã tìm trong dự án %s, chưa tìm ở dự án khác", "searched project %s only, not the others", p.Name))
	case f.ProjectUID == "" && !s.All && s.Session == "" && f.SessionUID == "" && f.Sessions == nil:
		return note.And(i18n.Textf("thư mục hiện tại chưa thuộc dự án nào nên đang tìm mọi dự án", "the current folder is not in a known project, so every project was searched"))
	}
	return note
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
	root := a.place().Root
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
		v, err := a.Session(ctx, uid)
		if err != nil {
			return d, err
		}
		d.Session, d.N = v.UID, n
	} else {
		if err := a.refresh(ctx); err != nil {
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
	saved, err := a.Store.AddDecision(ctx, d, in.Replaces)
	if a.Central == nil || err != nil && !errors.Is(err, store.ErrNotFound) {
		return saved, err
	}
	if err != nil {
		if saved, err = a.Store.AddDecision(ctx, d, ""); err != nil {
			return saved, err
		}
	}
	_, err = decideOp.write(ctx, a, decideIn{saved, in.Replaces})
	if offline(err) {
		a.note(i18n.T("đã ghi trên máy này, chưa gửi được lên server trung tâm; lần đẩy sau sẽ gửi", "recorded on this machine, not sent to the central server yet; the next push will send it"))
		return saved, nil
	}
	return saved, err
}

func (a *App) putDecision(ctx context.Context, in decideIn) (done, error) {
	_, err := a.Store.AddDecision(ctx, in.Decision, in.Replaces)
	return done{}, err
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
