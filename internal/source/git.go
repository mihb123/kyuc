package source

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	AgentGit   = "git"
	RoleCommit = "commit"

	maxCommits = 5000
	gitTimeout = time.Minute
)

type Git struct {
	Host  string
	Roots func() []string
}

func (Git) Agent() string { return AgentGit }

func (g Git) Files() []File {
	var out []File
	for _, root := range g.Roots() {
		dir := filepath.Join(root, ".git")
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			out = append(out, File{Agent: AgentGit, Path: dir, MTime: refsChanged(dir)})
		}
	}
	return out
}

func refsChanged(dir string) int64 {
	last := int64(0)
	see := func(p string) {
		if st, err := os.Stat(p); err == nil {
			last = max(last, st.ModTime().UnixNano())
		}
	}
	for _, f := range []string{"HEAD", "packed-refs", "reftable/tables.list"} {
		see(filepath.Join(dir, f))
	}
	_ = filepath.WalkDir(filepath.Join(dir, "refs", "heads"), func(p string, _ fs.DirEntry, err error) error {
		if err == nil {
			see(p)
		}
		return nil
	})
	return last
}

func (g Git) Parse(f File, _ int64, state json.RawMessage) (Batch, error) {
	root := filepath.Dir(f.Path)
	sum := sha256.Sum256([]byte(g.Host + ":" + root))
	name := filepath.Base(root)
	b := Batch{Session: Session{Agent: AgentGit, NativeID: strings.ReplaceAll(name, "#", "-") + "-" + hex.EncodeToString(sum[:4]), Cwd: root, Title: "git log " + name}}
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	b.State = state
	refs, err := gitOut(ctx, root, "", "for-each-ref", "--format=%(objectname)", "refs/heads")
	if err != nil {
		return b, skipRepo(root, err)
	}
	tips := strings.Fields(refs)
	if head, err := gitOut(ctx, root, "", "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err == nil {
		tips = append(tips, strings.TrimSpace(head))
	}
	slices.Sort(tips)
	tips = slices.Compact(tips)
	var seen []string
	_ = json.Unmarshal(state, &seen)
	if b.State, err = json.Marshal(tips); err != nil || len(tips) == 0 || slices.Equal(tips, seen) {
		return b, err
	}
	out, err := gitLog(ctx, root, tips, seen)
	if err != nil && len(seen) > 0 {
		out, err = gitLog(ctx, root, tips, nil)
	}
	if err != nil {
		b.State = state
		return b, skipRepo(root, err)
	}
	for _, rec := range strings.Split(out, "\x1e") {
		p := strings.SplitN(strings.TrimSpace(rec), "\x1f", 4)
		if len(p) < 4 {
			continue
		}
		text := commitText(p[3])
		if len(strings.Fields(text)) < 2 {
			continue
		}
		subject, _, _ := strings.Cut(text, "\n")
		id := sha256.Sum256([]byte(subject))
		key := p[1] + "." + hex.EncodeToString(id[:6])
		b.Messages = append(b.Messages, Message{Key: key, Role: RoleCommit, Text: text, TS: seconds(p[1])})
		b.Results = append(b.Results, Result{Key: key, Output: p[0], TS: seconds(p[2])})
	}
	return b, nil
}

func skipRepo(root string, err error) error {
	slog.Warn(i18n.T("đọc commit lỗi, chờ repo có thay đổi mới đọc lại", "reading commits failed, waiting for the repo to change"), "repo", root, "err", err)
	return nil
}

func gitLog(ctx context.Context, root string, tips, seen []string) (string, error) {
	revs := strings.Join(tips, "\n")
	if len(seen) > 0 {
		revs += "\n^" + strings.Join(seen, "\n^")
	}
	return gitOut(ctx, root, revs+"\n", "log", "--stdin", "--no-merges", "--reverse", "-n", strconv.Itoa(maxCommits), "--format=%h%x1f%at%x1f%ct%x1f%B%x1e")
}

func gitOut(ctx context.Context, root, stdin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "log.showSignature=false"}, args...)...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", errors.New("git " + args[0] + ": " + strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}

var trailer = regexp.MustCompile(`(?im)^\s*(?:(?:co-authored-by|signed-off-by|reviewed-by|change-id|claude-session):.*|🤖 generated with .*)$`)

func commitText(s string) string { return strings.TrimSpace(trailer.ReplaceAllString(s, "")) }

func seconds(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0
	}
	return n * 1000
}
