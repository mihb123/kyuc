package search

import (
	"context"
	"fmt"
	"regexp"
	"slices"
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
	Commit   string `json:"commit,omitempty"`
}

var weights = map[string]float64{"decision": 2, "user": 1.6, "commit": 1.3, "agent": 0.8}

var spoken = []string{"user", "agent", "assistant", "decision", "commit"}

var questions = map[string]bool{"tai sao": true, "vi sao": true, "nhu the nao": true, "the nao": true, "la gi": true, "o dau": true, "khi nao": true, "bao gio": true}

var quoted = regexp.MustCompile(`"([^"]+)"`)

func Run(ctx context.Context, st *store.Store, mean *Meaning, query Query, f store.Filter, limit int) ([]Result, i18n.Text, error) {
	q := query.Text
	if len(textx.Words(q)) == 0 {
		return latest(ctx, st, query, f, limit)
	}
	if len(f.Roles) == 0 {
		f.Roles = spoken
	}
	text, err := st.MatchText(ctx, matchQuery(q), f, pool)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	var note i18n.Text
	var near []int64
	blend := false
	if mean != nil {
		var covered float64
		near, covered, err = nearest(ctx, st, mean, f)
		if err != nil {
			note = i18n.Textf("chỉ tìm theo từ khoá: %v", "keyword search only: %v", err)
		} else if covered < minCoverage {
			note = i18n.Textf("đang tạo vector (%.0f%%), tạm ưu tiên từ khoá", "creating vectors (%.0f%%), keywords rank first for now", covered*100)
		}
		blend = !mean.only && covered >= minCoverage
	}
	ids := slices.Concat(text, near)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	hits, err := st.Hits(ctx, ids)
	if err != nil {
		return nil, note, err
	}
	score := rank(hits, text, near, blend)
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] != score[ids[j]] {
			return score[ids[i]] > score[ids[j]]
		}
		return ids[i] > ids[j]
	})
	out, err := results(ctx, st, hits, ids, textx.Words(textx.Fold(q)), query.Exclude, limit)
	return out, note, err
}

func rank(hits map[int64]store.Hit, text, near []int64, blend bool) map[int64]float64 {
	score := map[int64]float64{}
	add := func(list []int64, base int) {
		for i, id := range list {
			w := weights[hits[id].Role]
			if w == 0 || hits[id].Replaced != "" {
				w = 1
			}
			score[id] += w / float64(base+i+1)
		}
	}
	add(text, rrfK)
	if blend {
		add(near, rrfK)
	} else {
		add(near, 1000)
	}
	return score
}

func latest(ctx context.Context, st *store.Store, query Query, f store.Filter, limit int) ([]Result, i18n.Text, error) {
	if len(f.Roles) == 0 {
		f.Roles = []string{"user", "agent", "decision", "commit"}
	}
	ids, err := st.Latest(ctx, f, pool)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	hits, err := st.Hits(ctx, ids)
	if err != nil {
		return nil, i18n.Text{}, err
	}
	out, err := results(ctx, st, hits, ids, nil, query.Exclude, limit)
	return out, i18n.Text{}, err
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

func results(ctx context.Context, st *store.Store, hits map[int64]store.Hit, ids []int64, terms, exclude []string, limit int) ([]Result, error) {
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
		r := Result{Ref: ref, Project: h.Project, Agent: h.Agent, Role: h.Role, Title: h.Title, At: h.TS,
			Snippet: textx.Snippet(part, terms, snippetWidth), Decision: h.Decision, Replaced: h.Replaced, Commit: h.Commit}
		if h.Commit != "" {
			r.Title = ""
			subject, _, _ := strings.Cut(h.Text, "\n")
			uid, n, err := st.CommitChat(ctx, h.Host, subject, h.TS)
			if err != nil {
				return nil, err
			}
			if uid != "" {
				r.Ref = Ref(uid, n)
				r.Agent, _, _ = strings.Cut(uid, ":")
			}
		}
		out = append(out, r)
		if len(out) == limit {
			break
		}
	}
	return out, nil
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
