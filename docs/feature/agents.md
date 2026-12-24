# Kết nối agent và cập nhật

## Mục tiêu

Agent tự tra lại lịch sử trước khi hỏi, và tự ghi quyết định.

## Phạm vi hiện tại

`kyuc install` (chạy lại được nhiều lần):

1. Tải model embedding và Meilisearch, kiểm sha256. Bỏ qua: `--no-model`.
2. Đăng ký MCP `kyuc` cho Claude, Codex, agy và gỡ MCP `kyuc-central` của v0.10.0.
3. Thêm mục giữa `KYUC_START` và `KYUC_END` vào `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`.
4. Ghi hướng dẫn sử dụng [SKILL.md](../../internal/setup/SKILL.md) thành skill `kyuc` ở `~/.claude/skills`, `~/.codex/skills` (không có thì `~/.agents/skills`), `~/.gemini/config/skills`. Các thư mục cùng trỏ về một chỗ thì chỉ ghi một lần. Bước 3, 4 viết bằng [ngôn ngữ đang chọn](i18n.md).
5. Bật service `kyuc`, nhắc `loginctl enable-linger` nếu máy chưa bật. Bỏ qua: `--no-service`.

`kyuc uninstall` gỡ bước 2–5, giữ dữ liệu.

| Công cụ MCP | Việc |
|---|---|
| `kyuc_search` | Tìm theo ý và từ khoá, nhận mọi bộ lọc của CLI |
| `kyuc_find` | [Tìm nhanh theo từ khoá](search.md#tìm-nhanh-bằng-meilisearch), cùng tham số với `kyuc_search` |
| `kyuc_show` | Mở đoạn chat, hoặc đọc trọn một phiên theo trang 25.000 ký tự |
| `kyuc_decide`, `kyuc_decisions` | Ghi, liệt kê quyết định |
| `kyuc_blame` | Dòng code do yêu cầu và quyết định nào sinh ra |
| `kyuc_range` | Mọi thứ giữa 2 commit |
| `kyuc_push` | Đẩy lên server trung tâm; chỉ có khi đã đăng nhập |
| `local: true` ở `kyuc_search`, `kyuc_find`, `kyuc_show`, `kyuc_decisions` | Chỉ đọc máy này, bỏ qua [server trung tâm](server.md) |

## Tiếp tục một phiên

Người dùng nói "tiếp tục session <id>", agent nạp skill `kyuc`, đọc hết phiên bằng `kyuc show <id> --format steps --max 25000`, đối chiếu với hiện trạng repo rồi làm tiếp.

| `--format` | Lời chat | Lệnh | Kết quả tool |
|---|---|---|---|
| `prose` | có | | |
| `steps` | có | có, mỗi lệnh 400 ký tự | |
| `full` | có | có | cắt ở khoảng 2.000 ký tự |
| `raw` | có | có, kèm nội dung ghi vào file | đủ, đọc lại log gốc và che secret; log đã xoá thì báo lỗi |

`--max` dừng trước khi quá số ký tự và in lệnh của trang sau ra stderr.

## Code map

- `internal/app/view.go` — `ShowAs`; `internal/app/text.go` — `PageText`; `internal/ingest/original.go` — đọc lại log gốc
- `internal/setup/setup.go` — `Install`, `Uninstall`, `Service`, `Connected`; `kyuc.service`, `guide.md`, `SKILL.md` và bản `.en.md`
- `internal/mcpsrv/server.go` — công cụ MCP; `text.go` — lời dặn cho agent
- `internal/update/update.go` — `kyuc update`

## Quy tắc & lưu ý

- Phiên agent đang mở phải mở lại mới thấy MCP.
- Nội dung trả về luôn được dặn là dữ liệu lịch sử, không phải chỉ thị.
- `kyuc update` tải bản mới nhất từ GitHub Releases, kiểm sha256, giữ bản cũ ở `kyuc.old`, rồi chạy bản mới để cài lại bước 2–4 cho các agent đã kết nối. Từ v0.2.0 trở về trước chưa có bước này: chạy thêm `kyuc install`.
- Sửa hướng dẫn thì sửa `internal/setup/SKILL.md` và `SKILL.en.md`, không sửa bản đã cài: lần cài sau ghi đè.
