package search

import (
	"regexp"
	"strings"
)

type Query struct {
	Text    string
	Exclude []string
}

type Term struct {
	Key, Value string
	Not        bool
}

var (
	token     = regexp.MustCompile(`-?(?:[a-z]+:)?"[^"]*"|\S+`)
	qualifier = regexp.MustCompile(`^(-?)(project|agent|role|session|title|file|wrote|after|before|during|is):(.+)$`)
)

func Parse(q string) (Query, []Term) {
	var out Query
	var terms []Term
	var text []string
	for _, t := range token.FindAllString(q, -1) {
		if m := qualifier.FindStringSubmatch(t); m != nil {
			if v := strings.Trim(m[3], `"`); v != "" {
				terms = append(terms, Term{Key: m[2], Value: v, Not: m[1] == "-"})
				continue
			}
		}
		if strings.HasPrefix(t, `-"`) {
			if v := strings.Trim(t[1:], `"`); v != "" {
				out.Exclude = append(out.Exclude, v)
			}
			continue
		}
		text = append(text, t)
	}
	out.Text = strings.Join(text, " ")
	return out, terms
}
