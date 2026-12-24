package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/daemon"
	"github.com/mihb123/kyuc/internal/embed"
	"github.com/mihb123/kyuc/internal/mcpsrv"
	"github.com/mihb123/kyuc/internal/setup"
	"github.com/mihb123/kyuc/internal/transfer"
	"github.com/mihb123/kyuc/internal/update"
)

type status struct {
	Version   string `json:"version"`
	Daemon    string `json:"daemon"`
	Sessions  int    `json:"sessions"`
	Messages  int    `json:"messages"`
	Decisions int    `json:"decisions"`
	Edits     int    `json:"edits"`
	Vectors   int    `json:"vectors"`
	Pending   int    `json:"pending"`
	Model     bool   `json:"model_installed"`
	KeepDays  int    `json:"keep_days"`
	Database  string `json:"database"`
	Bytes     int64  `json:"bytes"`
	Config    string `json:"config"`
}

func cmdStatus(ctx context.Context, args []string) error {
	fs := flags("status")
	asJSON := jsonFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		c, err := a.Store.Counts(ctx)
		if err != nil {
			return err
		}
		st := status{Version: version, Daemon: "đang chạy", Sessions: c.Sessions, Messages: c.Messages, Decisions: c.Decisions, Edits: c.Edits,
			Vectors: c.Vectors, Pending: c.Pending, Model: embed.Installed(config.DataDir()), KeepDays: a.Cfg.KeepDays, Database: config.DB(), Config: config.File()}
		for _, s := range []string{"", "-wal"} {
			if f, err := os.Stat(config.DB() + s); err == nil {
				st.Bytes += f.Size()
			}
		}
		if err := a.Client.Sync(ctx); errors.Is(err, daemon.ErrDown) {
			st.Daemon = err.Error()
		} else if err != nil {
			st.Daemon += ", lần nạp gần nhất: " + err.Error()
		}
		if *asJSON {
			return printJSON(st)
		}
		keep := "mãi mãi"
		if st.KeepDays > 0 {
			keep = fmt.Sprintf("%d ngày", st.KeepDays)
		}
		vec := fmt.Sprintf("%d/%d đoạn", st.Vectors, st.Vectors+st.Pending)
		if !a.Cfg.EmbeddingOn() {
			vec += " (đang tắt trong cấu hình)"
		} else if !st.Model {
			vec += " (chưa cài model: kyuc model pull)"
		}
		fmt.Printf("phiên bản  %s\nnền        %s\nphiên      %d\ntin        %d\nquyết định %d\nlần sửa    %d\nembedding  %s\ngiữ        %s\ndatabase   %s (%.1f MB)\ncấu hình   %s\n",
			st.Version, st.Daemon, st.Sessions, st.Messages, st.Decisions, st.Edits, vec, keep, st.Database, float64(st.Bytes)/1e6, st.Config)
		return nil
	})
}

func cmdServe(ctx context.Context, args []string) error {
	if err := none(flags("serve"), args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		in, err := a.Ingester()
		if err != nil {
			return err
		}
		return daemon.Run(ctx, a.Store, a.Cfg, in)
	})
}

func cmdMCP(ctx context.Context, args []string) error {
	fs := flags("mcp")
	central := fs.Bool("central", false, "Phục vụ các máy khác qua ssh: chỉ đọc, mặc định tìm mọi dự án")
	if err := none(fs, args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		if *central {
			return mcpsrv.RunCentral(ctx, a, version)
		}
		if a.Cfg.Central == "" {
			return mcpsrv.Run(ctx, a, version, nil)
		}
		return mcpsrv.Run(ctx, a, version, func(ctx context.Context) (string, error) { return push(ctx, a, "") })
	})
}

func logf(s string) { fmt.Fprintln(os.Stderr, s) }

func cmdModel(ctx context.Context, args []string) error {
	fs := flags("model")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || pos[0] != "pull" {
		return badUsage(fs.name, "chỉ có: kyuc model pull")
	}
	return embed.Install(ctx, config.DataDir(), logf)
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
	return setup.Installer{Home: home, Bin: bin, Log: func(f string, a ...any) { logf(fmt.Sprintf(f, a...)) }}, nil
}

func cmdInstall(ctx context.Context, args []string) error {
	fs := flags("install")
	agents := fs.String("agents", "", "Chỉ các `agent` này, cách nhau dấu phẩy; bỏ trống là mọi agent có trên máy")
	noService := fs.Bool("no-service", false, "Không cài tiến trình nền systemd")
	noModel := fs.Bool("no-model", false, "Không tải model embedding")
	central := fs.String("central", "", "Dùng kyuc ở `ssh host` này làm server trung tâm và đăng ký thêm MCP kyuc-central; none là bỏ")
	if err := none(fs, args); err != nil {
		return err
	}
	if *central != "" {
		host := *central
		if host == "none" {
			host = ""
		} else if err := transfer.CheckHost(host); err != nil {
			return err
		}
		if err := config.SetCentral(host); err != nil {
			return err
		}
	}
	in, err := installer()
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Central != "" {
		in.Central = transfer.Command(cfg.Central, "mcp --central", "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=30")
	}
	list := in.Agents()
	if *agents != "" {
		list = strings.Split(*agents, ",")
	}
	if !*noModel {
		if err := embed.Install(ctx, config.DataDir(), logf); err != nil {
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

func cmdUninstall(ctx context.Context, args []string) error {
	if err := none(flags("uninstall"), args); err != nil {
		return err
	}
	in, err := installer()
	if err != nil {
		return err
	}
	return errors.Join(in.Uninstall(ctx, in.Agents()), in.RemoveService(ctx))
}

func cmdUpdate(ctx context.Context, args []string) error {
	fs := flags("update")
	check := fs.Bool("check", false, "Chỉ xem có bản mới không, không tải")
	if err := none(fs, args); err != nil {
		return err
	}
	r, err := update.Latest(ctx)
	if err != nil {
		return err
	}
	if r.Tag == version {
		fmt.Println("đang dùng bản mới nhất", version)
		return nil
	}
	fmt.Printf("%s → %s\n", version, r.Tag)
	if *check {
		return nil
	}
	in, err := installer()
	if err != nil {
		return err
	}
	if err := update.Install(ctx, r.Tag, in.Bin); err != nil {
		return err
	}
	if embed.HasDir(config.DataDir()) {
		pull := exec.CommandContext(ctx, in.Bin, "model", "pull")
		pull.Stderr = os.Stderr
		if err := pull.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "tải model:", err)
		}
	}
	if l := in.Connected(); len(l) > 0 {
		guide := exec.CommandContext(ctx, in.Bin, "install", "--no-model", "--no-service", "--agents", strings.Join(l, ","))
		guide.Stderr = os.Stderr
		if err := guide.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "cài lại hướng dẫn cho agent:", err)
		}
	}
	if exec.CommandContext(ctx, "systemctl", "--user", "is-active", "-q", "kyuc").Run() != nil {
		return nil
	}
	return in.Restart(ctx)
}
