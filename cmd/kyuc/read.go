package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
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

func scopeFlags(fs *flag.FlagSet) *app.Scope {
	s := &app.Scope{}
	fs.StringVar(&s.Project, "p", "", "dự án (tên, đường dẫn, host:đường/dẫn); mặc định là thư mục hiện tại")
	fs.BoolVar(&s.All, "all", false, "mọi dự án")
	fs.StringVar(&s.Agent, "agent", "", "claude, codex hoặc agy")
	fs.StringVar(&s.From, "from", "", "từ ngày YYYY-MM-DD hoặc 30d")
	fs.StringVar(&s.To, "to", "", "đến ngày YYYY-MM-DD")
	return s
}

func searchFlags(name string, args []string) (*app.Scope, *int, *bool, string, error) {
	fs := flags(name)
	s := scopeFlags(fs)
	roles := fs.String("role", "", "user, agent, assistant, decision, tool (cách nhau dấu phẩy); mặc định trừ tool")
	fs.StringVar(&s.File, "file", "", "chỉ phiên từng sửa file này")
	fs.StringVar(&s.Session, "session", "", "chỉ trong một phiên")
	n := fs.Int("n", 10, "số kết quả")
	asJSON := fs.Bool("json", false, "in JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return nil, nil, nil, "", err
	}
	if *roles != "" {
		s.Roles = strings.Split(*roles, ",")
	}
	q, err := one(pos, "câu hỏi")
	return s, n, asJSON, q, err
}

func cmdSearch(ctx context.Context, args []string) error {
	s, n, asJSON, q, err := searchFlags("search", args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		rs, note, err := a.Search(ctx, q, *s, *n)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(rs)
		}
		fmt.Print(app.SearchText(rs, note))
		return nil
	})
}

func cmdAsk(ctx context.Context, args []string) error {
	s, _, _, q, err := searchFlags("ask", args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		out, err := a.Ask(ctx, q, *s)
		if err == nil {
			fmt.Println(out)
		}
		return err
	})
}

func cmdShow(ctx context.Context, args []string) error {
	fs := flags("show")
	span := fs.String("m", "", "khoảng tin, ví dụ 1-40")
	tools := fs.Bool("tools", false, "kèm lệnh và output tool")
	width := fs.Int("w", 0, "cắt mỗi tin ở số ký tự này")
	asJSON := fs.Bool("json", false, "in JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := one(pos, "ref hoặc phiên")
	if err != nil {
		return err
	}
	from, to := 0, 0
	if *span != "" {
		x, y, _ := strings.Cut(*span, "-")
		from, err = strconv.Atoi(x)
		if err == nil && y != "" {
			to, err = strconv.Atoi(y)
		}
		if err != nil {
			return fmt.Errorf("khoảng tin %q không hợp lệ", *span)
		}
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		v, err := a.Show(ctx, ref, from, to, *tools)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(v)
		}
		fmt.Print(app.ViewText(v, *width))
		return nil
	})
}

func cmdSessions(ctx context.Context, args []string) error {
	fs := flags("sessions")
	s := scopeFlags(fs)
	children := fs.Bool("children", false, "kèm phiên con do agent khác gọi")
	n := fs.Int("n", 30, "số phiên")
	asJSON := fs.Bool("json", false, "in JSON")
	if _, err := parse(fs, args); err != nil {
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
	fs.StringVar(&in.Choice, "choice", "", "đã chọn gì (bắt buộc)")
	fs.StringVar(&in.Why, "why", "", "lý do")
	fs.StringVar(&in.Rejected, "rejected", "", "phương án đã loại và lý do")
	fs.StringVar(&in.Replaces, "replaces", "", "id quyết định cũ bị thay")
	fs.StringVar(&in.Ref, "ref", "", "ref đoạn chat gốc; mặc định tự tìm phiên hiện tại")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if in.Title, err = one(pos, "vấn đề cần quyết"); err != nil {
		return err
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
	s := scopeFlags(fs)
	old := fs.Bool("old", false, "kèm quyết định đã bị thay")
	n := fs.Int("n", 50, "số quyết định")
	asJSON := fs.Bool("json", false, "in JSON")
	if _, err := parse(fs, args); err != nil {
		return err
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
		if *asJSON {
			return printJSON(ds)
		}
		fmt.Print(app.DecisionsText(ds))
		return nil
	})
}

func cmdBlame(ctx context.Context, args []string) error {
	fs := flags("blame")
	asJSON := fs.Bool("json", false, "in JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	target, err := one(pos, "file")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		rs, err := a.Blame(ctx, target)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(rs)
		}
		fmt.Print(app.BlameText(rs))
		return nil
	})
}

func cmdSQL(ctx context.Context, args []string) error {
	fs := flags("sql")
	asJSON := fs.Bool("json", false, "in JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	q, err := one(pos, "câu SQL")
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
