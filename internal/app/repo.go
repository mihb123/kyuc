package app

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/search"
)

type SearchResult = search.Result

type Commit struct {
	Hash    string   `json:"hash"`
	Parents []string `json:"parents"`
	At      int64    `json:"at"`
	Author  string   `json:"author"`
	Refs    string   `json:"refs,omitempty"`
	Subject string   `json:"subject"`
	Files   int      `json:"files"`
	Added   int      `json:"added"`
	Deleted int      `json:"deleted"`
}

func (a *App) Repo(ctx context.Context, project string) (string, error) {
	p, err := a.Project(ctx, project)
	if err != nil {
		return "", err
	}
	dir, last := "", int64(-1)
	for _, pp := range p.Paths {
		if pp.Host != a.Cfg.Host || pp.Path == "" || pp.LastAt <= last {
			continue
		}
		if _, err := os.Stat(filepath.Join(pp.Path, ".git")); err == nil {
			dir, last = pp.Path, pp.LastAt
		}
	}
	if dir == "" {
		return "", i18n.Errorf("dự án %s không có repo git trên máy này; xem commit bằng kyuc web ở máy có repo", "project %s has no git repo on this machine; run kyuc web on a machine that has it to see commits", p.Name)
	}
	return dir, nil
}

func Commits(ctx context.Context, dir string, limit, offset int) ([]Commit, int, error) {
	count, err := git(ctx, dir, "rev-list", "--count", "HEAD")
	if err != nil {
		return nil, 0, err
	}
	total, err := strconv.Atoi(strings.TrimSpace(count))
	if err != nil {
		return nil, 0, err
	}
	out, err := git(ctx, dir, "log", "--shortstat", "-n", strconv.Itoa(limit), "--skip", strconv.Itoa(offset), "--format=%x1e%h%x1f%p%x1f%at%x1f%an%x1f%D%x1f%s")
	if err != nil {
		return nil, 0, err
	}
	var l []Commit
	for _, rec := range strings.Split(out, "\x1e")[1:] {
		head, stat, _ := strings.Cut(rec, "\n")
		f := strings.SplitN(head, "\x1f", 6)
		if len(f) < 6 {
			continue
		}
		c := Commit{Hash: f[0], Parents: strings.Fields(f[1]), At: millis(f[2]), Author: f[3], Refs: f[4], Subject: f[5]}
		for _, part := range strings.Split(stat, ",") {
			w := strings.Fields(part)
			if len(w) < 2 {
				continue
			}
			n, err := strconv.Atoi(w[0])
			if err != nil {
				continue
			}
			switch {
			case strings.HasPrefix(w[1], "file"):
				c.Files = n
			case strings.HasPrefix(w[1], "insertion"):
				c.Added = n
			case strings.HasPrefix(w[1], "deletion"):
				c.Deleted = n
			}
		}
		l = append(l, c)
	}
	return l, total, nil
}

func Diff(ctx context.Context, dir, spec, path string) (string, error) {
	from, to, err := ends(ctx, dir, spec)
	if err != nil {
		return "", err
	}
	return git(ctx, dir, "--literal-pathspecs", "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames", from+"..."+to, "--", path)
}
