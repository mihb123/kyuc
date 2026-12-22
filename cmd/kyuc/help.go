package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

type usageError struct{ msg, tip, command string }

func (e usageError) Error() string { return e.msg }

func badUsage(command, format string, args ...any) error {
	return usageError{msg: fmt.Sprintf(format, args...), command: command}
}

type flagSet struct {
	*flag.FlagSet
	name  string
	short map[string]string
}

func (fs *flagSet) alias(short, name string) {
	f := fs.Lookup(name)
	fs.Var(f.Value, short, "")
	fs.short[name] = short
}

func flags(name string) *flagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return &flagSet{fs, name, map[string]string{}}
}

var excludes = regexp.MustCompile(`^-([a-z]+:|")`)

const escaped = "\x00"

func parse(fs *flagSet, args []string) ([]string, error) {
	rest := make([]string, len(args))
	for i, a := range args {
		if excludes.MatchString(a) {
			a = escaped + a
		}
		rest[i] = a
	}
	var pos []string
	add := func(l ...string) {
		for _, a := range l {
			pos = append(pos, strings.TrimPrefix(a, escaped))
		}
	}
	for {
		err := fs.Parse(rest)
		if errors.Is(err, flag.ErrHelp) {
			c, err := find(fs.name)
			if err != nil {
				return nil, err
			}
			commandHelp(os.Stdout, c, fs)
			return nil, flag.ErrHelp
		}
		if err != nil {
			return nil, flagError(fs, err)
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		if n := len(rest) - fs.NArg(); n > 0 && rest[n-1] == "--" {
			add(fs.Args()...)
			return pos, nil
		}
		add(fs.Arg(0))
		rest = fs.Args()[1:]
	}
}

func flagError(fs *flagSet, err error) error {
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		name = strings.TrimLeft(name, "-")
		var names []string
		fs.VisitAll(func(f *flag.Flag) { names = append(names, f.Name) })
		e := usageError{msg: "không có cờ --" + name, command: fs.name}
		if near := nearest(name, names); near != "" {
			e.tip = "cờ gần giống: " + dash(near)
		}
		return e
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return badUsage(fs.name, "cờ %s thiếu giá trị", dash(strings.TrimLeft(name, "-")))
	}
	return badUsage(fs.name, "%s", msg)
}

func dash(name string) string {
	if len(name) == 1 {
		return "-" + name
	}
	return "--" + name
}

func rootHelp(w io.Writer) {
	fmt.Fprint(w, "Lưu và tìm lại lịch sử chat, quyết định của mọi agent trên máy\n\nCách dùng: kyuc <LỆNH> [CỜ]\n")
	for _, g := range groups {
		fmt.Fprintf(w, "\n%s:\n", g)
		for _, c := range commands() {
			if c.group == g {
				fmt.Fprintf(w, "  %-11s %s\n", c.name, c.short)
			}
		}
	}
	fmt.Fprint(w, `
Cờ:
  -h, --help     In hướng dẫn; dùng được sau mọi lệnh
  -V, --version  In phiên bản

Kết quả in ra stdout, thông báo và lỗi in ra stderr.
Mã thoát: 0 thành công, 1 lỗi khi chạy, 2 gọi sai cú pháp.
`)
}

func commandHelp(w io.Writer, c command, fs *flagSet) {
	fmt.Fprintf(w, "%s\n\nCách dùng: %s\n", c.short, strings.TrimSpace("kyuc "+c.name+" [CỜ] "+c.args))
	if len(c.params) > 0 {
		fmt.Fprint(w, "\nTham số:\n")
		table(w, c.params)
	}
	var opts [][2]string
	fs.VisitAll(func(f *flag.Flag) {
		if f.Usage == "" {
			return
		}
		value, usage := flag.UnquoteUsage(f)
		name := "    " + dash(f.Name)
		if k := fs.short[f.Name]; k != "" {
			name = "-" + k + ", " + dash(f.Name)
		}
		if value != "" {
			name += " <" + strings.ToUpper(value) + ">"
		}
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
			usage += " [mặc định: " + f.DefValue + "]"
		}
		opts = append(opts, [2]string{name, usage})
	})
	opts = append(opts, [2]string{"-h, --help", "In hướng dẫn này"})
	fmt.Fprint(w, "\nCờ:\n")
	table(w, opts)
	if c.long != "" {
		fmt.Fprintf(w, "\n%s\n", strings.TrimSpace(c.long))
	}
	if len(c.examples) > 0 {
		fmt.Fprint(w, "\nVí dụ:\n")
		for _, e := range c.examples {
			fmt.Fprintf(w, "  %s\n", e)
		}
	}
}

func table(w io.Writer, rows [][2]string) {
	width := 0
	for _, r := range rows {
		width = max(width, len([]rune(r[0])))
	}
	for _, r := range rows {
		fmt.Fprintf(w, "  %s%s  %s\n", r[0], strings.Repeat(" ", width-len([]rune(r[0]))), r[1])
	}
}

func report(err error) int {
	fmt.Fprintln(os.Stderr, "lỗi:", err)
	var u usageError
	if !errors.As(err, &u) {
		return 1
	}
	if u.tip != "" {
		fmt.Fprintln(os.Stderr, "\n  gợi ý:", u.tip)
	}
	fmt.Fprintf(os.Stderr, "\nXem thêm: %s\n", strings.Join(strings.Fields("kyuc "+u.command+" --help"), " "))
	return 2
}

func nearest(s string, names []string) string {
	best, limit := "", max(2, len(s)/3)+1
	for _, n := range names {
		if d := distance(s, n); d < limit {
			best, limit = n, d
		}
	}
	return best
}

func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := prev
			if a[i-1] != b[j-1] {
				cost = min(prev, row[j], row[j-1]) + 1
			}
			prev, row[j] = row[j], cost
		}
	}
	return row[len(b)]
}
