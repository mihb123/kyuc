package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mihb123/kyuc/internal/i18n"
)

func TestParse(t *testing.T) {
	fs := flags("search")
	n := limitFlag(fs, 10, "")
	all := fs.Bool("all", false, "")
	pos, err := parse(fs, []string{"-n", "3", "tìm", "--all", "-agent:codex", `-"cụm này"`, "--", "--x"})
	if err != nil || *n != 3 || !*all || !slices.Equal(pos, []string{"tìm", "-agent:codex", `-"cụm này"`, "--x"}) {
		t.Fatal(*n, *all, pos, err)
	}
	var u usageError
	if _, err := parse(flagsWithAll(), []string{"--al"}); !errors.As(err, &u) || !strings.Contains(u.tip, "--all") {
		t.Error("thiếu gợi ý cờ gần giống", err)
	}
	if _, err := find("serch"); !errors.As(err, &u) || !strings.Contains(u.tip, "search") {
		t.Error("thiếu gợi ý lệnh gần giống", err)
	}
}

func flagsWithAll() *flagSet {
	fs := flags("search")
	fs.Bool("all", false, "Ở mọi dự án")
	return fs
}

func TestEveryCommandHasHelp(t *testing.T) {
	defer i18n.Set(i18n.Current())
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	stdout := os.Stdout
	os.Stdout = null
	defer func() { os.Stdout = stdout }()
	for _, l := range []i18n.Lang{i18n.VI, i18n.EN} {
		i18n.Set(l)
		var root bytes.Buffer
		rootHelp(&root)
		for _, c := range commands() {
			if c.short == "" {
				t.Errorf("%s thiếu hướng dẫn tiếng %s", c.name, l)
			}
			if c.group != "" && !strings.Contains(root.String(), "  "+c.name+" ") {
				t.Errorf("%s không có trong kyuc --help", c.name)
			}
			if err := c.run(context.Background(), []string{"--help"}); !errors.Is(err, flag.ErrHelp) {
				t.Errorf("kyuc %s --help: %v", c.name, err)
			}
		}
	}
}

var writeDoc = flag.Bool("update", false, "ghi lại docs/cli.md")

func TestCLIDoc(t *testing.T) {
	defer i18n.Set(i18n.Current())
	for path, l := range map[string]i18n.Lang{"../../docs/cli.md": i18n.VI, "../../docs/en/cli.md": i18n.EN} {
		i18n.Set(l)
		got := cliDoc(t)
		if *writeDoc {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s lệch với --help, chạy: make docs-cli (%v)", path, err)
		}
	}
}

func cliDoc(t *testing.T) []byte {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()
	done := make(chan []byte)
	go func() {
		b, _ := io.ReadAll(r)
		done <- b
	}()
	fmt.Print(i18n.T("# Lệnh kyuc\n\nFile này sinh từ `kyuc <lệnh> --help` bằng `make docs-cli`, không sửa tay.\n\n```text\n",
		"# kyuc commands\n\nGenerated from `kyuc <command> --help` by `make docs-cli`, do not edit by hand.\n\n```text\n"))
	rootHelp(os.Stdout)
	fmt.Print("```\n")
	for _, g := range groups {
		fmt.Printf("\n## %s\n", g.title())
		for _, c := range commands() {
			if c.group == g {
				fmt.Printf("\n### kyuc %s\n\n```text\n", c.name)
				_ = c.run(context.Background(), []string{"--help"})
				fmt.Print("```\n")
			}
		}
	}
	_ = w.Close()
	return <-done
}
