package app

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

const commitGuess = 15 * 60_000

type RangeCommit struct {
	Hash    string `json:"hash"`
	At      int64  `json:"at"`
	Author  string `json:"author"`
	Subject string `json:"subject"`
	Ref     string `json:"ref,omitempty"`
	Guess   bool   `json:"guess,omitempty"`
}

type RangeFile struct {
	Path    string `json:"path"`
	Added   string `json:"added"`
	Deleted string `json:"deleted"`
}

type RangeSession struct {
	Session  store.Session   `json:"session"`
	From     int             `json:"from"`
	To       int             `json:"to"`
	FirstAt  int64           `json:"first_at"`
	LastAt   int64           `json:"last_at"`
	Children int             `json:"other_children,omitempty"`
	Files    []string        `json:"files,omitempty"`
	Messages []store.Message `json:"messages"`
}

type RangeView struct {
	Repo      string           `json:"repo"`
	From      string           `json:"from"`
	To        string           `json:"to"`
	Start     int64            `json:"start"`
	End       int64            `json:"end"`
	Stat      string           `json:"stat"`
	Commits   []RangeCommit    `json:"commits"`
	Files     []RangeFile      `json:"files"`
	Decisions []store.Decision `json:"decisions,omitempty"`
	Sessions  []RangeSession   `json:"sessions"`
	Patch     string           `json:"patch,omitempty"`
}

func (a *App) Range(ctx context.Context, repo, spec, format string, roles []string) (RangeView, error) {
	var v RangeView
	dir, err := filepath.Abs(repo)
	if err != nil {
		return v, err
	}
	if v.From, v.To, err = ends(ctx, dir, spec); err != nil {
		return v, err
	}
	if err := v.readGit(ctx, dir, format == "full" && len(roles) == 0); err != nil {
		return v, err
	}
	if len(v.Commits) == 0 {
		return v, i18n.Errorf("không có commit nào từ %s đến %s, commit cũ phải đứng trước", "no commits from %s to %s, the older commit must come first", v.From, v.To)
	}
	v.Repo, _ = a.Roots.Resolve(dir)
	patch := v.Patch
	v.Patch = ""
	v, err = rangeOp.read(ctx, a, rangeIn{v, format, roles})
	v.Patch = patch
	return v, err
}

func (a *App) fillRange(ctx context.Context, in rangeIn) (RangeView, error) {
	v, format, roles := in.View, in.Format, in.Roles
	if err := a.Refresh(ctx); err != nil {
		return v, err
	}
	p, err := a.Store.Project(ctx, a.place().Host, v.Repo)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return v, err
	}
	if err == nil {
		ds, err := a.Store.Decisions(ctx, p.UID, true, -1)
		if err != nil {
			return v, err
		}
		for _, d := range ds {
			if d.CreatedAt >= v.Start && d.CreatedAt <= v.End {
				v.Decisions = append(v.Decisions, d)
			}
		}
	}
	if len(roles) > 0 {
		v.Files = nil
		if !slices.Contains(roles, "decision") {
			v.Decisions = nil
		}
	}
	l, err := a.Store.SessionsBetween(ctx, p.UID, v.Repo, a.place().Home, v.Start, v.End)
	if err != nil {
		return v, err
	}
	best := make([]int64, len(v.Commits))
	listed := map[string]bool{}
	for _, s := range l {
		listed[s.UID] = true
	}
	for _, s := range l {
		all, err := a.Store.Messages(ctx, s.ID, 0, 0, true)
		if err != nil {
			return v, err
		}
		v.linkCommits(s.UID, all, best)
		r := RangeSession{Session: s}
		r.pick(all, v.Start, v.End, format, roles)
		if len(roles) > 0 && len(r.Messages) == 0 {
			continue
		}
		if r.Files, err = a.Store.EditedFiles(ctx, s.ID, r.From, r.To); err != nil {
			return v, err
		}
		kids, err := a.Store.Children(ctx, s.UID)
		if err != nil {
			return v, err
		}
		for _, k := range kids {
			if !listed[k.UID] && k.StartedAt <= v.End && k.UpdatedAt >= v.Start {
				r.Children++
			}
		}
		v.Sessions = append(v.Sessions, r)
	}
	return v, nil
}

func (r *RangeSession) pick(all []store.Message, start, end int64, format string, roles []string) {
	wanted := func(m store.Message) bool {
		if len(roles) > 0 {
			return slices.Contains(roles, m.Role)
		}
		return m.Role == "user" || m.Role == "agent" || format == "full" || (format == "prose" && m.Role != "tool")
	}
	var ask *store.Message
	for i, m := range all {
		request := m.Role == "user" || m.Role == "agent"
		if m.TS < start || m.TS > end {
			if request && r.From == 0 {
				ask = &all[i]
			}
			continue
		}
		if r.From == 0 {
			r.From, r.FirstAt = m.N, m.TS
			if ask != nil && !request && wanted(*ask) {
				r.Messages = append(r.Messages, *ask)
			}
		}
		r.To, r.LastAt = m.N, max(r.LastAt, m.TS)
		if wanted(m) {
			r.Messages = append(r.Messages, m)
		}
	}
}

func (v *RangeView) linkCommits(uid string, all []store.Message, best []int64) {
	for _, m := range all {
		if m.Role != "tool" || (!strings.Contains(m.Input, "commit") && !strings.Contains(m.Input, "ship.sh pr")) {
			continue
		}
		done := m.DoneTS
		if done == 0 {
			done = m.TS + commitGuess
		}
		for i := range v.Commits {
			c := &v.Commits[i]
			if c.At < m.TS-1000 || c.At > done+1000 {
				continue
			}
			guess := !strings.Contains(m.Input, c.Subject)
			if c.Ref == "" || (c.Guess && !guess) || (c.Guess == guess && m.TS > best[i]) {
				c.Ref, c.Guess, best[i] = search.Ref(uid, m.N), guess, m.TS
			}
		}
	}
}

func (v *RangeView) readGit(ctx context.Context, dir string, patch bool) error {
	log, err := git(ctx, dir, "log", "--reverse", "--boundary", "--format=%m%x1f%h%x1f%at%x1f%ct%x1f%an%x1f%s", v.From+".."+v.To)
	if err != nil {
		return err
	}
	base, err := git(ctx, dir, "log", "-1", "--format=%at", v.From)
	if err != nil {
		return err
	}
	v.Start = millis(strings.TrimSpace(base))
	for _, l := range strings.Split(log, "\n") {
		f := strings.SplitN(l, "\x1f", 6)
		if len(f) < 6 {
			continue
		}
		at := millis(f[2])
		if f[0] == "-" {
			v.Start = min(v.Start, at)
			continue
		}
		v.End = max(v.End, at, millis(f[3]))
		v.Commits = append(v.Commits, RangeCommit{Hash: f[1], At: at, Author: f[4], Subject: f[5]})
	}
	if len(v.Commits) == 0 {
		return nil
	}
	diff := v.From + "..." + v.To
	if v.Stat, err = git(ctx, dir, "diff", "--shortstat", diff); err != nil {
		return err
	}
	v.Stat = strings.TrimSpace(v.Stat)
	files, err := git(ctx, dir, "diff", "--numstat", diff)
	if err != nil {
		return err
	}
	for _, l := range strings.Split(files, "\n") {
		if f := strings.SplitN(l, "\t", 3); len(f) == 3 {
			v.Files = append(v.Files, RangeFile{Path: f[2], Added: f[0], Deleted: f[1]})
		}
	}
	if patch {
		v.Patch, err = git(ctx, dir, "diff", "--no-ext-diff", "--no-color", diff)
	}
	return err
}

func ends(ctx context.Context, dir, spec string) (string, string, error) {
	from, to, _ := strings.Cut(spec, "..")
	if from == "" {
		return "", "", i18n.Errorf("thiếu commit đầu, ví dụ v0.1.0..v0.2.0", "missing the first commit, for example v0.1.0..v0.2.0")
	}
	if to == "" {
		to = "HEAD"
	}
	a, err := revision(ctx, dir, from)
	if err != nil {
		return "", "", err
	}
	b, err := revision(ctx, dir, to)
	return a, b, err
}

func millis(seconds string) int64 {
	n, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return 0
	}
	return n * 1000
}

func revision(ctx context.Context, dir, rev string) (string, error) {
	out, err := git(ctx, dir, "rev-parse", "--verify", "--quiet", "--short", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", i18n.Errorf("không có commit %q trong %s", "no commit %q in %s", rev, dir)
	}
	return strings.TrimSpace(out), nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "core.quotePath=false"}, args...)...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}
