package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/remote"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/transfer"
)

const pushLimit = 10 * time.Second

var errBusy = i18n.Errorf("một lần đẩy khác đang chạy", "another push is running")

func connect(cfg config.Config) *remote.Client {
	if !cfg.LoggedIn() || cfg.Token == "" {
		return nil
	}
	return remote.New(cfg.Central, cfg.Token)
}

func (a *App) Push(ctx context.Context, wait bool, progress transfer.Progress) (transfer.Report, error) {
	if a.Central == nil {
		return transfer.Report{}, ErrNoCentral
	}
	f, err := os.OpenFile(config.PushLock(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return transfer.Report{}, err
	}
	defer f.Close()
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	if err := syscall.Flock(int(f.Fd()), how); errors.Is(err, syscall.EWOULDBLOCK) {
		return transfer.Report{}, errBusy
	} else if err != nil {
		return transfer.Report{}, err
	}
	return a.pusher.Push(ctx, a.Store, a.Central, progress)
}

func (a *App) AutoPush(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Central != a.Cfg.Central || cfg.Token != a.Cfg.Token {
		a.Central, a.pusher = connect(cfg), transfer.NewPusher()
	}
	a.Cfg = cfg
	if a.Central == nil || !cfg.AutoPushOn() {
		return nil
	}
	_, err = a.Push(ctx, false, nil)
	return err
}

func (a *App) pushNow(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, pushLimit)
	defer cancel()
	if _, err := a.Push(ctx, false, nil); err != nil && !offline(err) {
		a.note(fmt.Sprintf(i18n.T("chưa đẩy hết dữ liệu mới lên server trung tâm: %s", "not all new data reached the central server: %s"), err))
	}
}

func (a *App) Fetch(ctx context.Context, path, query string) (json.RawMessage, error) {
	if a.Central == nil {
		return nil, nil
	}
	if err := a.Refresh(ctx); err != nil {
		return nil, err
	}
	var raw json.RawMessage
	err := a.Central.Do(ctx, http.MethodGet, path+"?"+query, nil, &raw)
	var gone remote.Missing
	if err != nil && (a.fallBack(ctx, err) || errors.As(err, &gone)) {
		return nil, nil
	}
	return raw, err
}

func (a *App) mergeProjects(ctx context.Context, in mergeIn) (store.Project, error) {
	target, err := a.Project(ctx, in.Keep)
	if err != nil {
		return target, err
	}
	var from []store.Project
	for _, r := range in.From {
		p, err := a.Project(ctx, r)
		if err != nil {
			return target, err
		}
		from = append(from, p)
	}
	if err := a.Store.MergeProjects(ctx, target, from); err != nil {
		return target, err
	}
	return a.Project(ctx, target.UID)
}

func (a *App) MergeProjects(ctx context.Context, keep string, from []string) (store.Project, error) {
	return mergeOp.write(ctx, a, mergeIn{keep, from})
}

func (a *App) mergeSameName(ctx context.Context, _ done) ([]store.SameName, error) {
	return a.Store.MergeSameName(ctx, nil)
}

func (a *App) MergeSameName(ctx context.Context) ([]store.SameName, error) {
	return sameNameOp.write(ctx, a, done{})
}

func (a *App) splitPath(ctx context.Context, in pathIn) (done, error) {
	return done{}, a.Store.SplitPath(ctx, in.Host, in.Path)
}

func (a *App) SplitPath(ctx context.Context, path string) error {
	host, dir, ok := strings.Cut(path, ":")
	if !ok {
		host, dir = a.place().Host, path
	}
	_, err := splitOp.write(ctx, a, pathIn{host, strings.TrimSuffix(dir, "/")})
	return err
}

func (a *App) renameProject(ctx context.Context, in renameIn) (done, error) {
	p, err := a.Project(ctx, in.Ref)
	if err != nil {
		return done{}, err
	}
	return done{}, a.Store.RenameProject(ctx, p.UID, in.Name)
}

func (a *App) RenameProject(ctx context.Context, ref, name string) error {
	_, err := renameOp.write(ctx, a, renameIn{ref, name})
	return err
}

func (a *App) rules(ctx context.Context, _ done) ([]store.Rule, error) { return a.Store.Rules(ctx) }

func (a *App) Rules(ctx context.Context) ([]store.Rule, error) { return rulesOp.read(ctx, a, done{}) }

func (a *App) setRules(ctx context.Context, in rulesIn) ([]store.Rule, error) {
	if err := a.Store.SetRules(ctx, in.Project, in.Folders); err != nil {
		return nil, err
	}
	return a.Store.Rules(ctx)
}

func (a *App) SetRules(ctx context.Context, project string, folders []string) ([]store.Rule, error) {
	rs, err := setRulesOp.write(ctx, a, rulesIn{project, folders})
	if err != nil || a.Central == nil {
		return rs, err
	}
	return rs, a.Store.PutRules(ctx, rs)
}

func (a *App) both(ctx context.Context, central func(*App) error) error {
	if a.Central != nil {
		if err := central(a); err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
	}
	if err := central(a.OnlyHere()); a.Central == nil || !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return nil
}

func (a *App) setArchived(ctx context.Context, in setIn) (done, error) {
	return done{}, a.Store.SetArchived(ctx, in.UID, in.On)
}

func (a *App) SetArchived(ctx context.Context, uid string, on bool) error {
	return a.both(ctx, func(a *App) error {
		_, err := archiveOp.write(ctx, a, setIn{uid, on})
		return err
	})
}

func (a *App) forgetSession(ctx context.Context, in refIn) (done, error) {
	return done{}, a.Store.DeleteSession(ctx, in.Ref)
}

func (a *App) DeleteSession(ctx context.Context, uid string) error {
	return a.both(ctx, func(a *App) error {
		_, err := forgetOp.write(ctx, a, refIn{Ref: uid})
		return err
	})
}

func (a *App) forgetDecision(ctx context.Context, in refIn) (done, error) {
	return done{}, a.Store.DeleteDecision(ctx, in.Ref)
}

func (a *App) DeleteDecision(ctx context.Context, uid string) error {
	return a.both(ctx, func(a *App) error {
		_, err := undecideOp.write(ctx, a, refIn{Ref: uid})
		return err
	})
}
