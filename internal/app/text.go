package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/blame"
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

func ViewText(v View, width int) string {
	var b strings.Builder
	s := v.Session
	fmt.Fprintf(&b, "%s · %s · %s · %s\n%s → %s · %d tin", s.UID, s.Project, s.Host+":"+s.Root, s.Model, Time(s.StartedAt), Time(s.UpdatedAt), s.Messages)
	if s.Title != "" {
		fmt.Fprintf(&b, "\n%s", s.Title)
	}
	if v.Parent != "" {
		fmt.Fprintf(&b, "\nđược gọi từ %s", v.Parent)
	}
	b.WriteString("\n")
	for _, m := range v.Messages {
		if m.Role == "tool" {
			mark := ""
			if m.Failed {
				mark = " (lỗi)"
			}
			fmt.Fprintf(&b, "\n#%d %s%s: %s\n", m.N, m.Tool, mark, m.Input)
			if m.Output != "" {
				fmt.Fprintf(&b, "  → %s\n", strings.ReplaceAll(clip(m.Output, width), "\n", "\n    "))
			}
			continue
		}
		fmt.Fprintf(&b, "\n#%d [%s] %s\n%s\n", m.N, Time(m.TS), roleNames[m.Role], clip(m.Text, width))
	}
	if len(v.Children) > 0 {
		b.WriteString("\nPhiên con:\n")
		for _, c := range v.Children {
			fmt.Fprintf(&b, "  %s  %s  %d tin  %s\n", Time(c.StartedAt), c.UID, c.Messages, textx.Short(c.Title, 70))
		}
	}
	return b.String()
}

func clip(s string, width int) string {
	if width <= 0 {
		return s
	}
	return textx.Truncate(s, width, 0)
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

func BlameText(rs []blame.Range) string {
	var b strings.Builder
	for _, r := range rs {
		lines := fmt.Sprintf("%d", r.From)
		if r.To != r.From {
			lines = fmt.Sprintf("%d-%d", r.From, r.To)
		}
		if r.Source == blame.SourceNone {
			who := "chưa commit, không rõ ai sửa"
			if r.Commit != "" {
				who = "commit " + r.Commit + ", không thấy phiên chat nào"
			}
			fmt.Fprintf(&b, "%s  %s\n", lines, who)
			continue
		}
		sure := ""
		if r.Source == blame.SourceCommit {
			sure = " (đoán theo commit " + r.Commit + ")"
		}
		fmt.Fprintf(&b, "%s  [%s] %s%s  %s\n", lines, Time(r.At), r.Agent, sure, r.Ref)
		if r.Ask != "" {
			fmt.Fprintf(&b, "    yêu cầu %s: %s\n", r.AskRef, textx.Short(r.Ask, 200))
		}
	}
	return b.String()
}
