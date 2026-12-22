package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"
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
	var root bytes.Buffer
	rootHelp(&root)
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	stdout := os.Stdout
	os.Stdout = null
	defer func() { os.Stdout = stdout }()
	for _, c := range commands() {
		if c.group != "" && !strings.Contains(root.String(), "  "+c.name+" ") {
			t.Errorf("%s không có trong kyuc --help", c.name)
		}
		if err := c.run(context.Background(), []string{"--help"}); !errors.Is(err, flag.ErrHelp) {
			t.Errorf("kyuc %s --help: %v", c.name, err)
		}
	}
}
