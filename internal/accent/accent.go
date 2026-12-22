package accent

import (
	"math"
	"regexp"
	"strings"
	"unicode"

	"github.com/mihb123/kyuc/internal/textx"
)

const (
	pairWeight = 0.6
	minCount   = 2
	maxWord    = 24
)

type Pair struct{ A, B string }

type Stats struct {
	Words map[string]int
	Pairs map[Pair]int
}

func NewStats() *Stats { return &Stats{map[string]int{}, map[Pair]int{}} }

func (s *Stats) Add(text string) {
	for _, line := range strings.FieldsFunc(textx.Lower(text), breaks) {
		ws := strings.FieldsFunc(line, func(r rune) bool { return !unicode.IsLetter(r) })
		marked := 0
		for _, w := range ws {
			if textx.HasAccent(w) {
				marked++
			}
		}
		if marked == 0 || marked*4 < len(ws) {
			continue
		}
		last := ""
		for _, w := range ws {
			if len(w) > maxWord {
				last = ""
				continue
			}
			s.Words[w]++
			if last != "" {
				s.Pairs[Pair{last, w}]++
			}
			last = w
		}
	}
}

func breaks(r rune) bool { return strings.ContainsRune("\n\r.,;:!?()\"`|[]{}<>=/", r) }

func (s *Stats) Trim() {
	for k, n := range s.Words {
		if n < minCount {
			delete(s.Words, k)
		}
	}
	for k, n := range s.Pairs {
		if n < minCount {
			delete(s.Pairs, k)
		}
	}
}

type Word struct {
	Text string
	N    int
}

type Lookup struct {
	Total int
	Words map[string][]Word
	Pairs map[Pair]int
}

var letters = regexp.MustCompile(`\p{L}+`)

func Plain(q string) []string { return letters.FindAllString(textx.Fold(q), -1) }

func Restore(q string, l Lookup) string {
	q = textx.Fold(q)
	type path struct {
		score float64
		n     int
		words []string
	}
	best := map[string]path{"": {}}
	for _, w := range letters.FindAllString(q, -1) {
		forms := l.Words[w]
		if len(forms) == 0 {
			forms = []Word{{w, 0}}
		}
		next := map[string]path{}
		for _, f := range forms {
			alone := (float64(f.N) + 0.5) / float64(l.Total+1)
			top := path{score: math.Inf(-1)}
			for prev, p := range best {
				after := 0.0
				if p.n > 0 {
					after = float64(l.Pairs[Pair{prev, f.Text}]) / float64(p.n)
				}
				if s := p.score + math.Log((1-pairWeight)*alone+pairWeight*after); s > top.score {
					top = path{score: s, n: f.N, words: p.words}
				}
			}
			top.words = append(top.words[:len(top.words):len(top.words)], f.Text)
			next[f.Text] = top
		}
		best = next
	}
	end := path{score: math.Inf(-1)}
	for _, p := range best {
		if p.score > end.score {
			end = p
		}
	}
	i := -1
	return letters.ReplaceAllStringFunc(q, func(string) string { i++; return end.words[i] })
}
