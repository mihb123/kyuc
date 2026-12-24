package search

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

const (
	pool          = 200
	rrfK          = 20
	decisionBoost = 1.3
	minSimilarity = 0.3
	minCoverage   = 0.8
	snippetWidth  = 320
)

type Embedder interface {
	Query(ctx context.Context, q string) ([]byte, error)
}

type Meaning struct {
	done chan struct{}
	vec  []byte
	only bool
	err  error
}

func Understand(ctx context.Context, st *store.Store, em Embedder, q Query) *Meaning {
	if em == nil || quoted.MatchString(q.Text) || len(textx.Words(q.Text)) == 0 {
		return nil
	}
	m := &Meaning{done: make(chan struct{})}
	go func() {
		defer close(m.done)
		text := q.Text
		if !textx.HasAccent(text) {
			if text, m.err = st.RestoreAccents(ctx, text); m.err != nil {
				return
			}
			m.only = !textx.HasAccent(text)
		}
		m.vec, m.err = em.Query(ctx, text)
	}()
	return m
}

type Result struct {
	Ref      string `json:"ref"`
	Project  string `json:"project"`
	Agent    string `json:"agent,omitempty"`
	Role     string `json:"role"`
	Title    string `json:"title,omitempty"`
	At       int64  `json:"at"`
	Snippet  string `json:"snippet"`
	Decision string `json:"decision,omitempty"`
	Replaced string `json:"replaced_by,omitempty"`
}

var questions = map[string]bool{"tai sao": true, "vi sao": true, "nhu the nao": true, "the nao": true, "la gi": true, "o dau": true, "khi nao": true, "bao gio": true}

var quoted = regexp.MustCompile(`"([^"]+)"`)

func Run(ctx context.Context, st *store.Store, mean *Meaning, query Query, f store.Filter, limit int) ([]Result, i18n.Text, error) {
	q := query.Text
	if len(textx.Words(q)) == 0 {
		return latest(ctx, st, query, f, limit)
	}
	if len(f.Roles) == 0 {
		f.Roles = []string{"user", "agent", "assistant", "decision"}
	}
	match := matchQuery(q)
	text, err := st.MatchText(ctx, match, f, pool)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	score := map[int64]float64{}
	for i, id := range text {
		score[id] = 1 / float64(rrfK+i+1)
	}
	var note i18n.Text
	if mean != nil {
		near, covered, err := nearest(ctx, st, mean, f)
		if err != nil {
			note = i18n.Textf("chỉ tìm theo từ khoá: %v", "keyword search only: %v", err)
		} else if covered < minCoverage {
			note = i18n.Textf("đang tạo vector (%.0f%%), tạm ưu tiên từ khoá", "creating vectors (%.0f%%), keywords rank first for now", covered*100)
		}
		for i, id := range near {
			if !mean.only && covered >= minCoverage {
				score[id] += 1 / float64(rrfK+i+1)
			} else if score[id] == 0 {
				score[id] = 1 / float64(1000+i)
			}
		}
	}
	ids := make([]int64, 0, len(score))
	for id := range score {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] != score[ids[j]] {
			return score[ids[i]] > score[ids[j]]
		}
		return ids[i] > ids[j]
	})
	hits, err := st.Hits(ctx, ids[:min(len(ids), 2*pool)])
	if err != nil {
		return nil, note, err
	}
	for id, h := range hits {
		if h.Decision != "" && h.Replaced == "" {
			score[id] *= decisionBoost
		}
	}
	sort.SliceStable(ids, func(i, j int) bool { return score[ids[i]] > score[ids[j]] })
	terms := textx.Words(textx.Fold(q))
	return results(hits, ids, terms, query.Exclude, limit), note, nil
}

func latest(ctx context.Context, st *store.Store, query Query, f store.Filter, limit int) ([]Result, i18n.Text, error) {
	if len(f.Roles) == 0 {
		f.Roles = []string{"user", "agent", "decision"}
	}
	ids, err := st.Latest(ctx, f, pool)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	hits, err := st.Hits(ctx, ids)
	return results(hits, ids, nil, query.Exclude, limit), i18n.Text{}, err
}

func excluded(part string, phrases []string) bool {
	if len(phrases) == 0 {
		return false
	}
	have := " " + strings.Join(textx.Words(textx.Fold(part)), " ") + " "
	for _, p := range phrases {
		if w := textx.Words(textx.Fold(p)); len(w) > 0 && strings.Contains(have, " "+strings.Join(w, " ")+" ") {
			return true
		}
	}
	return false
}

func results(hits map[int64]store.Hit, ids []int64, terms, exclude []string, limit int) []Result {
	seen := map[string]bool{}
	var out []Result
	for _, id := range ids {
		h, ok := hits[id]
		if !ok {
			continue
		}
		ref := Ref(h.Session, h.N)
		part := h.Part()
		if seen[ref] && h.Decision == "" || seen[part] || excluded(part, exclude) {
			continue
		}
		seen[ref], seen[part] = true, true
		out = append(out, Result{Ref: ref, Project: h.Project, Agent: h.Agent, Role: h.Role, Title: h.Title, At: h.TS,
			Snippet: textx.Snippet(part, terms, snippetWidth), Decision: h.Decision, Replaced: h.Replaced})
		if len(out) == limit {
			break
		}
	}
	return out
}

func Ref(session string, n int) string {
	if session == "" || n == 0 {
		return session
	}
	return fmt.Sprintf("%s#%d", session, n)
}

func matchQuery(q string) string {
	var must []string
	for _, m := range quoted.FindAllStringSubmatch(q, -1) {
		if w := textx.Words(textx.Fold(m[1])); len(w) > 0 {
			must = append(must, `folded:"`+strings.Join(w, " ")+`"`)
		}
	}
	rest := quoted.ReplaceAllString(q, " ")
	var any []string
	if short := stripQuestion(rest); len(textx.Words(short)) > 0 {
		rest = short
	}
	for _, w := range textx.Words(textx.Fold(rest)) {
		any = append(any, `folded:"`+w+`"`)
	}
	if textx.HasAccent(rest) {
		for _, w := range textx.Words(textx.Lower(rest)) {
			any = append(any, `raw:"`+w+`"`)
		}
	}
	if len(must) == 0 {
		return strings.Join(any, " OR ")
	}
	return strings.Join(must, " AND ")
}

func stripQuestion(s string) string {
	words := strings.Fields(textx.Lower(s))
	var out []string
	for i := 0; i < len(words); {
		n := 0
		for k := min(3, len(words)-i); k >= 2; k-- {
			if questions[textx.Fold(strings.Trim(strings.Join(words[i:i+k], " "), "?.,!"))] {
				n = k
				break
			}
		}
		if n == 0 {
			out = append(out, words[i])
			n = 1
		}
		i += n
	}
	return strings.Join(out, " ")
}

func nearest(ctx context.Context, st *store.Store, mean *Meaning, f store.Filter) ([]int64, float64, error) {
	<-mean.done
	if mean.err != nil {
		return nil, 0, mean.err
	}
	type scored struct {
		id  int64
		sim float64
	}
	var all []scored
	have, total := 0, 0
	if err := st.EachVector(ctx, f, func(id int64, vec []byte) {
		total++
		if len(vec) == 0 {
			return
		}
		have++
		if sim := embed.Cosine(mean.vec, vec); sim >= minSimilarity {
			all = append(all, scored{id, sim})
		}
	}); err != nil {
		return nil, 0, err
	}
	sort.Slice(all, func(i, j int) bool { return all[i].sim > all[j].sim })
	out := make([]int64, 0, pool)
	for _, s := range all[:min(len(all), pool)] {
		out = append(out, s.id)
	}
	return out, float64(have) / float64(max(total, 1)), nil
}
