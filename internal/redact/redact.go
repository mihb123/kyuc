package redact

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/mihb123/kyuc/internal/textx"
)

const Mark = "[REDACTED]"

type shape struct {
	hint string
	re   *regexp.Regexp
}

var shapes = []shape{
	{"PRIVATE KEY-----", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?(?:-----END [A-Z ]*PRIVATE KEY-----|\z)`)},
	{"gh", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}`)},
	{"github_pat_", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`)},
	{"glpat-", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{16,}`)},
	{"sk-", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`)},
	{"sk_", regexp.MustCompile(`\bsk_(?:live|test)_[A-Za-z0-9]{12,}`)},
	{"xox", regexp.MustCompile(`\bxox[abeprs]-[A-Za-z0-9-]{10,}`)},
	{"AKIA", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"AIza", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{30,}`)},
	{"ya29.", regexp.MustCompile(`\bya29\.[0-9A-Za-z_-]{20,}`)},
	{"GOCSPX-", regexp.MustCompile(`\bGOCSPX-[0-9A-Za-z_-]{16,}`)},
	{"hf_", regexp.MustCompile(`\bhf_[A-Za-z0-9]{20,}`)},
	{"re_", regexp.MustCompile(`\bre_[A-Za-z0-9]{6,}_[A-Za-z0-9]{16,}`)},
	{"oc", regexp.MustCompile(`\boc[a-z]?_[A-Za-z0-9_-]{24,}`)},
	{":AA", regexp.MustCompile(`\b[0-9]{8,10}:AA[A-Za-z0-9_-]{30,}`)},
	{"kyuc_", regexp.MustCompile(`\bkyuc_[A-Za-z0-9_-]{43}`)},
	{"spc_", regexp.MustCompile(`\bspc_[A-Za-z0-9_-]{16,}`)},
	{"eyJ", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}`)},
}

var words = []string{"pass", "pwd", "secret", "token", "key", "credential", "mật khẩu", "mat khau"}

var (
	bearer  = regexp.MustCompile(`(?i)\b(bearer\s+)([A-Za-z0-9._~+/=-]{16,})`)
	auth    = regexp.MustCompile(`(?i)(\bauthorization["']?\s*[:=]\s*["']?(?:[a-z]+ +)?)([A-Za-z0-9._~+/=-]{12,})`)
	curlU   = regexp.MustCompile(`(\bcurl\b[^\n|;]*?\s(?:-u|--user)[ =]?["']?[^\s:"'$]+:)([^\s"'$]{4,})`)
	urlCred = regexp.MustCompile(`(\b[a-z][a-z0-9+.-]*://[^\s:/@"']*:)([^\s@/"']{4,})(@)`)
	assign  = regexp.MustCompile(`(?i)((?:(?:password|passwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|master[_-]?key|credential)[A-Z0-9_]*|mật khẩu|mat khau|\bpass|\bpwd)["']?\s*(?:=|:|=>| là )\s*["']?)([^\s"',;<>(){}\[\]` + "`" + `|$]{8,})`)
	keyName = regexp.MustCompile(`(?i)(pass|pwd|secret|token|key|credential|dsn)`)
	plain   = regexp.MustCompile(`^(?:[a-z]+|[A-Z][a-z]+|[/~.].*|[a-z][a-z0-9+.-]*://[^@]*|[A-Za-z_]+\.[A-Za-z_.]+|[A-Z_]+)$`)
)

type Redactor struct {
	mu    sync.Mutex
	extra []*regexp.Regexp
	envs  map[string]envFile
	dirs  map[string][]string
}

type envFile struct {
	mtime  int64
	values []string
}

func New(extra []string) (*Redactor, error) {
	r := &Redactor{envs: map[string]envFile{}, dirs: map[string][]string{}}
	for _, e := range extra {
		re, err := regexp.Compile(e)
		if err != nil {
			return nil, err
		}
		r.extra = append(r.extra, re)
	}
	return r, nil
}

func (r *Redactor) Clean(s, dir string) string {
	if len(s) < 8 {
		return s
	}
	for _, v := range r.values(dir) {
		s = strings.ReplaceAll(s, v, Mark)
	}
	for _, x := range shapes {
		if strings.Contains(s, x.hint) {
			s = x.re.ReplaceAllString(s, Mark)
		}
	}
	for _, re := range r.extra {
		s = re.ReplaceAllString(s, Mark)
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "bearer") {
		s = bearer.ReplaceAllString(s, "${1}"+Mark)
	}
	if strings.Contains(low, "authorization") {
		s = auth.ReplaceAllString(s, "${1}"+Mark)
	}
	if strings.Contains(s, "curl") {
		s = curlU.ReplaceAllString(s, "${1}"+Mark)
	}
	if strings.Contains(s, "://") && strings.Contains(s, "@") {
		s = urlCred.ReplaceAllString(s, "${1}"+Mark+"${3}")
	}
	if !slices.ContainsFunc(words, func(w string) bool { return strings.Contains(low, w) }) {
		return s
	}
	return assign.ReplaceAllStringFunc(s, func(m string) string {
		g := assign.FindStringSubmatch(m)
		if strings.HasPrefix(g[2], Mark[:9]) || plain.MatchString(g[2]) {
			return m
		}
		return g[1] + Mark
	})
}

func (r *Redactor) CleanCut(s, dir string, head, tail int) string {
	const margin = 400
	if x := shapes[0]; strings.Contains(s, x.hint) {
		s = x.re.ReplaceAllString(s, Mark)
	}
	a, b := 4*(head+margin), 4*(tail+margin)
	if len(s) <= a+b {
		return textx.Truncate(r.Clean(s, dir), head, tail)
	}
	front := r.Clean(strings.ToValidUTF8(s[:a], ""), dir)
	back := r.Clean(strings.ToValidUTF8(s[len(s)-b:], ""), dir)
	return textx.Truncate(front, head, 0) + "\n" + last(back, tail)
}

func last(s string, n int) string {
	r := []rune(s)
	return string(r[max(0, len(r)-n):])
}

func (r *Redactor) values(dir string) []string {
	if dir == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	names, ok := r.dirs[dir]
	if !ok {
		names, _ = filepath.Glob(filepath.Join(dir, ".env*"))
		r.dirs[dir] = names
	}
	var out []string
	for _, n := range names {
		if strings.HasSuffix(n, ".example") || strings.HasSuffix(n, ".dist") {
			continue
		}
		st, err := os.Stat(n)
		if err != nil || st.IsDir() {
			continue
		}
		f, ok := r.envs[n]
		if !ok || f.mtime != st.ModTime().UnixNano() {
			f = envFile{st.ModTime().UnixNano(), readEnv(n)}
			r.envs[n] = f
		}
		out = append(out, f.values...)
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

func readEnv(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok || strings.HasPrefix(k, "#") || !keyName.MatchString(k) {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if len(v) >= 8 && !plain.MatchString(v) && !strings.Contains(v, "${") && !allDigits(v) {
			out = append(out, v)
		}
	}
	return out
}

func allDigits(s string) bool {
	return len(s) < 12 && strings.Trim(s, "0123456789") == ""
}
