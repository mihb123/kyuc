package i18n

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Lang string

const (
	VI Lang = "vi"
	EN Lang = "en"
)

var current = VI

func Set(l Lang) { current = l }

func Current() Lang { return current }

func Parse(s string) (Lang, bool) {
	l := Lang(strings.ToLower(s))
	return l, l == VI || l == EN
}

func FromLocale(locale string) Lang {
	if strings.HasPrefix(strings.ToLower(locale), "vi") {
		return VI
	}
	return EN
}

func T(vi, en string) string { return pick(current, vi, en) }

func N(n int, vi, one, many string) string {
	if n == 1 {
		many = one
	}
	return fmt.Sprintf(T(vi, many), n)
}

func pick(l Lang, vi, en string) string {
	if l == EN {
		return en
	}
	return vi
}

type translated interface{ In(l Lang) string }

type Text struct {
	vi, en string
	args   []any
}

func Textf(vi, en string, args ...any) Text { return Text{vi, en, args} }

func (t Text) In(l Lang) string {
	args := make([]any, len(t.args))
	for i, a := range t.args {
		if err, ok := a.(error); ok {
			a = ErrorIn(err, l)
		}
		args[i] = a
	}
	return fmt.Sprintf(strings.ReplaceAll(pick(l, t.vi, t.en), "%w", "%v"), args...)
}

func (t Text) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]string{t.In(VI), t.In(EN)})
}

func (t *Text) UnmarshalJSON(b []byte) error {
	var v [2]string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*t = Text{vi: strings.ReplaceAll(v[0], "%", "%%"), en: strings.ReplaceAll(v[1], "%", "%%")}
	return nil
}

func (t Text) And(more Text) Text {
	if t.vi == "" {
		return more
	}
	return Text{t.vi + "; " + more.vi, t.en + "; " + more.en, slices.Concat(t.args, more.args)}
}

func (t Text) String() string { return t.In(current) }

type failure struct {
	Text
	cause error
}

func Errorf(vi, en string, args ...any) error {
	return &failure{Text{vi, en, args}, errors.Unwrap(fmt.Errorf(en, args...))}
}

func (f *failure) Error() string { return f.String() }
func (f *failure) Unwrap() error { return f.cause }

func ErrorIn(err error, l Lang) string {
	switch e := any(err).(type) {
	case translated:
		return e.In(l)
	case interface{ Unwrap() []error }:
		var lines []string
		for _, one := range e.Unwrap() {
			lines = append(lines, ErrorIn(one, l))
		}
		return strings.Join(lines, "\n")
	}
	return err.Error()
}
