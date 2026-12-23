package arch

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	module         = "github.com/mihb123/kyuc/"
	maxGoFileLines = 600
)

var allowed = map[string][]string{
	"internal/config":   {},
	"internal/textx":    {},
	"internal/setup":    {},
	"internal/embed":    {},
	"internal/update":   {},
	"internal/source":   {},
	"internal/redact":   {"internal/textx"},
	"internal/accent":   {"internal/textx"},
	"internal/store":    {"internal/accent", "internal/textx"},
	"internal/ingest":   {"internal/config", "internal/redact", "internal/source", "internal/store"},
	"internal/search":   {"internal/embed", "internal/store", "internal/textx"},
	"internal/blame":    {"internal/store"},
	"internal/transfer": {"internal/store"},
	"internal/daemon":   {"internal/config", "internal/embed", "internal/ingest", "internal/store"},
	"internal/app":      {"internal/blame", "internal/config", "internal/daemon", "internal/ingest", "internal/redact", "internal/search", "internal/store", "internal/textx"},
	"internal/mcpsrv":   {"internal/app"},
	"internal/web":      {"internal/app", "internal/store"},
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
			if ok && !strings.Contains(" "+strings.Join(can, " ")+" ", " "+to+" ") {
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
