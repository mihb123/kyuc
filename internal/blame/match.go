package blame

import (
	"strings"
	"unicode"

	"github.com/mihb123/kyuc/internal/store"
)

const (
	minWeight    = 6
	strongWeight = 16
)

type matcher struct {
	edits []store.EditHit
	lines []map[string]bool
	shell []string
}

func newMatcher(edits []store.EditHit) *matcher {
	m := &matcher{edits: edits, lines: make([]map[string]bool, len(edits)), shell: make([]string, len(edits))}
	for i, e := range edits {
		if e.Path == "" {
			m.shell[i] = squeeze(e.Added)
			continue
		}
		m.lines[i] = map[string]bool{}
		for _, l := range strings.Split(e.Added, "\n") {
			m.lines[i][squeeze(l)] = true
		}
	}
	return m
}

func (m *matcher) has(i int, line string) bool {
	if line == "" {
		return true
	}
	if m.lines[i] != nil {
		return m.lines[i][line]
	}
	return strings.Contains(m.shell[i], line)
}

func (m *matcher) pick(lines []string, commits []commit) []int {
	picks := make([]int, len(lines))
	for i, l := range lines {
		picks[i] = -1
		if weight(l) >= strongWeight {
			picks[i] = m.origin(squeeze(l), commits[i])
		}
	}
	for i, l := range lines {
		w := weight(l)
		if w >= strongWeight {
			continue
		}
		s := squeeze(l)
		for _, step := range []int{-1, 1} {
			if j := near(picks, commits, i, step); j >= 0 && picks[i] < 0 && m.has(j, s) {
				picks[i] = j
			}
		}
		if picks[i] < 0 && w >= minWeight {
			picks[i] = m.origin(s, commits[i])
		}
	}
	return picks
}

func (m *matcher) origin(line string, c commit) int {
	before := -1
	for i, e := range m.edits {
		if e.TS > c.until {
			break
		}
		if !m.has(i, line) {
			continue
		}
		if e.TS > c.since {
			return i
		}
		before = i
	}
	return before
}

func near(picks []int, commits []commit, i, step int) int {
	for j := i + step; j >= 0 && j < len(picks) && commits[j].hash == commits[i].hash; j += step {
		if picks[j] >= 0 {
			return picks[j]
		}
	}
	return -1
}

func squeeze(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\\' || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

func weight(l string) int {
	n := 0
	for _, r := range l {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}
