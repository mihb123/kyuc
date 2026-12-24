package blame

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

type Range struct {
	From    int    `json:"from"`
	To      int    `json:"to"`
	Source  string `json:"source"`
	Ref     string `json:"ref,omitempty"`
	Agent   string `json:"agent,omitempty"`
	Title   string `json:"title,omitempty"`
	At      int64  `json:"at,omitempty"`
	Ask     string `json:"ask,omitempty"`
	AskRef  string `json:"ask_ref,omitempty"`
	Commit  string `json:"commit,omitempty"`
	Preview string `json:"preview,omitempty"`
}

const (
	SourceEdit   = "edit"
	SourceCommit = "commit"
	SourceNone   = "git-only"
)

type Source struct {
	Root, Rel, Path string
	Lines           []string
	Commits         []Commit
	From, To        int
}

func Read(ctx context.Context, root, path string, from, to int) (Source, error) {
	var src Source
	raw, err := os.ReadFile(path)
	if err != nil {
		return src, err
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	from = max(from, 1)
	if to < 1 || to > len(lines) {
		to = len(lines)
	}
	if from > to {
		return src, i18n.Errorf("file chỉ có %d dòng", "the file only has %d lines", len(lines))
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return src, err
	}
	return Source{root, rel, path, lines, gitBlame(ctx, filepath.Dir(path), filepath.Base(path), len(lines)), from, to}, nil
}

func Match(ctx context.Context, st *store.Store, project store.Project, src Source) ([]Range, error) {
	lines, commits := src.Lines, src.Commits
	if src.From < 1 || src.To > len(lines) || len(commits) != len(lines) {
		return nil, i18n.Errorf("khoảng dòng không hợp lệ", "invalid line range")
	}
	edits, err := st.EditsOf(ctx, project.UID, src.Root, src.Rel, src.Path)
	if err != nil {
		return nil, err
	}
	picks := newMatcher(edits).pick(lines, commits)
	byCommit := map[string]Range{}
	var out []Range
	for n := src.From; n <= src.To; n++ {
		line := strings.TrimSpace(lines[n-1])
		c := commits[n-1]
		r := Range{Source: SourceNone, Commit: c.Hash}
		switch {
		case picks[n-1] >= 0:
			r = fromEdit(edits[picks[n-1]], r)
		case weight(line) < minWeight && len(out) > 0:
			out[len(out)-1].To = n
			continue
		case c.Hash != "":
			g, seen := byCommit[c.Hash]
			if !seen {
				g = r
				h, err := st.CommitCall(ctx, project.UID, src.Root, src.Rel, c.Subject, c.Author)
				if err != nil && !errors.Is(err, store.ErrNotFound) {
					return nil, err
				}
				if err == nil {
					g = fromEdit(h, r)
					g.Source = SourceCommit
				}
				byCommit[c.Hash] = g
			}
			r = g
		}
		r.From, r.To, r.Preview = n, n, line
		if k := len(out) - 1; k >= 0 && out[k].Ref == r.Ref && out[k].Source == r.Source && (r.Ref != "" || out[k].Commit == r.Commit) {
			out[k].To = n
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func fromEdit(e store.EditHit, r Range) Range {
	r.Source, r.Agent, r.Title, r.At = SourceEdit, e.Agent, e.Title, e.TS
	r.Ref = fmt.Sprintf("%s#%d", e.Session, e.N)
	return r
}
