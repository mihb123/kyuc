package arch

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	module         = "github.com/mihb123/kyuc/"
	maxGoFileLines = 600
)

var allowed = map[string][]string{
	"internal/i18n":     {},
	"internal/config":   {},
	"internal/textx":    {},
	"internal/setup":    {},
	"internal/fetch":    {},
	"internal/embed":    {"internal/fetch"},
	"internal/meili":    {"internal/fetch"},
	"internal/update":   {},
	"internal/source":   {},
	"internal/redact":   {"internal/textx"},
	"internal/accent":   {"internal/textx"},
	"internal/store":    {"internal/accent", "internal/textx"},
	"internal/ingest":   {"internal/config", "internal/redact", "internal/source", "internal/store"},
	"internal/search":   {"internal/embed", "internal/meili", "internal/store", "internal/textx"},
	"internal/blame":    {"internal/store"},
	"internal/tailnet":  {},
	"internal/remote":   {"internal/tailnet"},
	"internal/transfer": {"internal/remote", "internal/store"},
	"internal/worker":   {"internal/embed"},
	"internal/daemon":   {"internal/config", "internal/embed", "internal/ingest", "internal/meili", "internal/store", "internal/worker"},
	"internal/app":      {"internal/blame", "internal/config", "internal/daemon", "internal/ingest", "internal/redact", "internal/remote", "internal/search", "internal/store", "internal/textx", "internal/transfer", "internal/worker"},
	"internal/mcpsrv":   {"internal/app"},
	"internal/web":      {"internal/app", "internal/store"},
	"internal/server":   {"internal/app", "internal/config", "internal/store", "internal/tailnet", "internal/textx", "internal/transfer", "internal/web"},
	"internal/web/gen":  {"internal/web"},
}

func eachGoFile(t *testing.T, visit func(rel string, src []byte)) {
	t.Helper()
	for _, d := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join("../..", d), func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel("../..", p)
			visit(filepath.ToSlash(rel), src)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestImportBoundaries(t *testing.T) {
	eachGoFile(t, func(rel string, src []byte) {
		from := path.Dir(rel)
		if strings.HasPrefix(from, "cmd/") {
			return
		}
		can, ok := allowed[from]
		if !ok {
			t.Errorf("%s: package mới, khai trong allowed của test này", from)
			return
		}
		f, err := parser.ParseFile(token.NewFileSet(), rel, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range f.Imports {
			p, _ := strconv.Unquote(im.Path.Value)
			to, ok := strings.CutPrefix(p, module)
			if ok && to != "internal/i18n" && !strings.Contains(" "+strings.Join(can, " ")+" ", " "+to+" ") {
				t.Errorf("%s import %s: ngoài ranh giới (chỉ được: %s)", rel, to, strings.Join(can, ", "))
			}
		}
	})
}

func TestGoFileLength(t *testing.T) {
	eachGoFile(t, func(rel string, src []byte) {
		if n := strings.Count(string(src), "\n"); n > maxGoFileLines && !strings.HasSuffix(rel, "_test.go") {
			t.Errorf("%s dài %d dòng (> %d): tách theo tính năng thành file mới trong cùng package", rel, n, maxGoFileLines)
		}
	})
}

var (
	vietnamese = regexp.MustCompile(`[ăâđêôơưĂÂĐÊÔƠƯ\x{1EA0}-\x{1EF9}àáãèéìíòóõùúýÀÁÈÉÌÍÒÓÙÚÝ]`)
	verbs      = regexp.MustCompile(`%[-+# 0-9.]*(?:\[\d+\])?[a-zA-Z]`)
	pairAt     = map[string]int{"T": 0, "Textf": 0, "Errorf": 0, "N": 1, "badUsage": 1}
	onlyVI     = []string{"cmd/kyuc/text_vi.go", "internal/app/ask.go", "internal/app/period.go", "internal/app/why.go", "internal/mcpsrv/text.go", "internal/redact/redact.go", "internal/textx/textx.go"}
)

func literal(e ast.Expr) (string, bool) {
	l, ok := e.(*ast.BasicLit)
	if !ok || l.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(l.Value)
	return s, err == nil
}

func pair(call *ast.CallExpr) []ast.Expr {
	name := ""
	switch f := call.Fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && x.Name == "i18n" {
			name = f.Sel.Name
		}
	}
	at, ok := pairAt[name]
	if !ok || len(call.Args) < at+2 {
		return nil
	}
	return call.Args[at : at+2]
}

func TestBothLanguages(t *testing.T) {
	eachGoFile(t, func(rel string, src []byte) {
		if strings.HasSuffix(rel, "_test.go") {
			return
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, rel, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		paired := map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				args := pair(n)
				if args == nil {
					break
				}
				vi, ok1 := literal(args[0])
				en, ok2 := literal(args[1])
				if !ok1 || !ok2 {
					break
				}
				paired[args[0]] = true
				a, b := verbs.FindAllString(vi, -1), verbs.FindAllString(en, -1)
				if !strings.Contains(en, "%[") && !slices.Equal(a, b) {
					t.Errorf("%s: hai thứ tiếng khác chỗ điền: %q và %q", set.Position(n.Pos()), vi, en)
				}
				if vietnamese.MatchString(en) {
					t.Errorf("%s: câu tiếng Anh còn chữ Việt: %q", set.Position(n.Pos()), en)
				}
			case *ast.BasicLit:
				if s, ok := literal(n); ok && !paired[n] && vietnamese.MatchString(s) && !slices.Contains(onlyVI, rel) {
					t.Errorf("%s: thiếu bản tiếng Anh, dùng i18n.T: %q", set.Position(n.Pos()), s)
				}
			}
			return true
		})
	})
}
