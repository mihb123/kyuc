package textx

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/mihb123/kyuc/internal/i18n"
)

const ChunkSize = 1200

func Fold(s string) string {
	s = strings.NewReplacer("đ", "d", "Đ", "d").Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func Lower(s string) string { return strings.ToLower(norm.NFC.String(s)) }

func HasAccent(s string) bool { return Fold(s) != strings.ToLower(norm.NFD.String(s)) }

func Words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func Truncate(s string, head, tail int) string {
	r := []rune(s)
	if len(r) <= head+tail+20 {
		return s
	}
	out := string(r[:head]) + i18n.T("\n…[cắt ", "\n…[cut ") + strconv.Itoa(len(r)-head-tail) + i18n.T(" ký tự]…", " characters]…")
	if tail > 0 {
		out += "\n" + string(r[len(r)-tail:])
	}
	return out
}

func Short(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

func Snippet(s string, terms []string, width int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) <= width {
		return string(r)
	}
	f := []rune(Fold(string(r)))
	at := 0
	if len(f) == len(r) {
		best := 0
		for start := 0; start < len(f); start += width / 4 {
			win, n := string(f[start:min(start+width, len(f))]), 0
			for _, t := range terms {
				if len(t) > 1 && strings.Contains(win, t) {
					n += len(t)
				}
			}
			if n > best {
				best, at = n, start
			}
		}
	}
	out := string(r[at:min(at+width, len(r))])
	if at > 0 {
		out = "…" + out
	}
	if at+width < len(r) {
		out += "…"
	}
	return out
}

type Span struct{ Start, End int }

func Chunks(s string) []Span {
	var out []Span
	start, end := 0, 0
	flush := func() {
		if strings.TrimSpace(s[start:end]) != "" {
			out = append(out, Span{start, end})
		}
		start = end
	}
	for end < len(s) {
		n := nextPara(s[end:])
		if end > start && end-start+n > ChunkSize {
			flush()
		}
		for n > ChunkSize {
			cut := cutPoint(s[end:end+n], ChunkSize)
			end += cut
			n -= cut
			flush()
		}
		end += n
	}
	flush()
	return out
}

func nextPara(s string) int {
	if i := strings.Index(s, "\n\n"); i >= 0 {
		return i + 2
	}
	return len(s)
}

func cutPoint(s string, limit int) int {
	if i := strings.LastIndexAny(s[:limit], "\n "); i > limit/2 {
		return i + 1
	}
	for limit > 0 && s[limit]&0xC0 == 0x80 {
		limit--
	}
	return limit
}
