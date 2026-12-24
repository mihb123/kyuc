package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/source"
	"github.com/mihb123/kyuc/internal/store"
)

const (
	inputHead, inputTail   = 4000, 1000
	outputHead, outputTail = 1500, 500
	maxEdit                = 200_000
	linkWindow             = 6 * time.Hour
	linkedKey              = "history_linked"
)

type Ingester struct {
	st      *store.Store
	cfg     config.Config
	red     *redact.Redactor
	parsers []source.Parser
	roots   *Roots
}

type Stats struct{ Files, Messages, Linked int }

func New(st *store.Store, cfg config.Config, home string) (*Ingester, error) {
	red, err := redact.New(cfg.RedactExtra)
	if err != nil {
		return nil, err
	}
	return &Ingester{st: st, cfg: cfg, red: red, parsers: source.All(home), roots: NewRoots()}, nil
}

func (g *Ingester) repos(ctx context.Context) source.Git {
	return source.Git{Host: g.cfg.Host, Roots: func() []string {
		l, err := g.st.Roots(ctx, g.cfg.Host)
		if err != nil {
			slog.Warn(i18n.T("đọc danh sách dự án", "listing projects failed"), "err", err)
		}
		return slices.DeleteFunc(l, g.cfg.Ignored)
	}}
}

func (g *Ingester) Run(ctx context.Context) (Stats, error) {
	var total Stats
	known, err := g.st.Files(ctx)
	if err != nil {
		return total, err
	}
	linked, err := g.st.Meta(ctx, linkedKey)
	if err != nil {
		return total, err
	}
	var errs []error
	for _, p := range append(slices.Clone(g.parsers), g.repos(ctx)) {
		for _, f := range p.Files() {
			old, seen := known[f.Path]
			if seen && old.Size == f.Size && old.MTime == f.MTime {
				continue
			}
			if f.Size < old.Offset {
				old = store.FileState{}
			}
			n, err := g.file(ctx, p, f, old)
			if ctx.Err() != nil {
				return total, ctx.Err()
			}
			if err != nil {
				slog.Warn(i18n.T("nạp log lỗi", "reading log failed"), "file", f.Path, "err", err)
				errs = append(errs, err)
				continue
			}
			total.Files++
			total.Messages += n
		}
	}
	if total.Messages > 0 || linked == "" {
		since := time.Now().Add(-linkWindow).UnixMilli()
		if linked == "" {
			since = 0
		}
		n, err := g.st.LinkChildren(ctx, since)
		if err == nil && linked == "" {
			err = g.st.SetMeta(ctx, linkedKey, "1")
		}
		errs = append(errs, err)
		total.Linked = int(n)
	}
	return total, errors.Join(errs...)
}

func (g *Ingester) file(ctx context.Context, p source.Parser, f source.File, old store.FileState) (int, error) {
	count := 0
	for {
		b, err := p.Parse(f, old.Offset, json.RawMessage(old.State))
		if err != nil {
			return count, err
		}
		done := b.Offset == old.Offset
		old.Offset, old.State = b.Offset, string(b.State)
		if done || b.Offset >= f.Size {
			old.Size, old.MTime = f.Size, f.MTime
		} else {
			old.Size, old.MTime = -1, 0
		}
		if g.cfg.Ignored(b.Session.Cwd) {
			b.Messages, b.Results, b.Session.Title = nil, nil, ""
		}
		sess, remote, msgs, results := g.convert(b)
		if err := g.st.Apply(ctx, f.Path, old, sess, remote, msgs, results); err != nil {
			return count, err
		}
		count += len(msgs)
		if old.Size == f.Size {
			return count, nil
		}
	}
}

func (g *Ingester) convert(b source.Batch) (store.Session, string, []store.Message, []store.Result) {
	root, remote := g.roots.Resolve(b.Session.Cwd)
	clean := func(s string) string { return g.red.Clean(strings.ToValidUTF8(s, "�"), root) }
	cut := func(s string, head, tail int) string {
		return g.red.CleanCut(strings.ToValidUTF8(s, "�"), root, head, tail)
	}
	s := store.Session{
		UID: b.Session.UID(), Agent: b.Session.Agent, Host: g.cfg.Host, Root: root, Cwd: b.Session.Cwd,
		Title: clean(b.Session.Title), Model: b.Session.Model, Branch: b.Session.Branch,
		Child: b.Session.Child, ParentUID: b.Session.ParentUID, ParentKey: b.Session.ParentKey,
	}
	var msgs []store.Message
	for _, m := range b.Messages {
		if m.TS > 0 && (s.StartedAt == 0 || m.TS < s.StartedAt) {
			s.StartedAt = m.TS
		}
		s.UpdatedAt = max(s.UpdatedAt, m.TS)
		role := m.Role
		if role == source.RoleUser && s.Child {
			role = source.RoleAgent
		}
		out := store.Message{Key: m.Key, Role: role, Text: clean(m.Text), Tool: m.Tool, Input: cut(m.Input, inputHead, inputTail), TS: m.TS}
		for _, e := range m.Edits {
			if strings.TrimSpace(e.Added) == "" || len(e.Added) > maxEdit {
				continue
			}
			out.Edits = append(out.Edits, store.Edit{Path: relative(root, b.Session.Cwd, e.Path), Added: clean(e.Added)})
		}
		msgs = append(msgs, out)
	}
	var results []store.Result
	for _, r := range b.Results {
		results = append(results, store.Result{Key: r.Key, Output: cut(r.Output, outputHead, outputTail), Failed: r.Failed, TS: r.TS})
	}
	return s, remote, msgs, results
}

func relative(root, cwd, path string) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	if r, err := filepath.Rel(root, path); err == nil && root != "" && r != ".." && !strings.HasPrefix(r, "../") {
		return r
	}
	return filepath.Clean(path)
}
