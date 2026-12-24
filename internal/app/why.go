package app

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mihb123/kyuc/internal/blame"
	"github.com/mihb123/kyuc/internal/search"
	"github.com/mihb123/kyuc/internal/store"
)

const (
	shortPrompt = 80
	maxPrompts  = 4
	maxNotes    = 4
	maxParents  = 8
	WhyWidth    = 900
)

var approval = regexp.MustCompile(`(?i)^\s*(ok|oke|okay|ừ|uh|đồng ý|duyệt|chốt|được|làm (đi|luôn|tiếp|theo|như)|tiếp|triển khai|theo (đề xuất|phương án)|chọn|yes|yep|go|continue|proceed|do it)([\s,.!]|$)`)

type Said struct {
	Ref  string `json:"ref"`
	At   int64  `json:"at"`
	Text string `json:"text"`
}

type Origin struct {
	Lines     []blame.Range    `json:"lines"`
	Prompts   []Said           `json:"prompts,omitempty"`
	Proposal  *Said            `json:"proposal,omitempty"`
	Handoffs  []Said           `json:"handoffs,omitempty"`
	Notes     []Said           `json:"notes,omitempty"`
	Decisions []store.Decision `json:"decisions,omitempty"`
	Terms     []string         `json:"terms,omitempty"`
}

func (o Origin) ask() Said {
	if len(o.Prompts) > 0 {
		return o.Prompts[len(o.Prompts)-1]
	}
	if len(o.Handoffs) > 0 {
		return o.Handoffs[0]
	}
	return Said{}
}

type chat struct {
	store.Session
	msgs []store.Message
}

type tracer struct {
	app       *App
	base      string
	lines     []string
	chats     map[string]*chat
	decisions []store.Decision
}

func (a *App) Why(ctx context.Context, target string, roles []string) ([]Origin, error) {
	src, err := a.source(ctx, target)
	if err != nil {
		return nil, err
	}
	return whyOp.read(ctx, a, whyIn{src, roles})
}

func (a *App) why(ctx context.Context, in whyIn) ([]Origin, error) {
	rs, err := a.match(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	t := &tracer{app: a, base: filepath.Base(in.Source.Rel), lines: in.Source.Lines, chats: map[string]*chat{}}
	if t.decisions, err = a.Store.Decisions(ctx, "", true, -1); err != nil {
		return nil, err
	}
	var out []Origin
	at := map[string]int{}
	for _, r := range rs {
		key := r.Source + r.Commit
		var c *chat
		var turn, n int
		if r.Ref != "" {
			var uid string
			if uid, n, err = SplitRef(r.Ref); err != nil {
				return nil, err
			}
			if c, err = t.chat(ctx, uid); err != nil {
				return nil, err
			}
			turn = c.turn(n)
			key = search.Ref(uid, c.number(turn))
		}
		i, seen := at[key]
		if !seen {
			i = len(out)
			at[key] = i
			out = append(out, Origin{Terms: []string{t.base}})
			if c != nil {
				if err := t.asks(ctx, &out[i], c, turn); err != nil {
					return nil, err
				}
			}
		}
		o := &out[i]
		o.Lines = append(o.Lines, r)
		for _, name := range names.FindAllString(strings.Join(t.lines[r.From-1:min(r.To, len(t.lines))], "\n"), -1) {
			if !slices.Contains(o.Terms, name) {
				o.Terms = append(o.Terms, name)
			}
		}
		if c != nil {
			t.notes(o, c, turn, n)
		}
	}
	for i := range out {
		ask := out[i].ask()
		for j := range out[i].Lines {
			out[i].Lines[j].Ask, out[i].Lines[j].AskRef = ask.Text, ask.Ref
		}
		out[i].keep(in.Roles)
	}
	return out, nil
}

func Ranges(os []Origin) []blame.Range {
	var out []blame.Range
	for _, o := range os {
		out = append(out, o.Lines...)
	}
	slices.SortFunc(out, func(a, b blame.Range) int { return a.From - b.From })
	return out
}

var names = regexp.MustCompile(`\b([a-z]+[A-Z]|[A-Z][a-z0-9]+[A-Z]|[A-Za-z]+_[A-Za-z])\w*\b`)

var lineSuffix = regexp.MustCompile(`:\d+(-\d+)?$`)

func HasLines(target string) bool { return lineSuffix.MatchString(target) }

func (t *tracer) chat(ctx context.Context, uid string) (*chat, error) {
	if c, ok := t.chats[uid]; ok {
		return c, nil
	}
	s, err := t.app.Store.Session(ctx, uid)
	if err != nil {
		return nil, err
	}
	msgs, err := t.app.Store.Messages(ctx, s.ID, 0, 0, false)
	if err != nil {
		return nil, err
	}
	t.chats[uid] = &chat{s, msgs}
	return t.chats[uid], nil
}

func mentions(text string, terms []string) bool {
	return slices.ContainsFunc(terms, func(t string) bool { return strings.Contains(text, t) })
}

func (c *chat) said(i int) Said {
	return Said{Ref: search.Ref(c.UID, c.msgs[i].N), At: c.msgs[i].TS, Text: c.msgs[i].Text}
}

func (c *chat) number(i int) int {
	if i < 0 {
		return 0
	}
	return c.msgs[i].N
}

func (c *chat) after(ts int64) int {
	n := 0
	for _, m := range c.msgs {
		if m.TS <= ts {
			n = m.N + 1
		}
	}
	return n
}

func (c *chat) prev(before int, roles ...string) int {
	for i := before - 1; i >= 0; i-- {
		if slices.Contains(roles, c.msgs[i].Role) {
			return i
		}
	}
	return -1
}

func (c *chat) turn(n int) int {
	end := len(c.msgs)
	for end > 0 && c.msgs[end-1].N >= n {
		end--
	}
	if i := c.prev(end, "user"); i >= 0 {
		return i
	}
	return c.prev(end, "agent")
}

func (c *chat) end(turn int) int {
	for i := turn + 1; i < len(c.msgs); i++ {
		if c.msgs[i].Role == c.msgs[max(turn, 0)].Role {
			return i
		}
	}
	return len(c.msgs)
}

func (t *tracer) asks(ctx context.Context, o *Origin, c *chat, turn int) error {
	for range maxParents {
		if turn >= 0 && c.msgs[turn].Role == "user" {
			c.prompts(o, turn)
			return nil
		}
		if turn >= 0 {
			o.Handoffs = append([]Said{c.said(turn)}, o.Handoffs...)
		}
		if c.ParentUID == "" {
			return nil
		}
		started := c.StartedAt
		p, err := t.chat(ctx, c.ParentUID)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		n, err := t.app.Store.MessageN(ctx, p.ID, c.ParentKey)
		if err != nil {
			return err
		}
		if n == 0 {
			n = p.after(started)
		}
		c, turn = p, p.turn(n)
	}
	return nil
}

func (c *chat) prompts(o *Origin, turn int) {
	for i := turn; i >= 0 && len(o.Prompts) < maxPrompts; i = c.prev(i, "user") {
		o.Prompts = append([]Said{c.said(i)}, o.Prompts...)
		text := c.msgs[i].Text
		if utf8.RuneCountInString(text) >= shortPrompt && !approval.MatchString(text) {
			return
		}
		if j := i - 1; o.Proposal == nil && j >= 0 && c.msgs[j].Role == "assistant" {
			s := c.said(j)
			o.Proposal = &s
		}
	}
}

func (t *tracer) notes(o *Origin, c *chat, turn, n int) {
	add := func(i int) {
		s := c.said(i)
		if o.Proposal != nil && o.Proposal.Ref == s.Ref || slices.ContainsFunc(o.Notes, func(x Said) bool { return x.Ref == s.Ref }) {
			return
		}
		o.Notes = append(o.Notes, s)
	}
	end := c.end(turn)
	before, last := -1, -1
	for i := turn + 1; i < end; i++ {
		if c.msgs[i].Role != "assistant" {
			continue
		}
		if c.msgs[i].N < n {
			before = i
		}
		last = i
	}
	if before >= 0 && len(o.Notes) < maxNotes {
		add(before)
	}
	for i := turn + 1; i < end && len(o.Notes) < maxNotes; i++ {
		if c.msgs[i].Role == "assistant" && mentions(c.msgs[i].Text, o.Terms) {
			add(i)
		}
	}
	if last >= 0 {
		add(last)
	}
	slices.SortFunc(o.Notes, func(a, b Said) int { return int(a.At - b.At) })
	from, to := c.number(turn), int(^uint(0)>>1)
	if end < len(c.msgs) {
		to = c.msgs[end].N
	}
	for _, d := range t.decisions {
		if d.Session != c.UID || slices.ContainsFunc(o.Decisions, func(x store.Decision) bool { return x.UID == d.UID }) {
			continue
		}
		in := d.N >= from && d.N < to
		if d.N == 0 && turn >= 0 {
			in = d.CreatedAt >= c.msgs[turn].TS && (end == len(c.msgs) || d.CreatedAt < c.msgs[end].TS)
		}
		if in {
			o.Decisions = append(o.Decisions, d)
		}
	}
}

func (o *Origin) keep(roles []string) {
	if len(roles) == 0 {
		return
	}
	if !slices.Contains(roles, "user") {
		o.Prompts = nil
	}
	if !slices.Contains(roles, "agent") {
		o.Handoffs = nil
	}
	if !slices.Contains(roles, "assistant") {
		o.Proposal, o.Notes = nil, nil
	}
	if !slices.Contains(roles, "decision") {
		o.Decisions = nil
	}
}
