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

func File(ctx context.Context, st *store.Store, project store.Project, root, path string, from, to int) ([]Range, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	from = max(from, 1)
	if to < 1 || to > len(lines) {
		to = len(lines)
	}
	if from > to {
		return nil, i18n.Errorf("file chỉ có %d dòng", "the file only has %d lines", len(lines))
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	edits, err := st.EditsOf(ctx, project.UID, root, rel, path)
	if err != nil {
		return nil, err
	}
	commits := gitBlame(ctx, filepath.Dir(path), filepath.Base(path), len(lines))
	picks := newMatcher(edits).pick(lines, commits)
	byCommit := map[string]Range{}
	var out []Range
	for n := from; n <= to; n++ {
		line := strings.TrimSpace(lines[n-1])
		c := commits[n-1]
		r := Range{Source: SourceNone, Commit: c.hash}
		switch {
		case picks[n-1] >= 0:
			r = fromEdit(edits[picks[n-1]], r)
		case weight(line) < minWeight && len(out) > 0:
			out[len(out)-1].To = n
			continue
		case c.hash != "":
			g, seen := byCommit[c.hash]
			if !seen {
				g = r
				h, err := st.CommitCall(ctx, project.UID, root, rel, c.subject, c.author)
				if err != nil && !errors.Is(err, store.ErrNotFound) {
					return nil, err
				}
				if err == nil {
					g = fromEdit(h, r)
					g.Source = SourceCommit
				}
				byCommit[c.hash] = g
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
