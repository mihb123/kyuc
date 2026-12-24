package search

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

const (
	pool          = 200
	rrfK          = 20
	minSimilarity = 0.3
	minFine       = 0.2
	nearRanked    = 16
	textRanked    = 10
	rankScale     = 10
	nearScale     = 7.7
	roleScale     = 3
	minCoverage   = 0.8
	snippetWidth  = 320
)

type Embedder interface {
	Query(ctx context.Context, q string) ([]byte, error)
	Fine(ctx context.Context, q string) ([]byte, error)
	Rank(ctx context.Context, q string, docs []string) ([]float64, error)
}

type Meaning struct {
	done              chan struct{}
	em                Embedder
	text              string
	light, fine       []byte
	lightErr, fineErr error
}

func Understand(ctx context.Context, st *store.Store, em Embedder, q Query) *Meaning {
	if em == nil || len(textx.Words(quoted.ReplaceAllString(q.Text, " "))) == 0 {
		return nil
	}
	m := &Meaning{done: make(chan struct{}), em: em, text: strings.ReplaceAll(q.Text, `"`, " ")}
	go func() {
		defer close(m.done)
		if textx.UnaccentedVietnamese(m.text) {
			if m.text, m.lightErr = st.RestoreAccents(ctx, m.text); m.lightErr != nil {
				m.fineErr = m.lightErr
				return
			}
		}
		var wg sync.WaitGroup
		wg.Go(func() { m.light, m.lightErr = em.Query(ctx, m.text) })
		wg.Go(func() { m.fine, m.fineErr = em.Fine(ctx, m.text) })
		wg.Wait()
	}()
	return m
}

type found struct {
	ids   []int64
	sim   map[int64]float64
	fine  bool
	ready float64
}

func (m *Meaning) search(ctx context.Context, st *store.Store, f store.Filter) (found, error) {
	<-m.done
	if m.fineErr == nil {
		got, err := nearest(ctx, st, store.Fine, m.fine, minFine, f)
		if err != nil || got.ready >= minCoverage {
			got.fine = true
			return got, err
		}
	}
	if m.lightErr != nil {
		return found{}, m.lightErr
	}
	return nearest(ctx, st, store.Light, m.light, minSimilarity, f)
}

func (m *Meaning) rerank(ctx context.Context, hits map[int64]store.Hit, text []int64, near found, ids []int64) []int64 {
	pick := slices.Concat(near.ids[:min(len(near.ids), nearRanked)], text[:min(len(text), textRanked)])
	slices.Sort(pick)
	pick = slices.DeleteFunc(slices.Compact(pick), func(id int64) bool { _, ok := hits[id]; return !ok })
	if len(pick) < 2 {
		return ids
	}
	docs := make([]string, len(pick))
	for i, id := range pick {
		docs[i] = hits[id].Part()
	}
	scores, err := m.em.Rank(ctx, m.text, docs)
	if err != nil || len(scores) != len(pick) {
		return ids
	}
	score := map[int64]float64{}
	for i, id := range pick {
		score[id] = rankScale*scores[i] + nearScale*max(near.sim[id], minFine) + roleScale*math.Log(weight(hits[id]))
	}
	sort.SliceStable(pick, func(i, j int) bool { return score[pick[i]] > score[pick[j]] })
	return append(pick, slices.DeleteFunc(ids, func(id int64) bool { _, ok := score[id]; return ok })...)
}

func weight(h store.Hit) float64 {
	if w := weights[h.Role]; w > 0 && h.Replaced == "" {
		return w
	}
	return 1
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
	var near found
	if mean != nil {
		near, err = mean.search(ctx, st, f)
		if err != nil {
			note = i18n.Textf("chỉ tìm theo từ khoá: %v", "keyword search only: %v", err)
		} else if near.ready < minCoverage {
			note = i18n.Textf("đang tạo vector (%.0f%%), tạm ưu tiên từ khoá", "creating vectors (%.0f%%), keywords rank first for now", near.ready*100)
		}
		if quoted.MatchString(q) {
			exact := map[int64]bool{}
			for _, id := range text {
				exact[id] = true
			}
			near.ids = slices.DeleteFunc(near.ids, func(id int64) bool { return !exact[id] })
		}
	}
	ids := slices.Concat(text, near.ids)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	hits, err := st.Hits(ctx, ids)
	if err != nil {
		return nil, note, err
	}
	score := rank(hits, text, near.ids, near.ready >= minCoverage)
	sort.Slice(ids, func(i, j int) bool {
		if score[ids[i]] != score[ids[j]] {
			return score[ids[i]] > score[ids[j]]
		}
		return ids[i] > ids[j]
	})
	if near.fine {
		ids = mean.rerank(ctx, hits, text, near, ids)
	}
	out, err := results(ctx, st, hits, ids, textx.Words(textx.Fold(q)), query.Exclude, limit)
	return out, note, err
}

func rank(hits map[int64]store.Hit, text, near []int64, blend bool) map[int64]float64 {
	score := map[int64]float64{}
	add := func(list []int64, base int) {
		for i, id := range list {
			score[id] += weight(hits[id]) / float64(base+i+1)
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

func nearest(ctx context.Context, st *store.Store, sp store.Space, vec []byte, floor float64, f store.Filter) (found, error) {
	out := found{sim: map[int64]float64{}}
	have, total := 0, 0
	if err := st.EachVector(ctx, sp, f, func(id int64, v []byte) {
		total++
		if len(v) == 0 {
			return
		}
		have++
		if sim := embed.Cosine(vec, v); sim >= floor {
			out.ids, out.sim[id] = append(out.ids, id), sim
		}
	}); err != nil {
		return found{}, err
	}
	sort.Slice(out.ids, func(i, j int) bool { return out.sim[out.ids[i]] > out.sim[out.ids[j]] })
	out.ids = out.ids[:min(len(out.ids), pool)]
	out.ready = float64(have) / float64(max(total, 1))
	return out, nil
}
