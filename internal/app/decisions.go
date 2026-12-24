package app

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

var properNames = regexp.MustCompile(`\b[A-Z][A-Za-z0-9]{3,}\b`)

type DecisionSource struct {
	Decision store.Decision `json:"decision"`
	Source   Origin         `json:"source"`
}

func (a *App) Decisions(ctx context.Context, s Scope, old bool, limit int) ([]store.Decision, error) {
	return decisionsOp.read(ctx, a, decisionsIn{s, old, limit})
}

func (a *App) decisions(ctx context.Context, in decisionsIn) ([]store.Decision, error) {
	f, err := a.Filter(ctx, in.Scope)
	if err != nil {
		return nil, err
	}
	return a.Store.Decisions(ctx, f.ProjectUID, in.Old, in.Limit)
}

func (a *App) DecisionSources(ctx context.Context, ds []store.Decision, roles []string) ([]DecisionSource, error) {
	return sourcesOp.read(ctx, a, sourcesIn{ds, roles})
}

func (a *App) decisionSources(ctx context.Context, in sourcesIn) ([]DecisionSource, error) {
	t := &tracer{app: a, chats: map[string]*chat{}}
	var out []DecisionSource
	for _, d := range in.Decisions {
		o := Origin{Terms: properNames.FindAllString(d.Title+" "+d.Choice, -1)}
		c, err := t.chat(ctx, d.Session)
		switch {
		case d.Session == "" || errors.Is(err, store.ErrNotFound):
		case err != nil:
			return nil, err
		default:
			n := d.N + 1
			if d.N == 0 {
				n = c.after(d.CreatedAt)
			}
			turn := c.turn(n)
			if err := t.asks(ctx, &o, c, turn); err != nil {
				return nil, err
			}
			t.notes(&o, c, turn, n)
			o.keep(in.Roles)
		}
		out = append(out, DecisionSource{d, o})
	}
	return out, nil
}

func DecisionSourcesText(ds []DecisionSource, width int) string {
	if len(ds) == 0 {
		return DecisionsText(nil)
	}
	var b strings.Builder
	for i, d := range ds {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(DecisionsText([]store.Decision{d.Decision}))
		before := b.Len()
		d.Source.words(&b, width)
		if b.Len() == before {
			b.WriteString(i18n.T("  Không tìm thấy lời nào khớp bộ lọc trong đoạn chat gốc.\n", "  Nothing in the source chat matches the filter.\n"))
		}
	}
	return b.String()
}
