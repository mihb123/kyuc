package app

import (
	"fmt"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/textx"
)

func RangeText(v RangeView, format string, width int, roles []string) string {
	all := len(roles) == 0
	var b strings.Builder
	fmt.Fprintf(&b, "%s..%s · %s\n%s → %s · %s", v.From, v.To, v.Repo, Time(v.Start), Time(v.End), i18n.N(len(v.Commits), "%d commit", "%d commit", "%d commits"))
	if v.Stat != "" {
		fmt.Fprintf(&b, " · %s", v.Stat)
	}
	fmt.Fprintf(&b, i18n.T("\n\nCommit (%d):\n", "\n\nCommits (%d):\n"), len(v.Commits))
	for _, c := range v.Commits {
		ref := c.Ref
		if ref == "" {
			ref = i18n.T("không có agent nào chạy lệnh commit này", "no agent ran this commit command")
		} else if c.Guess {
			ref += i18n.T(" (đoán theo giờ)", " (guessed from the time)")
		}
		fmt.Fprintf(&b, "  %s  %s  %s  %s\n      %s\n", c.Hash, Time(c.At), c.Author, c.Subject, ref)
	}
	if all {
		fmt.Fprintf(&b, i18n.T("\nFile đã đổi (%d):\n", "\nChanged files (%d):\n"), len(v.Files))
		for _, f := range v.Files {
			fmt.Fprintf(&b, "  +%s -%s  %s\n", f.Added, f.Deleted, f.Path)
		}
	}
	if len(v.Decisions) > 0 {
		fmt.Fprintf(&b, i18n.T("\nQuyết định (%d):\n", "\nDecisions (%d):\n"), len(v.Decisions))
		b.WriteString(DecisionsText(v.Decisions))
	}
	if all || len(v.Sessions) > 0 {
		fmt.Fprintf(&b, i18n.T("\nPhiên chat (%d):\n", "\nSessions (%d):\n"), len(v.Sessions))
	}
	for _, s := range v.Sessions {
		b.WriteString("\n")
		if format != "outline" {
			b.WriteString(ViewText(View{Session: s.Session, Parent: s.Session.ParentUID, Messages: s.Messages}, width))
		} else {
			rangeSession(&b, s, all)
		}
		if all && s.Children > 0 {
			fmt.Fprintf(&b, i18n.T("  %s, xem: kyuc tree %s\n", "  %s, see: kyuc tree %s\n"), i18n.N(s.Children, "còn %d phiên con", "%d more child session", "%d more child sessions"), s.Session.UID)
		}
	}
	if v.Patch != "" {
		fmt.Fprintf(&b, "\nDiff %s..%s:\n\n%s", v.From, v.To, v.Patch)
	}
	return b.String()
}

func rangeSession(b *strings.Builder, r RangeSession, files bool) {
	s := r.Session
	fmt.Fprintf(b, i18n.T("%s · %s · tin %d-%d", "%s · %s · messages %d-%d"), s.UID, s.Project, r.From, r.To)
	if s.Title != "" {
		fmt.Fprintf(b, " · %s", textx.Short(s.Title, 70))
	}
	if s.ParentUID != "" {
		fmt.Fprintf(b, i18n.T("\n  được gọi từ %s", "\n  called from %s"), s.ParentUID)
	}
	b.WriteString("\n")
	for _, m := range r.Messages {
		before := ""
		if m.N < r.From {
			before = i18n.T("(trước khoảng này) ", "(before this range) ")
		}
		fmt.Fprintf(b, "  #%-5d %s%s\n", m.N, before, textx.Short(m.Text, 200))
	}
	if files && len(r.Files) > 0 {
		fmt.Fprintf(b, i18n.T("  sửa: %s\n", "  edited: %s\n"), strings.Join(r.Files, ", "))
	}
}
