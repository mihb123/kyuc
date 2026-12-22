package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/daemon"
	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/mcpsrv"
	"github.com/mihb123/kyuc/internal/redact"
	"github.com/mihb123/kyuc/internal/setup"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/transfer"
)

func cmdProject(ctx context.Context, args []string) error {
	fs := flags("project")
	asJSON := fs.Bool("json", false, "in JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if len(pos) == 0 {
			ps, err := a.Store.Projects(ctx)
			if err != nil {
				return err
			}
			if *asJSON {
				return printJSON(ps)
			}
			printProjects(ps)
			return nil
		}
		find := func(ref string) (store.Project, error) {
			if strings.HasPrefix(ref, "~/") {
				ref = filepath.Join(a.Home, ref[2:])
			}
			return a.Store.Project(ctx, a.Cfg.Host, strings.TrimSuffix(ref, "/"))
		}
		switch {
		case pos[0] == "merge" && len(pos) >= 3:
			target, err := find(pos[1])
			if err != nil {
				return err
			}
			var from []store.Project
			for _, r := range pos[2:] {
				p, err := find(r)
				if err != nil {
					return err
				}
				from = append(from, p)
			}
			if err := a.Store.MergeProjects(ctx, target, from); err != nil {
				return err
			}
			p, err := a.Store.Project(ctx, a.Cfg.Host, target.UID)
			if err == nil {
				printProjects([]store.Project{p})
			}
			return err
		case pos[0] == "split" && len(pos) == 2:
			host, path, ok := strings.Cut(pos[1], ":")
			if !ok {
				host, path = a.Cfg.Host, pos[1]
			}
			return a.Store.SplitPath(ctx, host, strings.TrimSuffix(path, "/"))
		case pos[0] == "rename" && len(pos) == 3:
			p, err := find(pos[1])
			if err != nil {
				return err
			}
			return a.Store.RenameProject(ctx, p.UID, pos[2])
		}
		return errors.New("cách dùng: kyuc project | project merge <giữ lại> <gộp vào…> | project split <đường dẫn> | project rename <dự án> <tên>")
	})
}

func printProjects(ps []store.Project) {
	remotes := map[string][]string{}
	for _, p := range ps {
		n := 0
		for _, x := range p.Paths {
			n += x.Sessions
		}
		fmt.Printf("%s  %s  %d phiên\n", p.Name, p.UID, n)
		seen := map[string]bool{}
		for _, x := range p.Paths {
			fmt.Printf("    %s:%s  %d phiên, gần nhất %s\n", x.Host, x.Path, x.Sessions, app.Time(x.LastAt))
			if x.Remote != "" && !seen[x.Remote] {
				seen[x.Remote] = true
				remotes[x.Remote] = append(remotes[x.Remote], p.UID)
			}
		}
	}
	for r, uids := range remotes {
		if len(uids) > 1 {
			fmt.Printf("\nCùng repo %s, có thể gộp: kyuc project merge %s\n", r, strings.Join(uids, " "))
		}
	}
}

func cmdSync(ctx context.Context, args []string) error {
	pos, err := parse(flags("sync"), args)
	if err != nil {
		return err
	}
	host, err := one(pos, "ssh host")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Refresh(ctx); err != nil {
			return err
		}
		r, err := transfer.Sync(ctx, a.Store, host)
		if err == nil {
			fmt.Printf("nhận %d phiên, gửi %d phiên\n", r.Pulled, r.Pushed)
		}
		return err
	})
}

func cmdManifest(ctx context.Context, _ []string) error {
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
	stdin := fs.Bool("stdin", false, "đọc danh sách phiên từ stdin, xuất ra stdout")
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
		fmt.Printf("đã xuất %d phiên ra %s\n", len(uids), out)
		return nil
	})
}

func cmdImport(ctx context.Context, args []string) error {
	pos, err := parse(flags("import"), args)
	if err != nil {
		return err
	}
	name, err := one(pos, "file (hoặc - để đọc stdin)")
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
		n, err := transfer.Read(ctx, a.Store, r)
		fmt.Fprintf(os.Stderr, "đã nạp %d phiên\n", n)
		return err
	})
}

func cmdForget(ctx context.Context, args []string) error {
	pos, err := parse(flags("forget"), args)
	if err != nil {
		return err
	}
	ref, err := one(pos, "phiên hoặc id quyết định")
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if err := a.Store.DeleteDecision(ctx, ref); err == nil {
			fmt.Println("đã xoá quyết định", ref)
			return nil
		} else if !errors.Is(err, store.ErrNotFound) {
			return err
		}
		s, err := a.Store.Session(ctx, ref)
		if err != nil {
			return err
		}
		if err := a.Store.DeleteSession(ctx, s.UID); err != nil {
			return err
		}
		fmt.Println("đã xoá phiên", s.UID, "và các phiên con; log gốc của agent vẫn còn trên máy")
		return nil
	})
}

var days = regexp.MustCompile(`^(\d+)d?$`)

func cmdPrune(ctx context.Context, args []string) error {
	pos, err := parse(flags("prune"), args)
	if err != nil {
		return err
	}
	v, err := one(pos, "số ngày, ví dụ 365d")
	if err != nil {
		return err
	}
	m := days.FindStringSubmatch(v)
	if m == nil {
		return fmt.Errorf("số ngày %q không hợp lệ", v)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 {
		return fmt.Errorf("số ngày %q không hợp lệ", v)
	}
	return withApp(ctx, func(a *app.App) error {
		return a.Store.Prune(ctx, time.Now().AddDate(0, 0, -n).UnixMilli())
	})
}

func cmdRedact(ctx context.Context, _ []string) error {
	return withApp(ctx, func(a *app.App) error {
		red, err := redact.New(a.Cfg.RedactExtra)
		if err != nil {
			return err
		}
		n, err := a.Store.Rewrite(ctx, red.Clean)
		fmt.Printf("đã che thêm ở %d chỗ\n", n)
		return err
	})
}

func cmdStatus(ctx context.Context, _ []string) error {
	return withApp(ctx, func(a *app.App) error {
		c, err := a.Store.Counts(ctx)
		if err != nil {
			return err
		}
		size := int64(0)
		for _, s := range []string{"", "-wal"} {
			if st, err := os.Stat(config.DB() + s); err == nil {
				size += st.Size()
			}
		}
		run := "đang chạy"
		if err := a.Client.Sync(ctx); errors.Is(err, daemon.ErrDown) {
			run = err.Error()
		} else if err != nil {
			run = "đang chạy, lần nạp gần nhất: " + err.Error()
		}
		keep := "mãi mãi"
		if a.Cfg.KeepDays > 0 {
			keep = fmt.Sprintf("%d ngày", a.Cfg.KeepDays)
		}
		vec := fmt.Sprintf("%d/%d đoạn", c.Vectors, c.Vectors+c.Pending)
		if !embed.Installed(config.DataDir()) {
			vec += " (chưa cài model: kyuc model pull)"
		}
		fmt.Printf("nền        %s\nphiên      %d\ntin        %d\nquyết định %d\nlần sửa    %d\nembedding  %s\ngiữ        %s\ndatabase   %s (%.1f MB)\ncấu hình   %s\n",
			run, c.Sessions, c.Messages, c.Decisions, c.Edits, vec, keep, config.DB(), float64(size)/1e6, config.File())
		return nil
	})
}

func cmdServe(ctx context.Context, _ []string) error {
	return withApp(ctx, func(a *app.App) error {
		in, err := a.Ingester()
		if err != nil {
			return err
		}
		return daemon.Run(ctx, a.Store, a.Cfg, in)
	})
}

func cmdMCP(ctx context.Context, _ []string) error {
	return withApp(ctx, func(a *app.App) error { return mcpsrv.Run(ctx, a, version) })
}

func cmdModel(ctx context.Context, args []string) error {
	if len(args) != 1 || args[0] != "pull" {
		return errors.New("cách dùng: kyuc model pull")
	}
	return embed.Install(ctx, config.DataDir(), func(s string) { fmt.Println(s) })
}

func installer() (setup.Installer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return setup.Installer{}, err
	}
	bin, err := os.Executable()
	if err != nil {
		return setup.Installer{}, err
	}
	if p, err := exec.LookPath("kyuc"); err == nil {
		bin = p
	}
	return setup.Installer{Home: home, Bin: bin, Log: func(f string, a ...any) { fmt.Printf(f+"\n", a...) }}, nil
}

func cmdInstall(ctx context.Context, args []string) error {
	fs := flags("install")
	agents := fs.String("agents", "", "claude,codex,agy; mặc định mọi agent có trên máy")
	noService := fs.Bool("no-service", false, "không cài tiến trình nền systemd")
	noModel := fs.Bool("no-model", false, "không tải model embedding")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	in, err := installer()
	if err != nil {
		return err
	}
	list := in.Agents()
	if *agents != "" {
		list = strings.Split(*agents, ",")
	}
	if !*noModel {
		if err := embed.Install(ctx, config.DataDir(), func(s string) { fmt.Println(s) }); err != nil {
			fmt.Fprintln(os.Stderr, "embedding:", err)
		}
	}
	if err := in.Install(ctx, list); err != nil {
		return err
	}
	if *noService {
		return nil
	}
	return in.Service(ctx)
}

func cmdUninstall(ctx context.Context, _ []string) error {
	in, err := installer()
	if err != nil {
		return err
	}
	return errors.Join(in.Uninstall(ctx, in.Agents()), in.RemoveService(ctx))
}
