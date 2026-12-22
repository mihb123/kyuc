package blame

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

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
	if from < 1 {
		from = 1
	}
	if to < 1 || to > len(lines) {
		to = len(lines)
	}
	if from > to {
		return nil, fmt.Errorf("file chỉ có %d dòng", len(lines))
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	edits, err := st.EditsOf(ctx, project.UID, rel, path)
	if err != nil {
		return nil, err
	}
	latest := map[string]int{}
	for i, e := range edits {
		for _, l := range strings.Split(e.Added, "\n") {
			l = strings.TrimSpace(l)
			if _, ok := latest[l]; !ok {
				latest[l] = i
			}
		}
	}
	commits := gitBlame(ctx, root, rel, from, to)
	byCommit := map[string]Range{}
	var out []Range
	for n := from; n <= to; n++ {
		line := strings.TrimSpace(lines[n-1])
		r := Range{From: n, To: n, Source: SourceNone, Commit: commits[n].hash, Preview: line}
		i, ok := latest[line]
		switch {
		case ok && distinctive(line):
			r = fromEdit(edits[i], r)
		case !distinctive(line) && len(out) > 0:
			out[len(out)-1].To = n
			continue
		case r.Commit != "":
			c, seen := byCommit[r.Commit]
			if !seen {
				h, err := st.SessionAt(ctx, project.UID, commits[n].at*1000)
				if err != nil && !errors.Is(err, store.ErrNotFound) {
					return nil, err
				}
				if err == nil {
					c = fromEdit(h, Range{Commit: r.Commit})
					c.Source = SourceCommit
				} else {
					c = Range{Source: SourceNone, Commit: r.Commit}
				}
				byCommit[r.Commit] = c
			}
			c.From, c.To, c.Preview = n, n, line
			r = c
		}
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
	if e.AskN > 0 {
		r.Ask, r.AskRef = e.Ask, fmt.Sprintf("%s#%d", e.Session, e.AskN)
	}
	return r
}

func distinctive(l string) bool {
	n := 0
	for _, r := range l {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n >= 6
}

type commit struct {
	hash string
	at   int64
}

func gitBlame(ctx context.Context, root, rel string, from, to int) map[int]commit {
	out := map[int]commit{}
	b, err := exec.CommandContext(ctx, "git", "-C", root, "blame", "--line-porcelain", "-L", fmt.Sprintf("%d,%d", from, to), "--", rel).Output()
	if err != nil {
		return out
	}
	var c commit
	line := 0
	for _, l := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(l, "\t"):
			if strings.Trim(c.hash, "0") != "" {
				out[line] = c
			}
		case strings.HasPrefix(l, "author-time "):
			c.at, _ = strconv.ParseInt(strings.TrimPrefix(l, "author-time "), 10, 64)
		default:
			if f := strings.Fields(l); len(f) >= 3 && len(f[0]) == 40 && strings.Trim(f[0], "0123456789abcdef") == "" {
				c.hash = f[0][:10]
				line, _ = strconv.Atoi(f[2])
			}
		}
	}
	return out
}
