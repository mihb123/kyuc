package blame

import (
	"context"
	"math"
	"os/exec"
	"strconv"
	"strings"
)

const commitSlack = 5_000

type commit struct {
	hash, subject        string
	author, since, until int64
}

func gitBlame(ctx context.Context, dir, name string, lines int) []commit {
	out := make([]commit, lines)
	older, last := history(ctx, dir, name)
	for i := range out {
		out[i] = commit{since: last, until: math.MaxInt64}
	}
	b, err := exec.CommandContext(ctx, "git", "-C", dir, "blame", "--line-porcelain", "--", name).Output()
	if err != nil {
		return out
	}
	var c commit
	full, line := "", 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "\t") {
			if strings.Trim(full, "0") != "" && line >= 1 && line <= lines {
				c.hash, c.since = full[:10], older[full]
				if c.since >= c.until {
					c.since = 0
				}
				out[line-1] = c
			}
			continue
		}
		key, value, _ := strings.Cut(l, " ")
		switch key {
		case "author-time":
			c.author = seconds(value)
		case "committer-time":
			c.until = seconds(value) + commitSlack
		case "summary":
			c.subject = value
		default:
			if f := strings.Fields(value); len(key) == 40 && len(f) >= 2 && strings.Trim(key, "0123456789abcdef") == "" {
				full = key
				line, _ = strconv.Atoi(f[1])
			}
		}
	}
	return out
}

func history(ctx context.Context, dir, name string) (map[string]int64, int64) {
	older := map[string]int64{}
	b, err := exec.CommandContext(ctx, "git", "-C", dir, "log", "--follow", "--format=%H %at", "--", name).Output()
	if err != nil {
		return older, 0
	}
	newer, last := "", int64(0)
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		hash, at, _ := strings.Cut(l, " ")
		if newer == "" {
			last = seconds(at)
		} else {
			older[newer] = seconds(at)
		}
		newer = hash
	}
	return older, last
}

func seconds(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n * 1000
}
