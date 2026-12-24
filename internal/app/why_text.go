package app

import (
	"fmt"
	"strings"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/textx"
)

const maxSpans = 12

func WhyText(os []Origin, width int) string {
	var b strings.Builder
	for i, o := range os {
		if i > 0 {
			b.WriteString("\n")
		}
		first := o.Lines[0]
		fmt.Fprintf(&b, i18n.T("Dòng %s", "Lines %s"), spans(o.Lines))
		if first.Source == blame.SourceNone {
			fmt.Fprintf(&b, "  %s\n", unknown(first))
			continue
		}
		fmt.Fprintf(&b, "  [%s] %s  %s\n", Time(first.At), first.Agent, first.Ref)
		if g := guesses(o.Lines); len(g) > 0 {
			fmt.Fprintf(&b, i18n.T("  Đoán theo giờ commit: dòng %s\n", "  Guessed from the commit time: lines %s\n"), spans(g))
		}
		o.words(&b, width)
		for _, d := range o.Decisions {
			fmt.Fprintf(&b, i18n.T("  Quyết định trong lượt chat này  %s · %s\n    Chọn: %s\n", "  Decision in this turn  %s · %s\n    Chose: %s\n"), d.UID, d.Title, d.Choice)
			if d.Why != "" {
				fmt.Fprintf(&b, i18n.T("    Vì: %s\n", "    Why: %s\n"), d.Why)
			}
			if d.Rejected != "" {
				fmt.Fprintf(&b, i18n.T("    Đã loại: %s\n", "    Rejected: %s\n"), d.Rejected)
			}
		}
	}
	return b.String()
}

func (o Origin) words(b *strings.Builder, width int) {
	for j, p := range o.Prompts {
		label := i18n.T("Bạn yêu cầu", "You asked")
		if j < len(o.Prompts)-1 {
			label = i18n.T("Bạn nói trước đó", "You said before")
		}
		said(b, label, p, width)
	}
	if o.Proposal != nil {
		said(b, i18n.T("Agent đề xuất trước khi bạn trả lời", "The agent proposed before your reply"), *o.Proposal, width)
	}
	for _, h := range o.Handoffs {
		said(b, i18n.T("Agent giao việc cho agent", "One agent asked another"), h, width)
	}
	for _, n := range o.Notes {
		if width > 0 {
			n.Text = excerpt(n.Text, o.terms)
		}
		said(b, i18n.T("Agent nói", "The agent said"), n, width)
	}
}

func said(b *strings.Builder, label string, s Said, width int) {
	fmt.Fprintf(b, "  %s  %s\n    %s\n", label, s.Ref, strings.ReplaceAll(clip(s.Text, width), "\n", "\n    "))
}

func excerpt(text string, terms []string) string {
	var hit []string
	for _, p := range strings.Split(text, "\n") {
		if mentions(p, terms) {
			hit = append(hit, strings.TrimSpace(p))
		}
	}
	if len(hit) > 0 {
		return strings.Join(hit, "\n")
	}
	first, rest, _ := strings.Cut(strings.TrimSpace(text), "\n\n")
	if strings.TrimSpace(rest) != "" {
		first += " …"
	}
	return first
}

func spans(rs []blame.Range) string {
	var merged []blame.Range
	for _, r := range rs {
		if k := len(merged) - 1; k >= 0 && merged[k].To+1 == r.From {
			merged[k].To = r.To
			continue
		}
		merged = append(merged, r)
	}
	var out []string
	for _, r := range merged[:min(len(merged), maxSpans)] {
		out = append(out, span(r))
	}
	if len(merged) > maxSpans {
		out = append(out, fmt.Sprintf(i18n.T("… (%d đoạn)", "… (%d ranges)"), len(merged)))
	}
	return strings.Join(out, ", ")
}

func guesses(rs []blame.Range) []blame.Range {
	var out []blame.Range
	for _, r := range rs {
		if r.Source == blame.SourceCommit {
			out = append(out, r)
		}
	}
	return out
}

func span(r blame.Range) string {
	if r.To == r.From {
		return fmt.Sprintf("%d", r.From)
	}
	return fmt.Sprintf("%d-%d", r.From, r.To)
}

func unknown(r blame.Range) string {
	if r.Commit != "" {
		return "commit " + r.Commit + i18n.T(", không thấy phiên chat nào", ", no session found")
	}
	return i18n.T("chưa commit, không rõ ai sửa", "not committed, author unknown")
}

func guessed(r blame.Range) string {
	if r.Source == blame.SourceCommit {
		return i18n.T(" (đoán theo commit ", " (guessed from commit ") + r.Commit + ")"
	}
	return ""
}

func BlameText(rs []blame.Range) string {
	var b strings.Builder
	for _, r := range rs {
		if r.Source == blame.SourceNone {
			fmt.Fprintf(&b, "%s  %s\n", span(r), unknown(r))
			continue
		}
		fmt.Fprintf(&b, "%s  [%s] %s%s  %s\n", span(r), Time(r.At), r.Agent, guessed(r), r.Ref)
		if r.Ask != "" {
			fmt.Fprintf(&b, i18n.T("    yêu cầu %s: %s\n", "    request %s: %s\n"), r.AskRef, textx.Short(r.Ask, 200))
		}
	}
	return b.String()
}
