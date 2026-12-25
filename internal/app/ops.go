package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/remote"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

type Place struct {
	Host string `json:"host"`
	Home string `json:"home"`
	Root string `json:"root"`
}

func (a *App) place() Place {
	if a.at != nil {
		return *a.at
	}
	p := Place{Host: a.Cfg.Host, Home: a.Home}
	if cwd, err := os.Getwd(); err == nil {
		p.Root, _ = a.Roots.Resolve(cwd)
	}
	return p
}

type notes struct {
	mu   sync.Mutex
	text string
}

func (a *App) TakeNote() string {
	a.notes.mu.Lock()
	defer a.notes.mu.Unlock()
	s := a.notes.text
	a.notes.text = ""
	return s
}

func (a *App) note(s string) {
	a.notes.mu.Lock()
	defer a.notes.mu.Unlock()
	a.notes.text = s
}

func (a *App) OnlyHere() *App {
	b := *a
	b.Central = nil
	return &b
}

func offline(err error) bool {
	return errors.Is(err, remote.ErrDown) || errors.Is(err, remote.ErrDenied) || errors.Is(err, remote.ErrOld)
}

func (a *App) fallBack(ctx context.Context, err error) bool {
	if ctx.Err() != nil || !offline(err) {
		return false
	}
	why := err
	for _, e := range []error{remote.ErrDown, remote.ErrDenied, remote.ErrOld} {
		if errors.Is(err, e) {
			why = e
		}
	}
	a.note(fmt.Sprintf(i18n.T("%s; đang đọc dữ liệu trên máy này", "%s; reading the data on this machine"), why))
	return true
}

type op[In, Out any] struct {
	name  string
	fresh bool
	run   func(*App, context.Context, In) (Out, error)
}

type envelope[In any] struct {
	Place Place `json:"place"`
	In    In    `json:"in"`
}

func (o op[In, Out]) ask(ctx context.Context, a *App, in In) (Out, error) {
	var out Out
	err := a.Central.Call(ctx, "/rpc/"+o.name, envelope[In]{a.place(), in}, &out)
	var gone remote.Missing
	if errors.As(err, &gone) {
		err = missing{gone}
	}
	return out, err
}

type missing struct{ remote.Missing }

func (missing) Is(target error) bool { return target == store.ErrNotFound }

func (o op[In, Out]) read(ctx context.Context, a *App, in In) (Out, error) {
	if a.Central == nil {
		return o.run(a, ctx, in)
	}
	if o.fresh {
		if err := a.Refresh(ctx); err != nil {
			var none Out
			return none, err
		}
	}
	out, err := o.ask(ctx, a, in)
	if err == nil {
		return out, nil
	}
	if a.fallBack(ctx, err) {
		return o.run(a.OnlyHere(), ctx, in)
	}
	if errors.Is(err, store.ErrNotFound) {
		if here, lerr := o.run(a.OnlyHere(), ctx, in); lerr == nil {
			a.note(i18n.T("server trung tâm chưa có phần này; đang đọc dữ liệu trên máy này", "the central server does not have this yet; reading the data on this machine"))
			return here, nil
		}
	}
	return out, err
}

func (o op[In, Out]) write(ctx context.Context, a *App, in In) (Out, error) {
	if a.Central == nil {
		return o.run(a, ctx, in)
	}
	return o.ask(ctx, a, in)
}

func (o op[In, Out]) serve(ctx context.Context, a *App, body io.Reader) (any, error) {
	var e envelope[In]
	if err := json.NewDecoder(body).Decode(&e); err != nil {
		return nil, i18n.Errorf("yêu cầu %s không hợp lệ: %w", "invalid %s request: %w", o.name, err)
	}
	b := a.OnlyHere()
	b.at = &e.Place
	return o.run(b, ctx, e.In)
}

type servant interface {
	serve(ctx context.Context, a *App, body io.Reader) (any, error)
}

type (
	searchIn struct {
		Query   string
		Scope   Scope
		Limit   int
		Sources map[string]blame.Source
	}
	searchOut struct {
		Results []search.Result
		Note    i18n.Text
	}
	showIn struct {
		Ref      string
		From, To int
		Tools    bool
		Short    bool
		Roles    []string
	}
	refIn struct {
		Ref   string
		Roles []string
	}
	sessionsIn struct {
		Scope    Scope
		Children bool
		Limit    int
	}
	decisionsIn struct {
		Scope Scope
		Old   bool
		Limit int
	}
	sourcesIn struct {
		Decisions []store.Decision
		Roles     []string
	}
	whyIn struct {
		Source blame.Source
		Roles  []string
	}
	rangeIn struct {
		View   RangeView
		Format string
		Roles  []string
	}
	decideIn struct {
		Decision store.Decision
		Replaces string
	}
	mergeIn struct {
		Keep string
		From []string
	}
	pathIn   struct{ Host, Path string }
	renameIn struct{ Ref, Name string }
	rulesIn  struct {
		Project string
		Folders []string
	}
	setIn struct {
		UID string
		On  bool
	}
	done struct{}
)

var (
	searchOp    = op[searchIn, searchOut]{"search", true, (*App).search}
	findOp      = op[searchIn, searchOut]{"find", false, (*App).find}
	showOp      = op[showIn, View]{"show", true, (*App).show}
	outlineOp   = op[refIn, View]{"outline", true, (*App).outline}
	treeOp      = op[refIn, Node]{"tree", true, (*App).tree}
	sessionOp   = op[refIn, store.Session]{"session", false, (*App).session}
	childrenOp  = op[refIn, []store.Session]{"children", false, (*App).children}
	sessionsOp  = op[sessionsIn, []store.Session]{"sessions", true, (*App).sessions}
	titlesOp    = op[[]string, map[string]string]{"titles", false, (*App).titles}
	decisionsOp = op[decisionsIn, []store.Decision]{"decisions", true, (*App).decisions}
	sourcesOp   = op[sourcesIn, []DecisionSource]{"decision-sources", false, (*App).decisionSources}
	whyOp       = op[whyIn, []Origin]{"why", true, (*App).why}
	rangeOp     = op[rangeIn, RangeView]{"range", true, (*App).fillRange}
	projectOp   = op[refIn, store.Project]{"project", false, (*App).project}
	projectsOp  = op[done, []store.Project]{"projects", true, (*App).projects}

	decideOp   = op[decideIn, done]{"decide", false, (*App).putDecision}
	mergeOp    = op[mergeIn, store.Project]{"project-merge", false, (*App).mergeProjects}
	sameNameOp = op[done, []store.SameName]{"project-same-name", false, (*App).mergeSameName}
	splitOp    = op[pathIn, done]{"project-split", false, (*App).splitPath}
	renameOp   = op[renameIn, done]{"project-rename", false, (*App).renameProject}
	rulesOp    = op[done, []store.Rule]{"project-rules", false, (*App).rules}
	setRulesOp = op[rulesIn, []store.Rule]{"project-rules-set", false, (*App).setRules}
	archiveOp  = op[setIn, done]{"archive", false, (*App).setArchived}
	forgetOp   = op[refIn, done]{"forget", false, (*App).forgetSession}
	undecideOp = op[refIn, done]{"undecide", false, (*App).forgetDecision}
)

func servants() map[string]servant {
	return map[string]servant{
		searchOp.name: searchOp, findOp.name: findOp, showOp.name: showOp, outlineOp.name: outlineOp, treeOp.name: treeOp, sessionOp.name: sessionOp, childrenOp.name: childrenOp,
		sessionsOp.name: sessionsOp, titlesOp.name: titlesOp, decisionsOp.name: decisionsOp, sourcesOp.name: sourcesOp, whyOp.name: whyOp, rangeOp.name: rangeOp,
		projectOp.name: projectOp, projectsOp.name: projectsOp, decideOp.name: decideOp, mergeOp.name: mergeOp, sameNameOp.name: sameNameOp,
		splitOp.name: splitOp, renameOp.name: renameOp, archiveOp.name: archiveOp, forgetOp.name: forgetOp, undecideOp.name: undecideOp,
		rulesOp.name: rulesOp, setRulesOp.name: setRulesOp,
	}
}

var ErrNoOp = i18n.Errorf("server này không có chức năng đó", "this server does not have that feature")

func (a *App) Serve(ctx context.Context, name string, body io.Reader) (any, error) {
	s, ok := servants()[name]
	if !ok {
		return nil, ErrNoOp
	}
	return s.serve(ctx, a, body)
}
