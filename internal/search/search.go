package search

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

const (
	pool          = 200
	rrfK          = 20
	decisionBoost = 1.3
	minSimilarity = 0.7
	snippetWidth  = 320
)

type Embedder interface {
	Query(ctx context.Context, q string) ([]byte, error)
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

func Run(ctx context.Context, st *store.Store, em Embedder, q string, f store.Filter, limit int) ([]Result, string, error) {
	if len(textx.Words(q)) == 0 {
		return nil, "", fmt.Errorf("thiếu nội dung tìm")
	}
	if len(f.Roles) == 0 {
		f.Roles = []string{"user", "agent", "assistant", "decision"}
	}
	match, strict := matchQuery(q)
	text, err := st.MatchText(ctx, match, f, pool)
	if err != nil {
		return nil, "", err
	}
	score := map[int64]float64{}
	for i, id := range text {
		score[id] = 1 / float64(rrfK+i+1)
	}
	note := ""
	accent := textx.HasAccent(q)
	if em != nil && !strict && (accent || len(text) < limit) {
		near, err := nearest(ctx, st, em, q, f)
		if err != nil {
			note = "chỉ tìm theo từ khoá: " + err.Error()
		}
		for i, id := range near {
			if accent {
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
	seen := map[string]bool{}
	var out []Result
	for _, id := range ids {
		h, ok := hits[id]
		if !ok {
			continue
		}
		ref := Ref(h.Session, h.N)
		part := h.Part()
		if seen[ref] && h.Decision == "" || seen[part] {
			continue
		}
		seen[ref], seen[part] = true, true
		role := h.Role
		out = append(out, Result{Ref: ref, Project: h.Project, Agent: h.Agent, Role: role, Title: h.Title, At: h.TS,
			Snippet: textx.Snippet(part, terms, snippetWidth), Decision: h.Decision, Replaced: h.Replaced})
		if len(out) == limit {
			break
		}
	}
	return out, note, nil
}

func Ref(session string, n int) string {
	if session == "" || n == 0 {
		return session
	}
	return fmt.Sprintf("%s#%d", session, n)
}

func matchQuery(q string) (string, bool) {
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
		return strings.Join(any, " OR "), false
	}
	return strings.Join(must, " AND "), true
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

func nearest(ctx context.Context, st *store.Store, em Embedder, q string, f store.Filter) ([]int64, error) {
	v, err := em.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	type scored struct {
		id  int64
		sim float64
	}
	var all []scored
	if err := st.EachVector(ctx, f, func(id int64, vec []byte) {
		if sim := embed.Cosine(v, vec); sim >= minSimilarity {
			all = append(all, scored{id, sim})
		}
	}); err != nil {
		return nil, err
	}
	sort.Slice(all, func(i, j int) bool { return all[i].sim > all[j].sim })
	out := make([]int64, 0, pool)
	for _, s := range all[:min(len(all), pool)] {
		out = append(out, s.id)
	}
	return out, nil
}
