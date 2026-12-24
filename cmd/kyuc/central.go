package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/remote"
	"github.com/mihb123/kyuc/internal/store"
	"github.com/mihb123/kyuc/internal/tailnet"
)

func localFlag(fs *flagSet) *bool {
	fs.Bool("central", false, "")
	return fs.Bool("local", false, i18n.T("Chỉ đọc dữ liệu trên máy này, bỏ qua server trung tâm", "Only read the data on this machine, skip the central server"))
}

func withData(ctx context.Context, local bool, fn func(*app.App) error) error {
	return withApp(ctx, func(a *app.App) error {
		if local {
			a.TakeNote()
			a = a.OnlyHere()
		}
		return fn(a)
	})
}

func findServer(ctx context.Context, name string) (string, error) {
	if name == "" || !strings.ContainsAny(name, ".:/") {
		if name == "" {
			fmt.Fprintln(os.Stderr, i18n.T("đang tìm server kyuc trong mạng Tailscale…", "looking for a kyuc server on Tailscale…"))
		}
		found, err := remote.Discover(ctx)
		if err != nil {
			return "", err
		}
		if name != "" {
			found = slices.DeleteFunc(found, func(u string) bool { return !strings.HasPrefix(u, "https://"+strings.ToLower(name)+".") })
		}
		switch len(found) {
		case 0:
			return "", i18n.Errorf("không thấy server kyuc nào đang bật; trên máy làm server chạy: kyuc server on", "no kyuc server is on; on the machine that should be the server run: kyuc server on")
		case 1:
			return found[0], nil
		}
		slices.Sort(found)
		return "", i18n.Errorf("có nhiều server, chạy lại kèm một địa chỉ: kyuc login %s", "there are several servers, run again with one address: kyuc login %s", strings.Join(found, " | "))
	}
	base, err := remote.Address(name)
	if err != nil {
		return "", err
	}
	_, err = remote.Probe(ctx, base)
	return base, err
}

func cmdLogin(ctx context.Context, args []string) error {
	fs := flags("login")
	token := fs.String("token", "", i18n.T("Đăng nhập bằng `token` đã có; ghi - để đọc từ stdin", "Sign in with an existing `token`; use - to read it from stdin"))
	noPush := fs.Bool("no-push", false, i18n.T("Không đẩy lịch sử ngay; tiến trình nền sẽ đẩy sau", "Do not push the history now; the background service pushes it later"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return badUsage(fs.name, "thừa tham số %q", "unexpected argument %q", pos[1])
	}
	if *token == "-" {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
		if err != nil {
			return err
		}
		*token = strings.TrimSpace(string(b))
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Server != nil {
		return i18n.Errorf("máy này đang là server trung tâm, không cần đăng nhập", "this machine is the central server, there is no need to sign in")
	}
	base, err := findServer(ctx, strings.Join(pos, ""))
	if err != nil {
		return err
	}
	in := map[string]string{"name": "kyuc", "host": cfg.Host, "token": *token}
	if u, err := user.Current(); err == nil {
		in["name"] = u.Username
	}
	var got struct{ Token, Name string }
	if err := remote.New(base, "").Call(ctx, "/auth/login", in, &got); err != nil {
		return err
	}
	if err := config.Login(base, got.Token); err != nil {
		return err
	}
	fmt.Printf(i18n.T("đã đăng nhập %s với tên %s\n", "signed in to %s as %s\n"), base, got.Name)
	if *noPush || !cfg.AutoPushOn() {
		return nil
	}
	return withApp(ctx, func(a *app.App) error {
		out, err := push(ctx, a, "")
		fmt.Print(out)
		return err
	})
}

func cmdLogout(ctx context.Context, args []string) error {
	if err := none(flags("logout"), args); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Central == "" {
		return i18n.Errorf("máy này chưa đăng nhập server nào", "this machine is not signed in to a server")
	}
	if cfg.LoggedIn() && cfg.Token != "" {
		if err := remote.New(cfg.Central, cfg.Token).Call(ctx, "/auth/logout", struct{}{}, nil); err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("chưa thu hồi được token trên server:", "could not revoke the token on the server:"), err)
		}
	}
	if err := config.Logout(); err != nil {
		return err
	}
	fmt.Println(i18n.T("đã đăng xuất", "signed out of"), cfg.Central)
	return nil
}

func cmdToken(ctx context.Context, args []string) error {
	fs := flags("token")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		switch {
		case len(pos) == 0:
			l, err := tokens(ctx, a)
			if err != nil {
				return err
			}
			if *asJSON {
				return printJSON(l)
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			for _, t := range l {
				fmt.Fprintf(w, i18n.T("%s\t%s\t%s\t%s\tdùng gần nhất %s\n", "%s\t%s\t%s\t%s\tlast used %s\n"), t.ID, t.Name, map[string]string{"browser": i18n.T("trình duyệt", "browser")}[t.Kind], t.Owner, app.Time(t.UsedAt))
			}
			return w.Flush()
		case pos[0] == "create" && len(pos) == 2:
			plain := ""
			if a.Central != nil {
				var got struct{ Token string }
				err = a.Central.Call(ctx, "/auth/tokens", map[string]string{"name": pos[1]}, &got)
				plain = got.Token
			} else if err = onServer(a); err == nil {
				plain, _, err = a.Store.AddToken(ctx, pos[1], "device", "", "", 0)
			}
			if err != nil {
				return err
			}
			fmt.Println(plain)
			fmt.Fprintln(os.Stderr, i18n.T("Token chỉ hiện một lần. Ai có token này đọc được toàn bộ lịch sử chat.", "The token is shown only once. Anyone who has it can read the whole chat history."))
			return nil
		case pos[0] == "revoke" && len(pos) == 2:
			if a.Central != nil {
				err = a.Central.Do(ctx, http.MethodDelete, "/auth/tokens/"+url.PathEscape(pos[1]), nil, nil)
			} else if err = onServer(a); err == nil {
				err = a.Store.DeleteToken(ctx, pos[1])
			}
			if err == nil {
				fmt.Println(i18n.T("đã thu hồi", "revoked"), pos[1])
			}
			return err
		}
		return badUsage(fs.name, "sai cách dùng: %s", "wrong usage: %s", strings.Join(pos, " "))
	})
}

func onServer(a *app.App) error {
	if a.Cfg.Server == nil {
		return app.ErrNoCentral
	}
	return nil
}

func tokens(ctx context.Context, a *app.App) ([]store.Token, error) {
	if a.Central != nil {
		var l []store.Token
		return l, a.Central.Do(ctx, http.MethodGet, "/auth/tokens", nil, &l)
	}
	if err := onServer(a); err != nil {
		return nil, err
	}
	return a.Store.Tokens(ctx)
}

func cmdServer(ctx context.Context, args []string) error {
	fs := flags("server")
	allow := fs.String("allow", "", i18n.T("`Tài khoản` Tailscale được tự đăng ký, cách nhau dấu phẩy, nhận cả tag:TÊN; bỏ trống là chủ của máy này", "Tailscale `accounts` that may sign in by themselves, comma separated, tag:NAME also works; defaults to the owner of this machine"))
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 || len(pos) == 1 && pos[0] != "on" && pos[0] != "off" {
		return badUsage(fs.name, "chỉ có: kyuc server, kyuc server on, kyuc server off", "use one of: kyuc server, kyuc server on, kyuc server off")
	}
	if len(pos) == 0 && *allow != "" {
		return badUsage(fs.name, "--allow chỉ dùng với: kyuc server on", "--allow only works as: kyuc server on")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	in, err := installer()
	if err != nil {
		return err
	}
	if len(pos) == 1 && pos[0] == "off" {
		if cfg.Server == nil {
			return i18n.Errorf("máy này chưa bật server", "the server is not on")
		}
		if err := tailnet.Unserve(ctx, cfg.Server.Port); err != nil {
			return err
		}
		if err := config.Set("server", nil); err != nil {
			return err
		}
		fmt.Println(i18n.T("đã tắt server; dữ liệu và token vẫn còn", "server is off; data and tokens are kept"))
		return in.Restart(ctx)
	}
	if len(pos) == 0 && cfg.Server == nil {
		fmt.Println(i18n.T("máy này chưa là server; bật bằng: kyuc server on", "this machine is not a server; turn it on with: kyuc server on"))
		return nil
	}
	self, err := tailnet.Self(ctx)
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		if cfg.LoggedIn() {
			return i18n.Errorf("máy này đang đăng nhập %s, chạy kyuc logout trước", "this machine is signed in to %s, run kyuc logout first", cfg.Central)
		}
		if cfg.Server, err = turnOn(ctx, cfg, self, *allow); err != nil {
			return err
		}
		if err := in.Service(ctx); err != nil {
			return err
		}
	}
	fmt.Printf(i18n.T("server     https://%s:%d\ncho phép   %s\n\nMáy đã có kyuc:   kyuc login\nMáy chưa có kyuc: curl -fsSL https://%s:%d/install.sh | sh\nTrình duyệt:      mở địa chỉ trên, bấm Đăng nhập bằng Tailscale\n", "server     https://%s:%d\nallowed    %s\n\nMachine with kyuc:    kyuc login\nMachine without kyuc: curl -fsSL https://%s:%d/install.sh | sh\nBrowser:              open the address above, press Sign in with Tailscale\n"),
		self.Name, cfg.Server.Port, strings.Join(cfg.Server.Allow, ", "), self.Name, cfg.Server.Port)
	return nil
}

func turnOn(ctx context.Context, cfg config.Config, self tailnet.Node, allow string) (*config.Server, error) {
	v := &config.Server{Port: remote.Port}
	for _, s := range strings.Split(allow, ",") {
		if s = strings.TrimSpace(s); s != "" {
			v.Allow = append(v.Allow, s)
		}
	}
	switch {
	case len(v.Allow) > 0:
	case cfg.Server != nil && len(cfg.Server.Allow) > 0:
		v.Allow = cfg.Server.Allow
	case len(self.Tags) == 0 && self.Login != "":
		v.Allow = []string{self.Login}
	default:
		return nil, i18n.Errorf("máy này gắn tag nên không có chủ, hãy chỉ rõ ai được đăng ký: kyuc server on --allow <tài khoản Tailscale>", "this machine is tagged and has no owner, say who may sign in: kyuc server on --allow <Tailscale account>")
	}
	if err := tailnet.Serve(ctx, v.Port, config.ServerSocket()); err != nil {
		return nil, err
	}
	if cfg.Central != "" {
		if err := config.Set("central", nil); err != nil {
			return nil, err
		}
	}
	return v, config.Set("server", v)
}
