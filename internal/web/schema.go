package web

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/store"
)

func TypeScript() (string, error) {
	g := generator{seen: map[string]reflect.Type{}, body: map[string]string{}}
	all := routes(nil)
	var api strings.Builder
	for _, path := range slices.Sorted(maps.Keys(all)) {
		fmt.Fprintf(&api, "  %s: %s\n", path, g.name(all[path].out))
	}
	g.name(reflect.TypeFor[Me]())
	g.name(reflect.TypeFor[store.Token]())
	if g.err != nil {
		return "", g.err
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(g.body)) {
		fmt.Fprintf(&b, "export interface %s {\n%s}\n\n", name, g.body[name])
	}
	fmt.Fprintf(&b, "export interface Api {\n%s}\n", api.String())
	return b.String(), nil
}

type generator struct {
	seen map[string]reflect.Type
	body map[string]string
	err  error
}

func (g *generator) name(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int64, reflect.Float64:
		return "number"
	case reflect.Slice:
		return g.name(t.Elem()) + "[]"
	case reflect.Struct:
		return g.object(t)
	}
	g.err = i18n.Errorf("chưa hỗ trợ kiểu %s trong API web", "type %s is not supported in the web API", t)
	return "never"
}

func (g *generator) object(t reflect.Type) string {
	name := strings.ToUpper(t.Name()[:1]) + t.Name()[1:]
	if old, ok := g.seen[name]; ok {
		if old != t {
			g.err = i18n.Errorf("hai kiểu cùng tên %s: %s và %s", "two types share the name %s: %s and %s", name, old, t)
		}
		return name
	}
	g.seen[name] = t
	var b strings.Builder
	for f := range t.Fields() {
		key, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if key == "-" || !f.IsExported() {
			continue
		}
		if key == "" {
			key = f.Name
		}
		if strings.Contains(opts, "omitempty") {
			key += "?"
		}
		fmt.Fprintf(&b, "  %s: %s\n", key, g.name(f.Type))
	}
	g.body[name] = b.String()
	return name
}

func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.Struct:
		for _, f := range v.Fields() {
			if f.CanSet() {
				fill(f)
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
		if k := v.Type().Elem().Kind(); k == reflect.Struct || k == reflect.Slice {
			for i := range v.Len() {
				fill(v.Index(i))
			}
		}
	}
}
