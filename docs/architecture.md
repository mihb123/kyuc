# Kiến trúc

```mermaid
flowchart LR
  A["log Claude, Codex, agy"] -->|"đọc phần mới, 15 giây/lần"| P["source: phân tích"]
  P --> R["redact: che secret"]
  R --> D[("kyuc.db: SQLite + FTS5")]
  G["git log của từng repo"] --> P
  D --> E["embed: llama-server, Bekko a25m"]
  D --> Q["meili: Meilisearch"]
  Q --> S
  E -->|"vector int8"| D
  C["CLI"] --> S["search, show, blame, decide"]
  M["MCP cho agent"] --> S
  S --> D
  S <-->|"https trong mạng Tailscale"| K["server trung tâm"]
  D <-->|"kyuc sync qua ssh"| O["kyuc máy khác"]
```

## Quyết định chính

| Chọn | Vì sao |
|---|---|
| Đọc file log, không dùng hook | Không làm chậm hay chặn agent; nạp được cả lịch sử cũ; Codex không phải duyệt hook. `search`, `show`, `blame` tự nạp tin mới trước khi trả lời |
| Một DB chung cho cả máy | Tìm được xuyên dự án; dự án là bộ lọc |
| Dự án = `host:đường/dẫn gốc git` | Thư mục con và git worktree tính vào repo gốc. Gộp = trỏ nhiều đường dẫn vào một dự án, tách lại được |
| Đã đăng nhập thì đọc ở server, mất kết nối thì đọc máy này | Một câu trả lời cho mọi máy; vẫn dùng được khi không có mạng |
| Server mở qua `tailscale serve` | Có sẵn https và danh tính thiết bị, không mở cổng ra internet |
| Vector quét thẳng, không dùng extension | Vài chục nghìn đoạn, mỗi đoạn 384 byte |
| Máy GPU tự gọi tới server để nhận việc | Server không cần GPU, máy GPU không phải mở cổng; máy GPU tắt thì server dùng model nhẹ |
| Embedding là tiến trình con | Binary Go thuần, không CGO; tự tắt sau 30 phút rảnh |

## Package

```text
cmd/kyuc            lệnh, cờ, help
internal/app        ghép các phần cho CLI và MCP
internal/mcpsrv     công cụ MCP
internal/web        API cho trang web, nhúng giao diện đã build
web/                giao diện React, TypeScript
internal/daemon     tiến trình nền và client của nó (unix socket)
internal/source     đọc log của từng agent
internal/ingest     che, cắt, nạp vào DB
internal/redact     che secret
internal/store      SQLite, migration, mọi câu SQL
internal/search     tách câu tìm, xếp hạng
internal/embed      model embedding, model GPU
internal/worker     hàng đợi việc cho máy GPU
internal/meili      chạy Meilisearch cho kyuc find
internal/fetch      tải file, kiểm sha256
internal/accent     khôi phục dấu tiếng Việt
internal/i18n       câu tiếng Việt và tiếng Anh, chọn ngôn ngữ
internal/blame      dòng code → lần agent sinh ra nó
internal/transfer   export, import, đồng bộ ssh
internal/server     server trung tâm: đăng nhập, token, nhận dữ liệu
internal/remote     client của server trung tâm
internal/tailnet    gọi lệnh tailscale
internal/setup      kết nối agent, systemd
internal/update     tải bản mới từ GitHub
```

Ai được import ai: `test/arch/layout_test.go`. SQL chỉ nằm trong `internal/store`; `internal/source`, `internal/setup` không phụ thuộc package nào khác của dự án, trừ `internal/i18n` (mọi package đều dùng được).

## Tiến trình nền

| Việc | Chu kỳ |
|---|---|
| Nạp log mới, nối phiên con | 15 giây, và ngay khi có lệnh đọc |
| Tạo vector còn thiếu | Khi có tin mới; thử lại mỗi phút |
| Nhận việc GPU của máy này và của server trung tâm | Liên tục, khi `"gpu": true` |
| Đẩy phần mới lên server trung tâm | Sau mỗi lần nạp log, khi đã đăng nhập |
| Phục vụ server trung tâm | Khi đã `kyuc server on` |
| Học lại thống kê dấu | Khi số tin tăng 5%, hoặc sau khi xoá, che lại dữ liệu |
| Xoá phiên quá `keep_days` | Mỗi ngày, chỉ khi `keep_days` > 0 |

Không có tiến trình nền thì lệnh vẫn chạy: tự nạp log và tìm theo từ khoá.

## Bảo mật

- Thư mục dữ liệu quyền `0700`, database và socket `0600`.
- Mọi chữ đi qua `redact` trước khi ghi: [feature/ingest.md](feature/ingest.md#che-secret).
- `kyuc sql` và mọi lệnh đọc dùng kết nối chỉ đọc.
- `kyuc web` chỉ đọc, mặc định chỉ mở ở `127.0.0.1`, cần link có khoá: [feature/web.md](feature/web.md#quy-tắc--lưu-ý).
- Server trung tâm chỉ mở trong mạng Tailscale, mọi yêu cầu cần token, database chỉ giữ sha256 của token: [feature/server.md](feature/server.md#quy-tắc--lưu-ý).
- File tải về được kiểm sha256.

Chi tiết từng tính năng: [index.md](index.md).
