package ingest

import (
	"encoding/json"
	"path"
	"path/filepath"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/source"
)

type Call struct{ Input, Output string }

func (g *Ingester) Original(uid, root string) (map[string]Call, error) {
	agent, id, _ := strings.Cut(uid, ":")
	for _, p := range g.parsers {
		if p.Agent() != agent {
			continue
		}
		for _, f := range p.Files() {
			if !mayHold(f.Path, path.Base(id)) {
				continue
			}
			calls, err := g.calls(p, f, uid, root)
			if err != nil || calls != nil {
				return calls, err
			}
		}
	}
	return nil, i18n.Errorf("log gốc của %s không còn trên máy này, hãy dùng kiểu xem full", "the original log of %s is no longer on this machine, use the full format", uid)
}

func mayHold(file, id string) bool {
	return strings.Contains(filepath.Base(file), id) || strings.Contains(file, "/"+id+"/.system_generated/")
}

func (g *Ingester) calls(p source.Parser, f source.File, uid, root string) (map[string]Call, error) {
	clean := func(s string) string { return g.red.Clean(strings.ToValidUTF8(s, "�"), root) }
	out := map[string]Call{}
	var offset int64
	var state json.RawMessage
	for {
		b, err := p.Parse(f, offset, state)
		if err != nil {
			return nil, err
		}
		if b.Session.UID() != uid {
			return nil, nil
		}
		for _, m := range b.Messages {
			if m.Role == source.RoleTool {
				out[m.Key] = Call{Input: clean(withEdits(m))}
			}
		}
		for _, r := range b.Results {
			c := out[r.Key]
			c.Output = clean(r.Output)
			out[r.Key] = c
		}
		if b.Offset == offset || b.Offset >= f.Size {
			return out, nil
		}
		offset, state = b.Offset, b.State
	}
}

func withEdits(m source.Message) string {
	s := m.Input
	for _, e := range m.Edits {
		if e.Path == m.Input && e.Added != "" {
			s += "\n" + e.Added
		}
	}
	return s
}
