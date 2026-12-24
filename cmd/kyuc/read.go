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
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/textx"
)

func withApp(ctx context.Context, fn func(*app.App) error) error {
	a, err := app.Open(ctx)
	if err != nil {
		return err
	}
	defer a.Close()
	err = fn(a)
	if note := a.TakeNote(); note != "" {
		fmt.Fprintln(os.Stderr, i18n.T("lưu ý:", "note:"), note)
	}
	return err
}

func printJSON(v any) error {
	e := json.NewEncoder(os.Stdout)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	return e.Encode(v)
}

func projectFlags(fs *flagSet) *app.Scope {
	s := &app.Scope{}
	fs.StringVar(&s.Project, "project", "", i18n.T("Trong `dự án` này (tên hoặc đường dẫn); bỏ trống là dự án của thư mục hiện tại", "In this `project` (name or path); defaults to the project of the current folder"))
	fs.alias("p", "project")
	fs.BoolVar(&s.All, "all", false, i18n.T("Ở mọi dự án", "In every project"))
	return s
}

func scopeFlags(fs *flagSet) *app.Scope {
	s := projectFlags(fs)
	fs.StringVar(&s.Agent, "agent", "", i18n.T("Chỉ `agent` này: claude, codex hoặc agy", "Only this `agent`: claude, codex or agy"))
	fs.StringVar(&s.From, "from", "", i18n.T("Từ `lúc` này: 2026-11-01, 7d, yesterday", "From this `time`: 2026-11-01, 7d, yesterday"))
	fs.StringVar(&s.To, "to", "", i18n.T("Đến hết `lúc` này", "Up to the end of this `time`"))
	return s
}

func limitFlag(fs *flagSet, def int, usage string) *int {
	n := fs.Int("limit", def, usage)
	fs.alias("n", "limit")
	return n
}

func jsonFlag(fs *flagSet) *bool {
	return fs.Bool("json", false, i18n.T("In kết quả dạng JSON", "Print the result as JSON"))
}

func queryFlags(fs *flagSet) (*app.Scope, *string) {
	s := scopeFlags(fs)
	fs.StringVar(&s.File, "file", "", i18n.T("Chỉ phiên từng sửa `file` này", "Only sessions that edited this `file`"))
	fs.StringVar(&s.Session, "session", "", i18n.T("Chỉ trong `phiên` này", "Only in this `session`"))
	return s, roleFlag(fs, i18n.T(", commit, tool; bỏ trống là mọi loại trừ tool", ", commit, tool; defaults to everything except tool"))
}

func roleFlag(fs *flagSet, more string) *string {
	return fs.String("role", "", i18n.T("Chỉ lời của `ai`, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời), decision", "Only what `who` said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision")+more)
}

func splitRoles(fs *flagSet, role string, can []string) ([]string, error) {
	if role == "" {
		return nil, nil
	}
	out, err := app.ExpandRoles(strings.Split(role, ","), can)
	if err != nil {
		return nil, usageError{msg: err.Error(), command: fs.name}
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
	return lookup(ctx, "search", args, (*app.App).Search)
}

func cmdFind(ctx context.Context, args []string) error {
	return lookup(ctx, "find", args, (*app.App).Find)
}

type searcher func(a *app.App, ctx context.Context, q string, s app.Scope, limit int) ([]app.SearchResult, i18n.Text, error)

func lookup(ctx context.Context, name string, args []string, run searcher) error {
	fs := flags(name)
	s, roles := queryFlags(fs)
	n := limitFlag(fs, 10, i18n.T("Tối đa `n` kết quả, nhiều nhất 100", "At most `n` results, up to 100"))
	local := localFlag(fs)
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(fs, pos, i18n.T("câu hỏi", "question"))
	if err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
		rs, note, err := run(a, ctx, q, withRoles(s, *roles), *n)
		if err != nil {
			return err
		}
		if s := note.String(); s != "" {
			fmt.Fprintln(os.Stderr, s)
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
	n := limitFlag(fs, 12, i18n.T("Trả lời từ tối đa `n` đoạn chat", "Answer from at most `n` chat excerpts"))
	local := localFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(fs, pos, i18n.T("câu hỏi", "question"))
	if err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
		out, err := a.Ask(ctx, q, withRoles(s, *roles), *n)
		if err == nil {
			fmt.Println(out)
		}
		return err
	})
}

func refOrCurrent(fs *flagSet, pos []string, current bool) (string, error) {
	if current && len(pos) > 0 {
		return "", badUsage(fs.name, "chỉ dùng một trong hai: ref hoặc --current", "use either a ref or --current, not both")
	}
	if current {
		return app.CurrentSession()
	}
	return one(fs, pos, i18n.T("ref, ví dụ claude:75ad04d0#112", "ref, for example claude:75ad04d0#112"))
}

func cmdShow(ctx context.Context, args []string) error {
	fs := flags("show")
	format := fs.String("format", "prose", i18n.T("`Kiểu` xem: prose, steps, full, raw hoặc outline", "View `format`: prose, steps, full, raw or outline"))
	span := fs.String("messages", "", i18n.T("`Khoảng` tin, ví dụ 1-40", "Message `range`, for example 1-40"))
	fs.alias("m", "messages")
	current := fs.Bool("current", false, i18n.T("Phiên Claude Code đang chạy lệnh này", "The Claude Code session running this command"))
	role := roleFlag(fs, ", tool")
	width := fs.Int("width", 0, i18n.T("Cắt mỗi tin ở số `ký tự` này", "Cut each message at this many `characters`"))
	fs.alias("w", "width")
	limit := fs.Int("max", 0, i18n.T("Dừng trước khi vượt số `ký tự` này và in lệnh xem trang tiếp theo", "Stop before this many `characters` and print the command for the next page"))
	local := localFlag(fs)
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
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có %s, outline", "no format %q, use one of: %s, outline", *format, strings.Join(app.ShowFormats, ", "))
	}
	if *limit > 0 && (*asJSON || *format == "outline") {
		return badUsage(fs.name, "--max không dùng được với --json hoặc --format outline", "--max does not work with --json or --format outline")
	}
	roles, err := splitRoles(fs, *role, app.AllRoles)
	if err != nil {
		return err
	}
	from, to := 0, 0
	if *span != "" {
		if from, to, err = pair(*span, "-"); err != nil {
			return badUsage(fs.name, "khoảng tin %q phải có dạng 1-40", "message range %q must look like 1-40", *span)
		}
	}
	return withData(ctx, *local, func(a *app.App) error {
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
				if *local {
					more += " --local"
				}
				if *width > 0 {
					more += fmt.Sprintf(" -w %d", *width)
				}
				fmt.Fprintf(os.Stderr, i18n.T("\nCòn tiếp, chạy: %s\n", "\nMore to read, run: %s\n"), more)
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
	local := localFlag(fs)
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := refOrCurrent(fs, pos, len(pos) == 0)
	if err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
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
	children := fs.Bool("children", false, i18n.T("Kèm phiên con do agent khác gọi", "Include child sessions started by other agents"))
	fs.BoolVar(&s.Archived, "archived", false, i18n.T("Chỉ phiên đã lưu trữ", "Only archived sessions"))
	n := limitFlag(fs, 30, i18n.T("Tối đa `n` phiên", "At most `n` sessions"))
	local := localFlag(fs)
	asJSON := jsonFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
		l, err := a.Sessions(ctx, *s, *children, *n)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(l)
		}
		if len(l) == 0 {
			fmt.Fprintln(os.Stderr, i18n.T("không có phiên nào; --all để xem mọi dự án", "no sessions; use --all to see every project"))
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for _, v := range l {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", app.Time(v.UpdatedAt), v.Project, v.UID, app.MessageCount(v.Messages), textx.Short(v.Title, 60))
		}
		return w.Flush()
	})
}

func cmdDecide(ctx context.Context, args []string) error {
	fs := flags("decide")
	var in app.DecisionInput
	fs.StringVar(&in.Choice, "choice", "", i18n.T("Đã `chọn` gì (bắt buộc)", "The `choice` made (required)"))
	fs.StringVar(&in.Why, "why", "", i18n.T("`Lý do` chính", "The main `reason`"))
	fs.StringVar(&in.Rejected, "rejected", "", i18n.T("Phương án đã `loại` và lý do loại", "`Options` rejected and why"))
	fs.StringVar(&in.Replaces, "replaces", "", i18n.T("`ID` quyết định cũ bị thay", "`ID` of the old decision this replaces"))
	fs.StringVar(&in.Ref, "ref", "", i18n.T("`Ref` đoạn chat gốc; bỏ trống thì tự tìm phiên hiện tại", "`Ref` of the source chat; defaults to the current session"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if in.Title, err = one(fs, pos, i18n.T("vấn đề cần quyết", "the question being decided")); err != nil {
		return err
	}
	if in.Choice == "" {
		return badUsage(fs.name, "thiếu --choice", "missing --choice")
	}
	return withApp(ctx, func(a *app.App) error {
		d, err := a.Decide(ctx, in)
		if err == nil {
			fmt.Println(i18n.T("đã ghi", "recorded"), d.UID)
		}
		return err
	})
}

func cmdDecisions(ctx context.Context, args []string) error {
	fs := flags("decisions")
	s := projectFlags(fs)
	old := fs.Bool("old", false, i18n.T("Kèm quyết định đã bị thay", "Include replaced decisions"))
	n := limitFlag(fs, 50, i18n.T("Tối đa `n` quyết định", "At most `n` decisions"))
	local := localFlag(fs)
	role := fs.String("role", "", i18n.T("Kèm lời của `ai` đã dẫn tới quyết định, cách nhau dấu phẩy: user (bạn), agent (mọi lời agent), assistant (chỉ lời agent trả lời)", "Include what `who` said that led to the decision, comma separated: user (you), agent (everything agents said), assistant (only agent replies)"))
	asJSON := jsonFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	roles, err := splitRoles(fs, *role, app.SaidRoles[:3])
	if err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
		ds, err := a.Decisions(ctx, *s, *old, *n)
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
	lines := fs.String("lines", "", i18n.T("Các `dòng` cần xem như git blame -L: 40,60 hoặc 40,+20", "The `lines` to look at, as in git blame -L: 40,60 or 40,+20"))
	fs.alias("L", "lines")
	format := fs.String("format", "", i18n.T("`Kiểu` xem: outline, prose hoặc full; bỏ trống thì chỉ rõ dòng là prose, cả file là outline", "View `format`: outline, prose or full; defaults to prose when lines are given, outline for a whole file"))
	role := roleFlag(fs, i18n.T("; có cờ này thì kiểu xem là prose", "; with this flag the format is prose"))
	local := localFlag(fs)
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
			return badUsage(fs.name, "khoảng dòng %q phải có dạng 40,60 hoặc 40,+20", "line range %q must look like 40,60 or 40,+20", *lines)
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
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có outline, prose, full", "no format %q, use one of: outline, prose, full", *format)
	}
	return withData(ctx, *local, func(a *app.App) error {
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
	repo := fs.String("repo", ".", i18n.T("`Thư mục` của repo git", "The git repo `folder`"))
	local := localFlag(fs)
	fs.alias("C", "repo")
	format := fs.String("format", "", i18n.T("`Kiểu` xem: outline, prose hoặc full; bỏ trống là outline, có --role thì là prose", "View `format`: outline, prose or full; defaults to outline, or prose with --role"))
	role := roleFlag(fs, ", tool")
	width := fs.Int("width", 0, i18n.T("Cắt mỗi tin ở số `ký tự` này, với prose và full", "Cut each message at this many `characters`, with prose and full"))
	fs.alias("w", "width")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 || len(pos) > 2 {
		return badUsage(fs.name, "cần 2 commit, ví dụ v0.1.0..v0.2.0", "two commits are needed, for example v0.1.0..v0.2.0")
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
		return badUsage(fs.name, "không có kiểu xem %q, chỉ có outline, prose, full", "no format %q, use one of: outline, prose, full", *format)
	}
	return withData(ctx, *local, func(a *app.App) error {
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
	q, err := one(fs, pos, i18n.T("câu SQL", "SQL query"))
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
					v = fmt.Sprintf(i18n.T("<%d byte>", "<%d bytes>"), len(b))
				}
				cells[i] = textx.Short(fmt.Sprint(v), 120)
			}
			fmt.Fprintln(w, strings.Join(cells, "\t"))
		}
		return w.Flush()
	})
}
