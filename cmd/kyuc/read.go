package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/textx"
)

func withApp(ctx context.Context, fn func(*app.App) error) error {
	a, err := app.Open(ctx)
	if err != nil {
		return err
	}
	defer a.Close()
	return fn(a)
}

func printJSON(v any) error {
	e := json.NewEncoder(os.Stdout)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	return e.Encode(v)
}

func projectFlags(fs *flagSet) *app.Scope {
	s := &app.Scope{}
	fs.StringVar(&s.Project, "project", "", "Trong `dự án` này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại")
	fs.alias("p", "project")
	fs.BoolVar(&s.All, "all", false, "Ở mọi dự án")
	return s
}

func scopeFlags(fs *flagSet) *app.Scope {
	s := projectFlags(fs)
	fs.StringVar(&s.Agent, "agent", "", "Chỉ `agent` này: claude, codex hoặc agy")
	fs.StringVar(&s.From, "from", "", "Từ `lúc` này: 2026-11-01, 7d, yesterday")
	fs.StringVar(&s.To, "to", "", "Đến hết `lúc` này")
	return s
}

func limitFlag(fs *flagSet, def int, usage string) *int {
	n := fs.Int("limit", def, usage)
	fs.alias("n", "limit")
	return n
}

func jsonFlag(fs *flagSet) *bool { return fs.Bool("json", false, "In kết quả dạng JSON") }

func queryFlags(fs *flagSet) (*app.Scope, *string) {
	s := scopeFlags(fs)
	fs.StringVar(&s.File, "file", "", "Chỉ phiên từng sửa `file` này")
	fs.StringVar(&s.Session, "session", "", "Chỉ trong `phiên` này")
	return s, roleFlag(fs, ", tool; bỏ trống là mọi loại trừ tool")
}

func roleFlag(fs *flagSet, more string) *string {
	return fs.String("role", "", "Chỉ lời của `ai`, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision"+more)
}

func splitRoles(fs *flagSet, role string, can []string) ([]string, error) {
	if role == "" {
		return nil, nil
	}
	out, err := app.ExpandRoles(strings.Split(role, ","), can)
	if err != nil {
		return nil, badUsage(fs.name, "%s", err)
	}
	return out, nil
}

func withRoles(s *app.Scope, roles string) app.Scope {
	if roles != "" {
		s.Roles = strings.Split(roles, ",")
	}
	return *s
}

func cmdSearch(ctx context.Context, args []string) error {
	fs := flags("search")
	s, roles := queryFlags(fs)
	n := limitFlag(fs, 10, "Tối đa `n` kết quả, nhiều nhất 100")
	central := centralFlag(fs, "; tìm ở mọi dự án nếu không có --project")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(fs, pos, "câu hỏi")
	if err != nil {
		return err
	}
	if *central {
		return onCentral(ctx, fs, []string{q}, "--all")
	}
	return withApp(ctx, func(a *app.App) error {
		rs, note, err := a.Search(ctx, q, withRoles(s, *roles), *n)
		if err != nil {
			return err
		}
		if note != "" {
			fmt.Fprintln(os.Stderr, note)
		}
		if *asJSON {
			return printJSON(rs)
		}
		fmt.Print(app.SearchText(rs, ""))
		return nil
	})
}

func cmdAsk(ctx context.Context, args []string) error {
	fs := flags("ask")
	s, roles := queryFlags(fs)
	n := limitFlag(fs, 12, "Trả lời từ tối đa `n` đoạn chat")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(fs, pos, "câu hỏi")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		out, err := a.Ask(ctx, q, withRoles(s, *roles), *n)
		if err == nil {
			fmt.Println(out)
		}
		return err
	})
}

func refOrCurrent(fs *flagSet, pos []string, current bool) (string, error) {
	if current && len(pos) > 0 {
		return "", badUsage(fs.name, "chỉ dùng một trong hai: ref hoặc --current")
	}
	if current {
		return app.CurrentSession()
	}
	return one(fs, pos, "ref, ví dụ claude:75ad04d0#112")
}

func cmdShow(ctx context.Context, args []string) error {
	fs := flags("show")
	format := fs.String("format", "prose", "`Kiểu` xem: prose, steps, full, raw hoặc outline")
	span := fs.String("messages", "", "`Khoảng` tin, ví dụ 1-40")
	fs.alias("m", "messages")
	current := fs.Bool("current", false, "Phiên Claude Code đang chạy lệnh này")
	role := roleFlag(fs, ", tool")
	width := fs.Int("width", 0, "Cắt mỗi tin ở số `ký tự` này")
	fs.alias("w", "width")
	limit := fs.Int("max", 0, "Dừng trước khi vượt số `ký tự` này và in lệnh xem trang tiếp theo")
	central := centralFlag(fs, "")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := refOrCurrent(fs, pos, *current)
	if err != nil {
		return err
	}
	if !slices.Contains(app.ShowFormats, *format) && *format != "outline" {
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có %s, outline", *format, strings.Join(app.ShowFormats, ", "))
	}
	if *limit > 0 && (*asJSON || *format == "outline") {
		return badUsage(fs.name, "--max không dùng được với --json hoặc --format outline")
	}
	roles, err := splitRoles(fs, *role, app.AllRoles)
	if err != nil {
		return err
	}
	from, to := 0, 0
	if *span != "" {
		if from, to, err = pair(*span, "-"); err != nil {
			return badUsage(fs.name, "khoảng tin %q phải có dạng 1-40", *span)
		}
	}
	if *central {
		return onCentral(ctx, fs, []string{ref})
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		var v app.View
		if *format == "outline" {
			v, err = a.Outline(ctx, ref, roles)
		} else {
			v, err = a.ShowAs(ctx, ref, from, to, *format, roles)
		}
		if err != nil {
			return err
		}
		switch {
		case *asJSON:
			return printJSON(v)
		case *format == "outline":
			fmt.Print(app.OutlineText(v))
		default:
			s, next := app.PageText(v, app.Page{Steps: *format == "steps", Width: *width, Max: *limit})
			fmt.Print(s)
			if next > 0 {
				more := fmt.Sprintf("kyuc show %s -m %d-%d --format %s --max %d", v.Session.UID, next, v.Messages[len(v.Messages)-1].N, *format, *limit)
				if *role != "" {
					more += " --role " + *role
				}
				if *width > 0 {
					more += fmt.Sprintf(" -w %d", *width)
				}
				fmt.Fprintf(os.Stderr, "\nCòn tiếp, chạy: %s\n", more)
			}
		}
		return nil
	})
}

func pair(s, sep string) (int, int, error) {
	x, y, two := strings.Cut(s, sep)
	from, err := strconv.Atoi(x)
	if err != nil || !two || y == "" {
		return from, from, err
	}
	n, err := strconv.Atoi(strings.TrimPrefix(y, "+"))
	if strings.HasPrefix(y, "+") {
		n += from - 1
	}
	return from, n, err
}

func cmdTree(ctx context.Context, args []string) error {
	fs := flags("tree")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := refOrCurrent(fs, pos, len(pos) == 0)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		n, err := a.Tree(ctx, ref)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(n)
		}
		fmt.Print(app.TreeText(n))
		return nil
	})
}

func cmdSessions(ctx context.Context, args []string) error {
	fs := flags("sessions")
	s := scopeFlags(fs)
	children := fs.Bool("children", false, "Kèm phiên con do agent khác gọi")
	fs.BoolVar(&s.Archived, "archived", false, "Chỉ phiên đã lưu trữ")
	n := limitFlag(fs, 30, "Tối đa `n` phiên")
	asJSON := jsonFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		f, err := a.Filter(ctx, *s)
		if err != nil {
			return err
		}
		l, err := a.Store.Sessions(ctx, f, *children, *n)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(l)
		}
		if len(l) == 0 {
			fmt.Fprintln(os.Stderr, "không có phiên nào; --all để xem mọi dự án")
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for _, v := range l {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d tin\t%s\n", app.Time(v.UpdatedAt), v.Project, v.UID, v.Messages, textx.Short(v.Title, 60))
		}
		return w.Flush()
	})
}

func cmdDecide(ctx context.Context, args []string) error {
	fs := flags("decide")
	var in app.DecisionInput
	fs.StringVar(&in.Choice, "choice", "", "Đã `chọn` gì (bắt buộc)")
	fs.StringVar(&in.Why, "why", "", "`Lý do` chính")
	fs.StringVar(&in.Rejected, "rejected", "", "Phương án đã `loại` và lý do loại")
	fs.StringVar(&in.Replaces, "replaces", "", "`ID` quyết định cũ bị thay")
	fs.StringVar(&in.Ref, "ref", "", "`Ref` đoạn chat gốc; bỏ trống thì tự tìm phiên hiện tại")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if in.Title, err = one(fs, pos, "vấn đề cần quyết"); err != nil {
		return err
	}
	if in.Choice == "" {
		return badUsage(fs.name, "thiếu --choice")
	}
	return withApp(ctx, func(a *app.App) error {
		d, err := a.Decide(ctx, in)
		if err == nil {
			fmt.Println("đã ghi", d.UID)
		}
		return err
	})
}

func cmdDecisions(ctx context.Context, args []string) error {
	fs := flags("decisions")
	s := projectFlags(fs)
	old := fs.Bool("old", false, "Kèm quyết định đã bị thay")
	n := limitFlag(fs, 50, "Tối đa `n` quyết định")
	central := centralFlag(fs, "; ở mọi dự án nếu không có --project")
	role := fs.String("role", "", "Kèm lời của `ai` đã dẫn tới quyết định, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời)")
	asJSON := jsonFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	roles, err := splitRoles(fs, *role, app.SaidRoles[:3])
	if err != nil {
		return err
	}
	if *central {
		return onCentral(ctx, fs, nil, "--all")
	}
	return withApp(ctx, func(a *app.App) error {
		f, err := a.Filter(ctx, *s)
		if err != nil {
			return err
		}
		ds, err := a.Store.Decisions(ctx, f.ProjectUID, *old, *n)
		if err != nil {
			return err
		}
		if roles != nil {
			out, err := a.DecisionSources(ctx, ds, roles)
			if err != nil {
				return err
			}
			if *asJSON {
				return printJSON(out)
			}
			fmt.Print(app.DecisionSourcesText(out, app.WhyWidth))
			return nil
		}
		if *asJSON {
			return printJSON(ds)
		}
		fmt.Print(app.DecisionsText(ds))
		return nil
	})
}

func cmdBlame(ctx context.Context, args []string) error {
	fs := flags("blame")
	lines := fs.String("lines", "", "Các `dòng` cần xem như git blame -L: 40,60 hoặc 40,+20")
	fs.alias("L", "lines")
	format := fs.String("format", "", "`Kiểu` xem: outline, prose hoặc full; bỏ trống thì chỉ rõ dòng là prose, cả file là outline")
	role := roleFlag(fs, "; có cờ này thì kiểu xem là prose")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	target, err := one(fs, pos, "file")
	if err != nil {
		return err
	}
	if *lines != "" {
		from, to, err := pair(*lines, ",")
		if err != nil {
			return badUsage(fs.name, "khoảng dòng %q phải có dạng 40,60 hoặc 40,+20", *lines)
		}
		target = fmt.Sprintf("%s:%d-%d", target, from, to)
	}
	roles, err := splitRoles(fs, *role, app.SaidRoles)
	if err != nil {
		return err
	}
	switch *format {
	case "prose", "full", "outline":
	case "":
		*format = "outline"
		if roles != nil || app.HasLines(target) {
			*format = "prose"
		}
	default:
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có outline, prose, full", *format)
	}
	return withApp(ctx, func(a *app.App) error {
		os, err := a.Why(ctx, target, roles)
		if err != nil {
			return err
		}
		width := 0
		if *format == "prose" {
			width = app.WhyWidth
		}
		switch {
		case *asJSON && *format == "outline":
			return printJSON(app.Ranges(os))
		case *asJSON:
			return printJSON(os)
		case *format == "outline":
			fmt.Print(app.BlameText(app.Ranges(os)))
		default:
			fmt.Print(app.WhyText(os, width))
		}
		return nil
	})
}

func cmdRange(ctx context.Context, args []string) error {
	fs := flags("range")
	repo := fs.String("repo", ".", "`Thư mục` của repo git")
	fs.alias("C", "repo")
	format := fs.String("format", "", "`Kiểu` xem: outline, prose hoặc full; bỏ trống là outline, có --role thì là prose")
	role := roleFlag(fs, ", tool")
	width := fs.Int("width", 0, "Cắt mỗi tin ở số `ký tự` này, với prose và full")
	fs.alias("w", "width")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 || len(pos) > 2 {
		return badUsage(fs.name, "cần 2 commit, ví dụ v0.1.0..v0.2.0")
	}
	roles, err := splitRoles(fs, *role, app.AllRoles)
	if err != nil {
		return err
	}
	switch *format {
	case "prose", "full", "outline":
	case "":
		*format = "outline"
		if roles != nil {
			*format = "prose"
		}
	default:
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có outline, prose, full", *format)
	}
	return withApp(ctx, func(a *app.App) error {
		v, err := a.Range(ctx, *repo, strings.Join(pos, ".."), *format, roles)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(v)
		}
		fmt.Print(app.RangeText(v, *format, *width, roles))
		return nil
	})
}

func cmdSQL(ctx context.Context, args []string) error {
	fs := flags("sql")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(fs, pos, "câu SQL")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		cols, rows, err := a.Store.Query(ctx, q)
		if err != nil {
			return err
		}
		if *asJSON {
			out := make([]map[string]any, 0, len(rows))
			for _, r := range rows {
				m := map[string]any{}
				for i, c := range cols {
					m[c] = r[i]
				}
				out = append(out, m)
			}
			return printJSON(out)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, strings.Join(cols, "\t"))
		for _, r := range rows {
			cells := make([]string, len(r))
			for i, v := range r {
				if b, ok := v.([]byte); ok {
					v = fmt.Sprintf("<%d byte>", len(b))
				}
				cells[i] = textx.Short(fmt.Sprint(v), 120)
			}
			fmt.Fprintln(w, strings.Join(cells, "\t"))
		}
		return w.Flush()
	})
}
