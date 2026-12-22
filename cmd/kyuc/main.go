package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

var version = "dev"

type command struct {
	name, args, help string
	run              func(ctx context.Context, args []string) error
}

func commands() []command {
	return []command{
		{"search", `"<câu hỏi>"`, "tìm trong lịch sử chat và quyết định", cmdSearch},
		{"ask", `"<câu hỏi>"`, "hỏi, nhận câu trả lời kèm ref đoạn chat gốc (gửi trích đoạn cho Claude)", cmdAsk},
		{"show", "<ref>", "mở đoạn chat quanh ref, hoặc cả phiên", cmdShow},
		{"sessions", "", "liệt kê phiên chat", cmdSessions},
		{"decide", `"<vấn đề>" --choice "…"`, "ghi quyết định đã chốt", cmdDecide},
		{"decisions", "", "liệt kê quyết định", cmdDecisions},
		{"blame", "<file>[:dòng[-dòng]]", "dòng code do phiên chat nào sinh ra", cmdBlame},
		{"project", "[merge|split|rename]", "xem, gộp, tách, đổi tên dự án", cmdProject},
		{"sync", "<ssh-host>", "đồng bộ hai chiều với kyuc trên máy khác", cmdSync},
		{"export", "[file]", "xuất dữ liệu ra file .jsonl.gz", cmdExport},
		{"import", "<file>", "nạp file export", cmdImport},
		{"sql", `"SELECT …"`, "truy vấn SQL chỉ đọc (v_messages, v_decisions, …)", cmdSQL},
		{"forget", "<phiên|id quyết định>", "xoá hẳn một phiên hoặc quyết định", cmdForget},
		{"prune", "<số ngày>d", "xoá phiên cũ hơn số ngày", cmdPrune},
		{"redact", "", "che lại secret trong dữ liệu đã lưu theo luật hiện tại", cmdRedact},
		{"status", "", "số liệu, dung lượng, tình trạng nền", cmdStatus},
		{"install", "", "kết nối với Claude, Codex, agy và chạy nền", cmdInstall},
		{"uninstall", "", "gỡ kết nối (giữ dữ liệu)", cmdUninstall},
		{"model", "pull", "tải model embedding", cmdModel},
		{"serve", "", "tiến trình nền", cmdServe},
		{"mcp", "", "MCP server qua stdio", cmdMCP},
		{"manifest", "", "", cmdManifest},
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		if ctx.Err() == nil {
			fmt.Fprintln(os.Stderr, "kyuc:", err)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage()
		return nil
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Println(version)
		return nil
	}
	for _, c := range commands() {
		if c.name == args[0] {
			return c.run(ctx, args[1:])
		}
	}
	return fmt.Errorf("không có lệnh %q, xem: kyuc help", args[0])
}

func usage() {
	fmt.Println("kyuc — lịch sử chat và quyết định của mọi agent trên máy\n\nLệnh (thêm -h để xem cờ):")
	for _, c := range commands() {
		if c.help != "" {
			fmt.Printf("  %-34s %s\n", strings.TrimSpace(c.name+" "+c.args), c.help)
		}
	}
}

func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func flags(name string) *flag.FlagSet { return flag.NewFlagSet("kyuc "+name, flag.ContinueOnError) }

func one(pos []string, what string) (string, error) {
	if len(pos) == 0 {
		return "", fmt.Errorf("thiếu %s", what)
	}
	return strings.Join(pos, " "), nil
}
