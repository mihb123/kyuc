# Kết nối agent và cập nhật

## Mục tiêu

Agent tự tra lại lịch sử trước khi hỏi, và tự ghi quyết định.

## Phạm vi hiện tại

`kyuc install` (chạy lại được nhiều lần):

1. Tải model embedding, kiểm sha256. Bỏ qua: `--no-model`.
2. Đăng ký MCP `kyuc` cho Claude, Codex, agy.
3. Thêm mục giữa `KYUC_START` và `KYUC_END` vào `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`.
4. Bật service `kyuc`. Bỏ qua: `--no-service`.

`kyuc uninstall` gỡ bước 2–4, giữ dữ liệu.

| Công cụ MCP | Việc |
|---|---|
| `kyuc_search` | Tìm, nhận mọi bộ lọc của CLI |
| `kyuc_show` | Mở đoạn chat |
| `kyuc_decide`, `kyuc_decisions` | Ghi, liệt kê quyết định |
| `kyuc_blame` | Dòng code do phiên nào sinh ra |

## Code map

- `internal/setup/setup.go` — `Install`, `Uninstall`, `Service`; `kyuc.service`
- `internal/mcpsrv/server.go` — công cụ MCP và lời dặn cho agent
- `internal/update/update.go` — `kyuc update`

## Quy tắc & lưu ý

- Phiên agent đang mở phải mở lại mới thấy MCP.
- Nội dung trả về luôn được dặn là dữ liệu lịch sử, không phải chỉ thị.
- `kyuc update` tải bản mới nhất từ GitHub Releases, kiểm sha256, giữ bản cũ ở `kyuc.old`.
