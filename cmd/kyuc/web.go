package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"

	"github.com/mihb123/kyuc/internal/app"
	"github.com/mihb123/kyuc/internal/web"
)

func cmdWeb(ctx context.Context, args []string) error {
	fs := flags("web")
	host := fs.String("host", "127.0.0.1", "`Địa chỉ` để máy khác mở được, ví dụ IP Tailscale hoặc IP LAN của máy này")
	port := fs.Int("port", 0, "Dùng `cổng` này; bỏ trống thì chọn ngẫu nhiên lần đầu rồi nhớ lại")
	noOpen := fs.Bool("no-open", false, "Không tự mở trình duyệt")
	if err := none(fs, args); err != nil {
		return err
	}
	return withApp(ctx, func(a *app.App) error {
		return web.Run(ctx, a, *host, *port, func(link string, port int) {
			fmt.Println(link)
			fmt.Fprintln(os.Stderr, "\nLink này xem được toàn bộ lịch sử chat, đừng gửi cho người khác. Ctrl+C để dừng.")
			ip := net.ParseIP(*host)
			if ssh := strings.Fields(os.Getenv("SSH_CONNECTION")); len(ssh) == 4 && ip != nil && ip.IsLoopback() {
				fmt.Fprintf(os.Stderr, "\nBạn đang ở phiên ssh. Để mở link trên máy của bạn, chọn một cách:\n  chạy ở máy của bạn:    ssh -N -L %d:%s:%d %s@%s\n  hoặc chạy lại ở đây:   kyuc web --host %s\n", port, *host, port, os.Getenv("USER"), ssh[2], ssh[2])
				return
			}
			if *noOpen || (os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "") {
				return
			}
			if err := exec.CommandContext(ctx, "xdg-open", link).Start(); err != nil {
				fmt.Fprintln(os.Stderr, "không tự mở được trình duyệt:", err)
			}
		})
	})
}
