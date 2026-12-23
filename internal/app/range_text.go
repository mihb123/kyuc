package app

import (
	"fmt"
	"strings"

	"github.com/mihb123/kyuc/internal/textx"
)

func RangeText(v RangeView, format string, width int, roles []string) string {
	all := len(roles) == 0
	var b strings.Builder
	fmt.Fprintf(&b, "%s..%s · %s\n%s → %s · %d commit", v.From, v.To, v.Repo, Time(v.Start), Time(v.End), len(v.Commits))
	if v.Stat != "" {
		fmt.Fprintf(&b, " · %s", v.Stat)
	}
	fmt.Fprintf(&b, "\n\nCommit (%d):\n", len(v.Commits))
	for _, c := range v.Commits {
		ref := c.Ref
		if ref == "" {
			ref = "không có agent nào chạy lệnh commit này"
		} else if c.Guess {
			ref += " (đoán theo giờ)"
		}
		fmt.Fprintf(&b, "  %s  %s  %s  %s\n      %s\n", c.Hash, Time(c.At), c.Author, c.Subject, ref)
	}
	if all {
		fmt.Fprintf(&b, "\nFile đã đổi (%d):\n", len(v.Files))
		for _, f := range v.Files {
			fmt.Fprintf(&b, "  +%s -%s  %s\n", f.Added, f.Deleted, f.Path)
		}
	}
	if len(v.Decisions) > 0 {
		fmt.Fprintf(&b, "\nQuyết định (%d):\n", len(v.Decisions))
		b.WriteString(DecisionsText(v.Decisions))
	}
	if all || len(v.Sessions) > 0 {
		fmt.Fprintf(&b, "\nPhiên chat (%d):\n", len(v.Sessions))
	}
	for _, s := range v.Sessions {
		b.WriteString("\n")
		if format != "outline" {
			b.WriteString(ViewText(View{Session: s.Session, Parent: s.Session.ParentUID, Messages: s.Messages}, width))
		} else {
			rangeSession(&b, s, all)
		}
		if all && s.Children > 0 {
			fmt.Fprintf(&b, "  còn %d phiên con, xem: kyuc tree %s\n", s.Children, s.Session.UID)
		}
	}
	if v.Patch != "" {
		fmt.Fprintf(&b, "\nDiff %s..%s:\n\n%s", v.From, v.To, v.Patch)
	}
	return b.String()
}

func rangeSession(b *strings.Builder, r RangeSession, files bool) {
	s := r.Session
	fmt.Fprintf(b, "%s · %s · tin %d-%d", s.UID, s.Project, r.From, r.To)
	if s.Title != "" {
		fmt.Fprintf(b, " · %s", textx.Short(s.Title, 70))
	}
	if s.ParentUID != "" {
		fmt.Fprintf(b, "\n  được gọi từ %s", s.ParentUID)
	}
	b.WriteString("\n")
	for _, m := range r.Messages {
		before := ""
		if m.N < r.From {
			before = "(trước khoảng này) "
		}
		fmt.Fprintf(b, "  #%-5d %s%s\n", m.N, before, textx.Short(m.Text, 200))
	}
	if files && len(r.Files) > 0 {
		fmt.Fprintf(b, "  sửa: %s\n", strings.Join(r.Files, ", "))
	}
}
