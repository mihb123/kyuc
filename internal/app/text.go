package app

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

func roleName(role string) string {
	switch role {
	case "user":
		return i18n.T("bạn", "you")
	case "agent":
		return i18n.T("agent khác", "another agent")
	case "assistant":
		return "agent"
	case "decision":
		return i18n.T("QUYẾT ĐỊNH", "DECISION")
	case "commit":
		return "commit"
	}
	return role
}

func MessageCount(n int) string { return i18n.N(n, "%d tin", "%d message", "%d messages") }

func RulesText(rs []store.Rule) string {
	if len(rs) == 0 {
		return i18n.T("Chưa có luật nào. Thêm bằng: kyuc config project <DỰ ÁN> <THƯ MỤC>...\n", "No rules yet. Add one with: kyuc config project <PROJECT> <FOLDER>...\n")
	}
	folders := map[string][]string{}
	for _, r := range rs {
		folders[r.Project] = append(folders[r.Project], r.Folder)
	}
	var b strings.Builder
	for _, p := range slices.Sorted(maps.Keys(folders)) {
		slices.Sort(folders[p])
		fmt.Fprintf(&b, "%s  <-  %s\n", p, strings.Join(folders[p], ", "))
	}
	return b.String()
}

func SessionCount(n int) string { return i18n.N(n, "%d phiên", "%d session", "%d sessions") }

func Time(ms int64) string {
	if ms == 0 {
		return "-"
	}
	return time.UnixMilli(ms).Format("2006-01-02 15:04")
}

func SearchText(rs []search.Result, note string) string {
	var b strings.Builder
	if note != "" {
		fmt.Fprintf(&b, "(%s)\n", note)
	}
	if len(rs) == 0 {
		b.WriteString(i18n.T("Không có kết quả. Thử cách diễn đạt khác, viết có dấu, hoặc tìm ở mọi dự án.\n", "No results. Try other words, or search every project.\n"))
		return b.String()
	}
	for i, r := range rs {
		who := roleName(r.Role)
		if r.Commit != "" {
			who += " " + r.Commit
		}
		if r.Agent != "" && r.Agent != "git" {
			who += " · " + r.Agent
		}
		fmt.Fprintf(&b, "%d. [%s] %s · %s", i+1, Time(r.At), r.Project, who)
		if r.Title != "" {
			fmt.Fprintf(&b, " · %s", textx.Short(r.Title, 70))
		}
		if r.Replaced != "" {
			fmt.Fprintf(&b, i18n.T(" · đã thay bằng %s", " · replaced by %s"), r.Replaced)
		}
		if r.Decision != "" {
			fmt.Fprintf(&b, "\n   id %s", r.Decision)
		}
		if r.Ref != "" {
			fmt.Fprintf(&b, "\n   %s", r.Ref)
		}
		fmt.Fprintf(&b, "\n   %s\n", r.Snippet)
	}
	return b.String()
}

func head(b *strings.Builder, v View) {
	s := v.Session
	fmt.Fprintf(b, "%s · %s · %s · %s\n%s → %s · %s", s.UID, s.Project, s.Host+":"+s.Root, s.Model, Time(s.StartedAt), Time(s.UpdatedAt), MessageCount(s.Messages))
	if s.Title != "" {
		fmt.Fprintf(b, "\n%s", s.Title)
	}
	if s.Archived {
		b.WriteString(i18n.T("\nđã lưu trữ", "\narchived"))
	}
	if v.Parent != "" {
		fmt.Fprintf(b, i18n.T("\nđược gọi từ %s", "\ncalled from %s"), v.Parent)
	}
	b.WriteString("\n")
}

type Page struct {
	Steps bool
	Width int
	Max   int
}

const stepWidth = 400

func ViewText(v View, width int) string {
	s, _ := PageText(v, Page{Width: width})
	return s
}

func PageText(v View, p Page) (string, int) {
	var b strings.Builder
	head(&b, v)
	if p.Max > 0 && (p.Width <= 0 || p.Width > p.Max) {
		p.Width = p.Max
	}
	size, tool := utf8.RuneCountInString(b.String()), false
	for i, m := range v.Messages {
		s := messageText(m, p)
		if !p.Steps || !tool || m.Role != "tool" {
			s = "\n" + s
		}
		tool = m.Role == "tool"
		size += utf8.RuneCountInString(s)
		if p.Max > 0 && size > p.Max && i > 0 {
			return b.String(), m.N
		}
		b.WriteString(s)
	}
	if len(v.Children) > 0 {
		b.WriteString(i18n.T("\nPhiên con:\n", "\nChild sessions:\n"))
		for _, c := range v.Children {
			fmt.Fprintf(&b, "  %s  %s  %s  %s\n", Time(c.StartedAt), c.UID, MessageCount(c.Messages), textx.Short(c.Title, 70))
		}
	}
	return b.String(), 0
}

func messageText(m store.Message, p Page) string {
	if m.Role != "tool" {
		who := roleName(m.Role)
		if m.Role == "commit" {
			who += " " + m.Output
		}
		return fmt.Sprintf("#%d [%s] %s\n%s\n", m.N, Time(m.TS), who, clip(m.Text, p.Width))
	}
	mark := ""
	if m.Failed {
		mark = i18n.T(" (lỗi)", " (failed)")
	}
	if p.Steps {
		return fmt.Sprintf("#%d %s%s: %s\n", m.N, m.Tool, mark, textx.Short(m.Input, stepWidth))
	}
	s := fmt.Sprintf("#%d %s%s: %s\n", m.N, m.Tool, mark, m.Input)
	if m.Output != "" {
		s += fmt.Sprintf("  → %s\n", strings.ReplaceAll(clip(m.Output, p.Width), "\n", "\n    "))
	}
	return s
}

func OutlineText(v View) string {
	var b strings.Builder
	head(&b, v)
	switch {
	case slices.ContainsFunc(v.Messages, func(m store.Message) bool { return m.Role == "assistant" }):
		b.WriteString(i18n.T("\nLời đã nói:\n", "\nMessages:\n"))
	case len(v.Messages) > 0:
		b.WriteString(i18n.T("\nYêu cầu:\n", "\nRequests:\n"))
	}
	for _, m := range v.Messages {
		fmt.Fprintf(&b, "  #%-5d %s\n", m.N, textx.Short(m.Text, 160))
	}
	if len(v.Decisions) > 0 {
		b.WriteString(i18n.T("\nQuyết định:\n", "\nDecisions:\n"))
		for _, d := range v.Decisions {
			fmt.Fprintf(&b, "  %s  %s → %s\n", d.UID, textx.Short(d.Title, 70), textx.Short(d.Choice, 90))
		}
	}
	if len(v.Files) > 0 {
		fmt.Fprintf(&b, i18n.T("\nFile đã sửa (%d):\n", "\nEdited files (%d):\n"), len(v.Files))
		for _, f := range v.Files {
			fmt.Fprintf(&b, "  %s\n", f)
		}
	}
	if len(v.Children) > 0 {
		fmt.Fprintf(&b, i18n.T("\n%s, xem: kyuc tree %s\n", "\n%s, see: kyuc tree %s\n"), i18n.N(len(v.Children), "%d phiên con", "%d child session", "%d child sessions"), v.Session.UID)
	}
	return b.String()
}

func TreeText(n Node) string {
	var b strings.Builder
	var walk func(n Node, pad string)
	walk = func(n Node, pad string) {
		s := n.Session
		fmt.Fprintf(&b, "%s  %s  %s  %s\n", s.UID, MessageCount(s.Messages), Time(s.StartedAt), textx.Short(s.Title, 70))
		for i, c := range n.Children {
			mark, next := "├─ ", "│  "
			if i == len(n.Children)-1 {
				mark, next = "└─ ", "   "
			}
			b.WriteString(pad + mark)
			walk(c, pad+next)
		}
	}
	walk(n, "")
	return b.String()
}

func clip(s string, width int) string {
	if width <= 0 {
		return s
	}
	return textx.Truncate(s, width, 0)
}

func SameNameText(gs []store.SameName) string {
	var b strings.Builder
	for _, g := range gs {
		if g.Conflict != nil {
			fmt.Fprintf(&b, i18n.T("chưa gộp %s vì khác repo: %s\n", "%s not merged, the repos differ: %s\n"), g.Name, strings.Join(g.Conflict, ", "))
			continue
		}
		fmt.Fprintf(&b, i18n.T("đã gộp %s: %s\n", "merged %s: %s\n"), g.Name, strings.Join(g.Paths, ", "))
	}
	return b.String()
}

func DecisionsText(ds []store.Decision) string {
	if len(ds) == 0 {
		return i18n.T("Chưa có quyết định nào được ghi.\n", "No decisions recorded yet.\n")
	}
	var b strings.Builder
	for _, d := range ds {
		fmt.Fprintf(&b, i18n.T("%s  [%s] %s · %s\n  Chọn: %s\n", "%s  [%s] %s · %s\n  Chose: %s\n"), d.UID, Time(d.CreatedAt), d.Project, d.Title, d.Choice)
		if d.Why != "" {
			fmt.Fprintf(&b, i18n.T("  Vì: %s\n", "  Why: %s\n"), d.Why)
		}
		if d.Rejected != "" {
			fmt.Fprintf(&b, i18n.T("  Đã loại: %s\n", "  Rejected: %s\n"), d.Rejected)
		}
		if d.Session != "" {
			fmt.Fprintf(&b, i18n.T("  Chat gốc: %s\n", "  Source chat: %s\n"), search.Ref(d.Session, d.N))
		}
		if d.ReplacedBy != "" {
			fmt.Fprintf(&b, i18n.T("  Đã thay bằng: %s\n", "  Replaced by: %s\n"), d.ReplacedBy)
		}
	}
	return b.String()
}
