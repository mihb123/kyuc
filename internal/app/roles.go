package app

import (
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

var (
	AllRoles  = []string{"user", "agent", "assistant", "decision", "tool"}
	FindRoles = []string{"user", "agent", "assistant", "decision", "commit", "tool"}
	SaidRoles = []string{"user", "agent", "assistant", "decision"}
)

func ExpandRoles(in, can []string) ([]string, error) {
	var out []string
	for _, r := range in {
		r = strings.TrimSpace(r)
		if !slices.Contains(can, r) {
			return nil, i18n.Errorf("không có loại %q, chỉ có %s", "no role %q, use one of: %s", r, strings.Join(can, ", "))
		}
		out = append(out, r)
		if r == "agent" {
			out = append(out, "assistant")
		}
	}
	return out, nil
}

func only(ms []store.Message, roles []string) []store.Message {
	if len(roles) == 0 {
		return ms
	}
	var out []store.Message
	for _, m := range ms {
		if slices.Contains(roles, m.Role) {
			out = append(out, m)
		}
	}
	return out
}
