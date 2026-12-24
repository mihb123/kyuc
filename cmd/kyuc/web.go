package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/web"
)

func cmdWeb(ctx context.Context, args []string) error {
	fs := flags("web")
	host := fs.String("host", "127.0.0.1", i18n.T("`Địa chỉ` để máy khác mở được, ví dụ IP Tailscale hoặc IP LAN của máy này", "`Address` other machines can open, such as the Tailscale or LAN IP of this machine"))
	port := fs.Int("port", 0, i18n.T("Dùng `cổng` này; bỏ trống thì chọn ngẫu nhiên lần đầu rồi nhớ lại", "Use this `port`; defaults to a random one that is remembered"))
	noOpen := fs.Bool("no-open", false, i18n.T("Không tự mở trình duyệt", "Do not open the browser"))
	local := localFlag(fs)
	if err := none(fs, args); err != nil {
		return err
	}
	return withData(ctx, *local, func(a *app.App) error {
		return web.Run(ctx, a, *host, *port, func(link string, port int) {
			fmt.Println(link)
			fmt.Fprintln(os.Stderr, i18n.T("\nLink này xem được toàn bộ lịch sử chat, đừng gửi cho người khác. Ctrl+C để dừng.", "\nThis link shows your whole chat history, do not share it. Ctrl+C to stop."))
			ip := net.ParseIP(*host)
			if ssh := strings.Fields(os.Getenv("SSH_CONNECTION")); len(ssh) == 4 && ip != nil && ip.IsLoopback() {
				fmt.Fprintf(os.Stderr, i18n.T("\nBạn đang ở phiên ssh. Để mở link trên máy của bạn, chọn một cách:\n  chạy ở máy của bạn:    ssh -N -L %d:%s:%d %s@%s\n  hoặc chạy lại ở đây:   kyuc web --host %s\n", "\nYou are in an ssh session. To open the link on your own machine, do one of these:\n  run on your machine:   ssh -N -L %d:%s:%d %s@%s\n  or run again here:     kyuc web --host %s\n"), port, *host, port, os.Getenv("USER"), ssh[2], ssh[2])
				return
			}
			if *noOpen || (os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "") {
				return
			}
			if err := exec.CommandContext(ctx, "xdg-open", link).Start(); err != nil {
				fmt.Fprintln(os.Stderr, i18n.T("không tự mở được trình duyệt:", "could not open the browser:"), err)
			}
		})
	})
}
