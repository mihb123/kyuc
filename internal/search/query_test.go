package search

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	q, terms := Parse(`vì sao "bỏ squash" -"nháp" agent:claude -role:tool title:"hoá đơn" http://x feat: đổi`)
	if q.Text != `vì sao "bỏ squash" http://x feat: đổi` || !slices.Equal(q.Exclude, []string{"nháp"}) {
		t.Errorf("%+v", q)
	}
	want := []Term{{"agent", "claude", false}, {"role", "tool", true}, {"title", "hoá đơn", false}}
	if !slices.Equal(terms, want) {
		t.Errorf("%+v", terms)
	}
}
