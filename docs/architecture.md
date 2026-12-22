# Kiến trúc

```mermaid
flowchart LR
  A["log Claude, Codex, agy"] -->|"đọc phần mới, 15 giây/lần"| P["source: phân tích"]
  P --> R["redact: che secret"]
  R --> D[("kyuc.db: SQLite + FTS5")]
  D --> E["embed: llama-server, EmbeddingGemma 2"]
  E -->|"vector int8"| D
  C["CLI"] --> S["search, show, blame, decide"]
  M["MCP cho agent"] --> S
  S --> D
  D <-->|"kyuc sync qua ssh"| K["kyuc máy khác"]
```

## Quyết định chính

| Chọn | Vì sao |
|---|---|
| Đọc file log, không dùng hook | Không làm chậm hay chặn agent; nạp được cả lịch sử cũ; Codex không phải duyệt hook. `search`, `show`, `blame` tự nạp tin mới trước khi trả lời |
| Một DB chung cho cả máy | Tìm được xuyên dự án; dự án là bộ lọc |
| Dự án = `host:đường/dẫn gốc git` | Thư mục con và git worktree tính vào repo gốc. Gộp = trỏ nhiều đường dẫn vào một dự án, tách lại được |
| Vector quét thẳng, không dùng extension | Vài chục nghìn đoạn, mỗi đoạn 768 byte |
| Embedding là tiến trình con | Binary Go thuần, không CGO; tự tắt sau 5 phút rảnh |

## Quy tắc cần giữ

- **Nạp lại không trùng:** mỗi tin có khoá riêng theo phiên (`UNIQUE(session_id, key)`), vị trí đã đọc lưu trong `files`.
- **Che trước khi ghi:** theo mẫu token, cặp `password=…`, và giá trị secret trong `.env*` của dự án.
- **Phiên con:** Claude và Codex ghi sẵn phiên cha. agy hoặc `codex exec` do agent khác gọi thì suy ra từ lệnh gọi trùng thời điểm (`LinkChildren`).
- **`role`:** `user` là người thật; tin do agent khác gửi là `agent`.
- **Blame:** so dòng hiện tại với dòng agent đã ghi. Không khớp thì đoán theo phiên có lệnh commit sát giờ commit, và ghi rõ là đoán.
- **Sync:** so số tin từng phiên hai bên, chỉ gửi phiên thiếu. Dự án, quyết định: bản sửa sau thắng. Xoá ở một máy không lan sang máy kia, nhưng không bị nạp lại.
