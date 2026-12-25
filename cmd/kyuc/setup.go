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
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/mcpsrv"
	"github.com/mihb123/kyuc/internal/meili"
	"github.com/mihb123/kyuc/internal/server"
	"github.com/mihb123/kyuc/internal/setup"
	"github.com/mihb123/kyuc/internal/update"
)

type status struct {
	Version   string `json:"version"`
	Daemon    string `json:"daemon"`
	Central   string `json:"central"`
	Sessions  int    `json:"sessions"`
	Messages  int    `json:"messages"`
	Decisions int    `json:"decisions"`
	Edits     int    `json:"edits"`
	Vectors   int    `json:"vectors"`
	Pending   int    `json:"pending"`
	Fine      int    `json:"gpu_vectors"`
	GPU       bool   `json:"gpu_connected"`
	Model     bool   `json:"model_installed"`
	Commits   int    `json:"commits"`
	Find      bool   `json:"meilisearch_installed"`
	FindLeft  int    `json:"meilisearch_pending"`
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
		st := status{Version: version, Daemon: i18n.T("đang chạy", "running"), Sessions: c.Sessions, Messages: c.Messages, Decisions: c.Decisions, Edits: c.Edits,
			Vectors: c.Vectors, Pending: c.Pending, Fine: c.Fine, GPU: a.Client.GPULive(ctx), Model: embed.Installed(config.DataDir()), Commits: c.Commits, Find: meili.Installed(config.DataDir()), FindLeft: c.FindPending, KeepDays: a.Cfg.KeepDays, Database: config.DB(), Config: config.File()}
		for _, s := range []string{"", "-wal"} {
			if f, err := os.Stat(config.DB() + s); err == nil {
				st.Bytes += f.Size()
			}
		}
		if err := a.Client.Sync(ctx); errors.Is(err, daemon.ErrDown) {
			st.Daemon = err.Error()
		} else if err != nil {
			st.Daemon += i18n.T(", lần nạp gần nhất: ", ", last load: ") + err.Error()
		}
		st.Central = centralState(ctx, a)
		if *asJSON {
			return printJSON(st)
		}
		keep := i18n.T("mãi mãi", "forever")
		if st.KeepDays > 0 {
			keep = fmt.Sprintf(i18n.T("%d ngày", "%d days"), st.KeepDays)
		}
		vec := fmt.Sprintf(i18n.T("%d/%d đoạn", "%d/%d chunks"), st.Vectors, st.Vectors+st.Pending)
		if !a.Cfg.EmbeddingOn() {
			vec += i18n.T(" (đang tắt trong cấu hình)", " (off in the config)")
		} else if !st.Model {
			vec += i18n.T(" (chưa cài model: kyuc model pull)", " (model not installed: kyuc model pull)")
		}
		if st.GPU || st.Fine > 0 {
			state := i18n.T("chưa nối", "not connected")
			if st.GPU {
				state = i18n.T("đang nối", "connected")
			}
			vec += fmt.Sprintf("\nGPU        %s, "+i18n.T("%d/%d đoạn", "%d/%d chunks"), state, st.Fine, st.Vectors+st.Pending)
		}
		quick := "Meilisearch"
		switch {
		case !a.Cfg.FindOn():
			quick = i18n.T("SQLite (Meilisearch đang tắt trong cấu hình)", "SQLite (Meilisearch is off in the config)")
		case !st.Find:
			quick = i18n.T("SQLite (chưa cài Meilisearch: kyuc model pull)", "SQLite (Meilisearch not installed: kyuc model pull)")
		case st.FindLeft > 0:
			quick += fmt.Sprintf(i18n.T(", còn %d đoạn chờ nạp", ", %d chunks left to index"), st.FindLeft)
		}
		fmt.Printf(i18n.T("phiên bản  %s\nnền        %s\nserver     %s\nphiên      %d\ntin        %d\ncommit     %d\nquyết định %d\nlần sửa    %d\nembedding  %s\ntìm nhanh  %s\ngiữ        %s\ndatabase   %s (%.1f MB)\ncấu hình   %s\n", "version    %s\nservice    %s\nserver     %s\nsessions   %d\nmessages   %d\ncommits    %d\ndecisions  %d\nedits      %d\nembedding  %s\nfind       %s\nkeep       %s\ndatabase   %s (%.1f MB)\nconfig     %s\n"),
			st.Version, st.Daemon, st.Central, st.Sessions, st.Messages, st.Commits, st.Decisions, st.Edits, vec, quick, keep, st.Database, float64(st.Bytes)/1e6, st.Config)
		return nil
	})
}

func centralState(ctx context.Context, a *app.App) string {
	switch {
	case a.Cfg.Server != nil:
		return i18n.T("máy này là server trung tâm (xem: kyuc server)", "this machine is the central server (see: kyuc server)")
	case a.Cfg.Central == "":
		return i18n.T("chưa đăng nhập (kyuc login), chỉ dùng dữ liệu trên máy này", "not signed in (kyuc login), only using the data on this machine")
	case a.Central == nil && a.Cfg.LoggedIn():
		return a.Cfg.Central + i18n.T(", thiếu token, chạy: kyuc login", ", no token, run: kyuc login")
	case a.Central == nil:
		return a.Cfg.Central + i18n.T(" (chỉ đẩy qua ssh), chạy kyuc login để dùng làm dữ liệu chính", " (push over ssh only), run kyuc login to use it as the main data")
	}
	if _, err := tokens(ctx, a); err != nil {
		return a.Cfg.Central + ", " + err.Error()
	}
	return a.Cfg.Central + i18n.T(", đang dùng làm dữ liệu chính", ", used as the main data")
}

func cmdServe(ctx context.Context, args []string) error {
	if err := none(flags("serve"), args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		lock, err := daemon.Lock()
		if err != nil {
			return err
		}
		defer lock.Close()
		in, err := a.Ingester()
		if err != nil {
			return err
		}
		sender := *a
		if a.Cfg.Server == nil {
			return daemon.Run(ctx, a.Store, a.Cfg, in, sender.AutoPush, a.GPUWork())
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		web := make(chan error, 1)
		go func() {
			defer cancel()
			web <- server.Run(ctx, a, version)
		}()
		err = daemon.Run(ctx, a.Store, a.Cfg, in, sender.AutoPush, a.GPUWork())
		cancel()
		return errors.Join(err, <-web)
	})
}

func cmdMCP(ctx context.Context, args []string) error {
	if err := none(flags("mcp"), args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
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
	switch strings.Join(pos, " ") {
	case "pull":
		return pullModels(ctx)
	case "gpu on":
		return gpuOn(ctx)
	case "gpu off":
		return setGPU(ctx, nil)
	}
	return badUsage(fs.name, "chỉ có: kyuc model pull, kyuc model gpu on, kyuc model gpu off", "the forms are: kyuc model pull, kyuc model gpu on, kyuc model gpu off")
}

func gpuOn(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := embed.InstallGPU(ctx, config.DataDir(), logf); err != nil {
		return err
	}
	if !cfg.GPU {
		logf(i18n.T("chạy thử model GPU, lần đầu có thể mất 1–2 phút", "trying the GPU models, the first time can take 1–2 minutes"))
		if err := embed.TryGPU(ctx, config.DataDir()); err != nil {
			return err
		}
	}
	return setGPU(ctx, true)
}

func setGPU(ctx context.Context, on any) error {
	if err := config.Set("gpu", on); err != nil {
		return err
	}
	in, err := installer()
	if err != nil || !serviceActive(ctx) {
		return err
	}
	return in.Service(ctx)
}

func serviceActive(ctx context.Context) bool {
	return exec.CommandContext(ctx, "systemctl", "--user", "is-active", "-q", "kyuc").Run() == nil
}

func pullModels(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.EmbeddingOn() {
		err = embed.Install(ctx, config.DataDir(), logf)
	}
	if cfg.GPU {
		err = errors.Join(err, embed.InstallGPU(ctx, config.DataDir(), logf))
	}
	if cfg.FindOn() {
		err = errors.Join(err, meili.Install(ctx, config.DataDir(), logf))
	}
	return err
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
	cfg, err := config.Load()
	if err != nil {
		return setup.Installer{}, err
	}
	return setup.Installer{Home: home, Bin: bin, GPU: cfg.GPU, Log: func(f string, a ...any) { logf(fmt.Sprintf(f, a...)) }}, nil
}

func cmdLang(_ context.Context, args []string) error {
	fs := flags("lang")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		fmt.Println(i18n.Current())
		return nil
	}
	l, ok := i18n.Parse(pos[0])
	if !ok || len(pos) > 1 {
		return badUsage(fs.name, "chỉ có hai ngôn ngữ: vi, en", "there are two languages: vi, en")
	}
	if err := config.SetLang(l); err != nil {
		return err
	}
	i18n.Set(l)
	fmt.Fprintln(os.Stderr, i18n.T("đã chuyển sang tiếng Việt; chạy kyuc install để đổi cả hướng dẫn cho agent", "switched to English; run kyuc install to change the agent guidance too"))
	return nil
}

func keepLang(in setup.Installer) error {
	cfg, err := config.Load()
	if err != nil || cfg.Lang != "" {
		return err
	}
	if os.Getenv("KYUC_LANG") == "" && in.InVietnamese() {
		i18n.Set(i18n.VI)
	}
	return config.SetLang(i18n.Current())
}

func cmdInstall(ctx context.Context, args []string) error {
	fs := flags("install")
	agents := fs.String("agents", "", i18n.T("Chỉ các `agent` này, cách nhau dấu phẩy; bỏ trống là mọi agent có trên máy", "Only these `agents`, comma separated; defaults to every agent on this machine"))
	noService := fs.Bool("no-service", false, i18n.T("Không cài tiến trình nền systemd", "Do not install the systemd service"))
	noModel := fs.Bool("no-model", false, i18n.T("Không tải model embedding và Meilisearch", "Do not download the embedding model and Meilisearch"))
	if err := none(fs, args); err != nil {
		return err
	}
	in, err := installer()
	if err != nil {
		return err
	}
	if err := keepLang(in); err != nil {
		return err
	}
	list := in.Agents()
	if *agents != "" {
		list = strings.Split(*agents, ",")
	}
	if !*noModel {
		if err := pullModels(ctx); err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("tải model, Meilisearch:", "downloading the model and Meilisearch:"), err)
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
	check := fs.Bool("check", false, i18n.T("Chỉ xem có bản mới không, không tải", "Only check for a new version, do not download"))
	if err := none(fs, args); err != nil {
		return err
	}
	r, err := update.Latest(ctx)
	if err != nil {
		return err
	}
	if r.Tag == version {
		fmt.Println(i18n.T("đang dùng bản mới nhất", "already on the latest version"), version)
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
			fmt.Fprintln(os.Stderr, i18n.T("tải model:", "downloading the model:"), err)
		}
	}
	if l := in.Connected(); len(l) > 0 {
		guide := exec.CommandContext(ctx, in.Bin, "install", "--no-model", "--no-service", "--agents", strings.Join(l, ","))
		guide.Stderr = os.Stderr
		if err := guide.Run(); err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("cài lại hướng dẫn cho agent:", "reinstalling the agent guidance:"), err)
		}
	}
	return restart(ctx, in)
}

func restart(ctx context.Context, in setup.Installer) error {
	if !serviceActive(ctx) {
		return nil
	}
	return in.Restart(ctx)
}
