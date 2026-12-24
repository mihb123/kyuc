package app

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

var roleNames = map[string]string{"user": "bạn", "agent": "agent khác", "assistant": "agent", "tool": "tool", "decision": "QUYẾT ĐỊNH"}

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
		b.WriteString("Không có kết quả. Thử cách diễn đạt khác, viết có dấu, hoặc tìm ở mọi dự án.\n")
		return b.String()
	}
	for i, r := range rs {
		who := roleNames[r.Role]
		if r.Agent != "" {
			who += " · " + r.Agent
		}
		fmt.Fprintf(&b, "%d. [%s] %s · %s", i+1, Time(r.At), r.Project, who)
		if r.Title != "" {
			fmt.Fprintf(&b, " · %s", textx.Short(r.Title, 70))
		}
		if r.Replaced != "" {
			fmt.Fprintf(&b, " · đã thay bằng %s", r.Replaced)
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
	fmt.Fprintf(b, "%s · %s · %s · %s\n%s → %s · %d tin", s.UID, s.Project, s.Host+":"+s.Root, s.Model, Time(s.StartedAt), Time(s.UpdatedAt), s.Messages)
	if s.Title != "" {
		fmt.Fprintf(b, "\n%s", s.Title)
	}
	if s.Archived {
		b.WriteString("\nđã lưu trữ")
	}
	if v.Parent != "" {
		fmt.Fprintf(b, "\nđược gọi từ %s", v.Parent)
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
		b.WriteString("\nPhiên con:\n")
		for _, c := range v.Children {
			fmt.Fprintf(&b, "  %s  %s  %d tin  %s\n", Time(c.StartedAt), c.UID, c.Messages, textx.Short(c.Title, 70))
		}
	}
	return b.String(), 0
}

func messageText(m store.Message, p Page) string {
	if m.Role != "tool" {
		return fmt.Sprintf("#%d [%s] %s\n%s\n", m.N, Time(m.TS), roleNames[m.Role], clip(m.Text, p.Width))
	}
	mark := ""
	if m.Failed {
		mark = " (lỗi)"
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
		b.WriteString("\nLời đã nói:\n")
	case len(v.Messages) > 0:
		b.WriteString("\nYêu cầu:\n")
	}
	for _, m := range v.Messages {
		fmt.Fprintf(&b, "  #%-5d %s\n", m.N, textx.Short(m.Text, 160))
	}
	if len(v.Decisions) > 0 {
		b.WriteString("\nQuyết định:\n")
		for _, d := range v.Decisions {
			fmt.Fprintf(&b, "  %s  %s → %s\n", d.UID, textx.Short(d.Title, 70), textx.Short(d.Choice, 90))
		}
	}
	if len(v.Files) > 0 {
		fmt.Fprintf(&b, "\nFile đã sửa (%d):\n", len(v.Files))
		for _, f := range v.Files {
			fmt.Fprintf(&b, "  %s\n", f)
		}
	}
	if len(v.Children) > 0 {
		fmt.Fprintf(&b, "\n%d phiên con, xem: kyuc tree %s\n", len(v.Children), v.Session.UID)
	}
	return b.String()
}

func TreeText(n Node) string {
	var b strings.Builder
	var walk func(n Node, pad string)
	walk = func(n Node, pad string) {
		s := n.Session
		fmt.Fprintf(&b, "%s  %d tin  %s  %s\n", s.UID, s.Messages, Time(s.StartedAt), textx.Short(s.Title, 70))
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
			fmt.Fprintf(&b, "chưa gộp %s vì khác repo: %s\n", g.Name, strings.Join(g.Conflict, ", "))
			continue
		}
		fmt.Fprintf(&b, "đã gộp %s: %s\n", g.Name, strings.Join(g.Paths, ", "))
	}
	return b.String()
}

func DecisionsText(ds []store.Decision) string {
	if len(ds) == 0 {
		return "Chưa có quyết định nào được ghi.\n"
	}
	var b strings.Builder
	for _, d := range ds {
		fmt.Fprintf(&b, "%s  [%s] %s · %s\n  Chọn: %s\n", d.UID, Time(d.CreatedAt), d.Project, d.Title, d.Choice)
		if d.Why != "" {
			fmt.Fprintf(&b, "  Vì: %s\n", d.Why)
		}
		if d.Rejected != "" {
			fmt.Fprintf(&b, "  Đã loại: %s\n", d.Rejected)
		}
		if d.Session != "" {
			fmt.Fprintf(&b, "  Chat gốc: %s\n", search.Ref(d.Session, d.N))
		}
		if d.ReplacedBy != "" {
			fmt.Fprintf(&b, "  Đã thay bằng: %s\n", d.ReplacedBy)
		}
	}
	return b.String()
}
