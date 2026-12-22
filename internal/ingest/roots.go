package ingest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type Roots struct {
	mu    sync.Mutex
	cache map[string][2]string
}

func NewRoots() *Roots { return &Roots{cache: map[string][2]string{}} }

func (r *Roots) Resolve(cwd string) (string, string) {
	if cwd == "" {
		return "", ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.cache[cwd]; ok {
		return v[0], v[1]
	}
	root := filepath.Clean(cwd)
	remote := ""
	for dir := root; ; dir = filepath.Dir(dir) {
		git := filepath.Join(dir, ".git")
		if st, err := os.Stat(git); err == nil {
			root = dir
			if !st.IsDir() {
				git = mainGitDir(git, dir)
				if filepath.Base(git) == ".git" {
					root = filepath.Dir(git)
				}
			}
			remote = originURL(filepath.Join(git, "config"))
			break
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	r.cache[cwd] = [2]string{root, remote}
	return root, remote
}

func mainGitDir(file, dir string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return file
	}
	p := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(b)), "gitdir:"))
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	if head, _, ok := strings.Cut(p, "/.git/worktrees/"); ok {
		return head + "/.git"
	}
	return p
}

var remoteHead = regexp.MustCompile(`^(?:[a-z+]+://)?(?:[^@/]*@)?`)

func originURL(config string) string {
	b, err := os.ReadFile(config)
	if err != nil {
		return ""
	}
	in := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == `[remote "origin"]`
			continue
		}
		if k, v, ok := strings.Cut(l, "="); in && ok && strings.TrimSpace(k) == "url" {
			u := remoteHead.ReplaceAllString(strings.TrimSpace(v), "")
			u = strings.TrimSuffix(strings.TrimSuffix(u, "/"), ".git")
			if h, p, ok := strings.Cut(u, ":"); ok && !strings.Contains(h, "/") {
				u = h + "/" + p
			}
			return strings.ToLower(u)
		}
	}
	return ""
}
