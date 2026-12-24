package search

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/meili"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
)

const widePool = 1000

type Finder interface {
	Find(ctx context.Context, q meili.Query) ([]int64, error)
}

func Quick(ctx context.Context, st *store.Store, fd Finder, query Query, f store.Filter, limit int) ([]Result, i18n.Text, error) {
	if len(textx.Words(query.Text)) == 0 {
		return latest(ctx, st, query, f, limit)
	}
	if len(f.Roles) == 0 {
		f.Roles = spoken
	}
	var note i18n.Text
	ids, err := quick(ctx, st, fd, query, f)
	if err != nil {
		note = i18n.Textf("tìm bằng SQLite vì %v", "searched with SQLite because %v", err)
		if ids, err = st.MatchText(ctx, matchQuery(query.Text), f, pool); err != nil {
			return nil, note, err
		}
	}
	ids = ids[:min(len(ids), pool)]
	hits, err := st.Hits(ctx, ids)
	if err != nil {
		return nil, note, err
	}
	score := rank(hits, ids, nil, false)
	sort.SliceStable(ids, func(i, j int) bool { return score[ids[i]] > score[ids[j]] })
	out, err := results(ctx, st, hits, ids, textx.Words(textx.Fold(query.Text)), query.Exclude, limit)
	return out, note, err
}

var errTools = i18n.Errorf("lệnh của tool không nằm trong Meilisearch", "tool commands are not in Meilisearch")

func quick(ctx context.Context, st *store.Store, fd Finder, query Query, f store.Filter) ([]int64, error) {
	if slices.Contains(f.Roles, "tool") {
		return nil, errTools
	}
	q := meili.Query{Text: query.Text, Limit: pool}
	if f.File != "" || f.Title != "" || len(f.Not) > 0 || len(query.Exclude) > 0 || f.Archived {
		q.Limit = widePool
	}
	add := func(field string, values []string) {
		for i, v := range values {
			values[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
		}
		q.Filter = append(q.Filter, field+" IN ["+strings.Join(values, ", ")+"]")
	}
	if f.ProjectUID != "" {
		places, err := st.Places(ctx, f.ProjectUID)
		if err != nil {
			return nil, err
		}
		add("place", places)
	}
	add("role", append([]string{}, f.Roles...))
	if f.Agent != "" {
		add("agent", []string{f.Agent})
	}
	if f.SessionUID != "" {
		add("session", []string{f.SessionUID})
	}
	if f.Sessions != nil {
		add("session", append([]string{}, f.Sessions...))
	}
	if f.From > 0 {
		q.Filter = append(q.Filter, fmt.Sprintf("ts >= %d", f.From))
	}
	if f.To > 0 {
		q.Filter = append(q.Filter, fmt.Sprintf("ts < %d", f.To))
	}
	ids, err := fd.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	return st.Keep(ctx, ids, f)
}
