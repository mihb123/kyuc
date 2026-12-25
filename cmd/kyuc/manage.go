package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/textx"
	"github.com/mihb123/kyuc/internal/transfer"
)

func cmdProject(ctx context.Context, args []string) error {
	fs := flags("project")
	asJSON := jsonFlag(fs)
	sameName := fs.Bool("same-name", false, i18n.T("Dùng với merge: gộp mọi dự án trùng tên, trừ khi khác git remote", "With merge: merge every project that shares a name, unless the git remotes differ"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if *sameName {
			if len(pos) != 1 || pos[0] != "merge" {
				return badUsage(fs.name, "--same-name chỉ dùng với: kyuc project merge --same-name", "--same-name only works as: kyuc project merge --same-name")
			}
			gs, err := a.MergeSameName(ctx)
			fmt.Print(app.SameNameText(gs))
			return err
		}
		if len(pos) == 0 {
			ps, err := a.Projects(ctx)
			if err != nil {
				return err
			}
			if *asJSON {
				return printJSON(ps)
			}
			printProjects(ps)
			return nil
		}
		switch {
		case pos[0] == "merge" && len(pos) >= 3:
			p, err := a.MergeProjects(ctx, pos[1], pos[2:])
			if err == nil {
				printProjects([]store.Project{p})
			}
			return err
		case pos[0] == "split" && len(pos) == 2:
			return a.SplitPath(ctx, pos[1])
		case pos[0] == "rename" && len(pos) == 3:
			return a.RenameProject(ctx, pos[1], pos[2])
		}
		return badUsage(fs.name, "sai cách dùng: %s", "wrong usage: %s", strings.Join(pos, " "))
	})
}

func cmdConfig(ctx context.Context, args []string) error {
	fs := flags("config")
	asJSON := jsonFlag(fs)
	remove := fs.Bool("remove", false, i18n.T("Bỏ luật của các thư mục này", "Drop the rules of these folders"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 && pos[0] != "project" {
		return badUsage(fs.name, "không có mục cấu hình %q", "there is no setting %q", pos[0])
	}
	if *remove && len(pos) < 2 || !*remove && len(pos) == 2 {
		return badUsage(fs.name, "thiếu tên thư mục", "missing folder name")
	}
	return withApp(ctx, func(a *app.App) error {
		var rs []store.Rule
		var err error
		switch {
		case *remove:
			rs, err = a.SetRules(ctx, "", pos[1:])
		case len(pos) > 2:
			rs, err = a.SetRules(ctx, pos[1], pos[2:])
		default:
			rs, err = a.Rules(ctx)
		}
		if err != nil {
			return err
		}
		rs = slices.DeleteFunc(rs, func(r store.Rule) bool { return r.Project == "" })
		if *asJSON {
			return printJSON(rs)
		}
		fmt.Print(app.RulesText(rs))
		return nil
	})
}

func printProjects(ps []store.Project) {
	remotes := map[string][]string{}
	for _, p := range ps {
		n := 0
		for _, x := range p.Paths {
			n += x.Sessions
		}
		fmt.Printf("%s  %s  %s\n", p.Name, p.UID, app.SessionCount(n))
		seen := map[string]bool{}
		for _, x := range p.Paths {
			fmt.Printf(i18n.T("    %s:%s  %s, gần nhất %s\n", "    %s:%s  %s, latest %s\n"), x.Host, x.Path, app.SessionCount(x.Sessions), app.Time(x.LastAt))
			if x.Remote != "" && !seen[x.Remote] {
				seen[x.Remote] = true
				remotes[x.Remote] = append(remotes[x.Remote], p.UID)
			}
		}
	}
	for r, uids := range remotes {
		if len(uids) > 1 {
			fmt.Printf(i18n.T("\nCùng repo %s, có thể gộp: kyuc project merge %s\n", "\nSame repo %s, you can merge: kyuc project merge %s\n"), r, strings.Join(uids, " "))
		}
	}
}

func cmdSync(ctx context.Context, args []string) error {
	fs := flags("sync")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	host, err := one(fs, pos, "ssh host")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		r, err := transfer.Sync(ctx, a.Store, host)
		if err == nil {
			fmt.Printf(i18n.T("nhận %d phiên, gửi %d phiên\n", "sessions received: %d, sent: %d\n"), r.Pulled, r.Pushed)
		}
		return err
	})
}

func push(ctx context.Context, a *app.App, host string) (string, error) {
	if host == "" && !a.Cfg.LoggedIn() {
		host = a.Cfg.Central
	}
	if host == "" {
		return pushCentral(ctx, a)
	}
	in, err := a.Ingester()
	if err != nil {
		return "", err
	}
	if _, err := in.Run(ctx); err != nil {
		return "", err
	}
	r, err := transfer.Push(ctx, a.Store, host)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(i18n.T("đã gửi %d phiên lên %s\n%s", "sessions sent: %d, to %s\n%s"), r.Pushed, host, r.Merged), nil
}

func pushCentral(ctx context.Context, a *app.App) (string, error) {
	if a.Central == nil {
		return "", app.ErrNoCentral
	}
	in, err := a.Ingester()
	if err != nil {
		return "", err
	}
	if _, err := in.Run(ctx); err != nil {
		return "", err
	}
	r, err := a.Push(ctx, true, func(done, total int) {
		fmt.Fprintf(os.Stderr, i18n.T("\rđang đẩy %d/%d phiên", "\rpushing sessions %d/%d"), done, total)
	})
	if r.Pushed > 0 {
		fmt.Fprintln(os.Stderr)
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(i18n.T("đã gửi %d phiên lên %s\n%s", "sessions sent: %d, to %s\n%s"), r.Pushed, a.Cfg.Central, app.SameNameText(r.Merges)), nil
}

func cmdPush(ctx context.Context, args []string) error {
	fs := flags("push")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return badUsage(fs.name, "thừa tham số %q", "unexpected argument %q", pos[1])
	}
	return withApp(ctx, func(a *app.App) error {
		out, err := push(ctx, a, strings.Join(pos, ""))
		fmt.Print(out)
		return err
	})
}

func cmdManifest(ctx context.Context, args []string) error {
	if err := none(flags("manifest"), args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		m, err := a.Store.Manifest(ctx)
		if err != nil {
			return err
		}
		return printJSON(m)
	})
}

func cmdExport(ctx context.Context, args []string) error {
	fs := flags("export")
	stdin := fs.Bool("stdin", false, i18n.T("Đọc danh sách phiên từ stdin, xuất ra stdout", "Read session ids from stdin, export to stdout"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		var uids []string
		if *stdin {
			sc := bufio.NewScanner(os.Stdin)
			for sc.Scan() {
				if l := strings.TrimSpace(sc.Text()); l != "" {
					uids = append(uids, l)
				}
			}
			if err := sc.Err(); err != nil {
				return err
			}
			return transfer.Write(ctx, a.Store, os.Stdout, uids)
		}
		m, err := a.Store.Manifest(ctx)
		if err != nil {
			return err
		}
		for uid, n := range m {
			if n >= 0 {
				uids = append(uids, uid)
			}
		}
		out := "kyuc-" + time.Now().Format("20060102-1504") + ".jsonl.gz"
		if len(pos) > 0 {
			out = pos[0]
		}
		f, err := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if err := errors.Join(transfer.Write(ctx, a.Store, f, uids), f.Close()); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, i18n.T("đã xuất %d phiên\n", "sessions exported: %d\n"), len(uids))
		fmt.Println(out)
		return nil
	})
}

func cmdImport(ctx context.Context, args []string) error {
	fs := flags("import")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	name, err := one(fs, pos, i18n.T("file (hoặc - để đọc stdin)", "file (or - to read stdin)"))
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		var r io.Reader = os.Stdin
		if name != "-" {
			f, err := os.Open(name)
			if err != nil {
				return err
			}
			defer f.Close()
			r = f
		}
		l, err := transfer.Read(ctx, a.Store, r)
		fmt.Fprintf(os.Stderr, i18n.T("đã nạp %d phiên\n", "sessions imported: %d\n"), len(l))
		return err
	})
}

func cmdArchive(ctx context.Context, args []string) error { return archive(ctx, "archive", args, true) }

func cmdUnarchive(ctx context.Context, args []string) error {
	return archive(ctx, "unarchive", args, false)
}

func archive(ctx context.Context, name string, args []string, on bool) error {
	fs := flags(name)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := one(fs, pos, i18n.T("phiên", "session"))
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		s, err := a.Session(ctx, ref)
		if err != nil {
			return err
		}
		if err := a.SetArchived(ctx, s.UID, on); err != nil {
			return err
		}
		fmt.Println(s.UID)
		return nil
	})
}

var errPreview = i18n.Errorf("chưa xoá gì; thêm --force để xoá hẳn", "nothing deleted; add --force to delete for good")

func forceFlag(fs *flagSet) *bool {
	return fs.Bool("force", false, i18n.T("Xoá thật; không có cờ này thì chỉ xem trước", "Really delete; without this flag it is only a preview"))
}

func cmdForget(ctx context.Context, args []string) error {
	fs := flags("forget")
	force := forceFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ref, err := one(fs, pos, i18n.T("phiên hoặc id quyết định", "session or decision id"))
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		ds, err := a.Decisions(ctx, app.Scope{All: true}, true, -1)
		if err != nil {
			return err
		}
		for _, d := range ds {
			if d.UID != ref {
				continue
			}
			fmt.Print(app.DecisionsText([]store.Decision{d}))
			if !*force {
				return errPreview
			}
			return a.DeleteDecision(ctx, ref)
		}
		s, err := a.Session(ctx, ref)
		if err != nil {
			return err
		}
		kids, err := a.Children(ctx, s.UID)
		if err != nil {
			return err
		}
		for _, v := range append([]store.Session{s}, kids...) {
			fmt.Printf("%s  %s  %s  %s\n", v.UID, app.Time(v.UpdatedAt), app.MessageCount(v.Messages), textx.Short(v.Title, 70))
		}
		if !*force {
			return errPreview
		}
		return a.DeleteSession(ctx, s.UID)
	})
}

var days = regexp.MustCompile(`^([1-9]\d{0,4})d?$`)

func cmdPrune(ctx context.Context, args []string) error {
	fs := flags("prune")
	force := forceFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	v, err := one(fs, pos, i18n.T("số ngày, ví dụ 365d", "number of days, for example 365d"))
	if err != nil {
		return err
	}
	m := days.FindStringSubmatch(v)
	if m == nil {
		return badUsage(fs.name, "số ngày %q phải có dạng 365d", "number of days %q must look like 365d", v)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return err
	}
	before := time.Now().AddDate(0, 0, -n).UnixMilli()
	return withApp(ctx, func(a *app.App) error {
		count, err := a.Store.OlderThan(ctx, before)
		if err != nil {
			return err
		}
		fmt.Printf(i18n.T("%d phiên không có tin mới từ %s\n", "sessions without new messages since %[2]s: %[1]d\n"), count, app.Time(before))
		if count == 0 {
			return nil
		}
		if !*force {
			return errPreview
		}
		return a.Store.Prune(ctx, before)
	})
}

func cmdRedact(ctx context.Context, args []string) error {
	if err := none(flags("redact"), args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		red, err := redact.New(a.Cfg.RedactExtra)
		if err != nil {
			return err
		}
		n, err := a.Store.Rewrite(ctx, red.Clean)
		fmt.Printf(i18n.T("đã che thêm ở %d chỗ\n", "places newly redacted: %d\n"), n)
		return err
	})
}
