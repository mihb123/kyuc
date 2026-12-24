# Nạp log của agent

## Mục tiêu

Lưu mọi phiên chat, kể cả phiên cũ, không cần agent làm gì thêm.

## Phạm vi hiện tại

| Agent | Đọc từ |
|---|---|
| Claude Code | `~/.claude/projects/**/*.jsonl` |
| Codex | `~/.codex/sessions`, `~/.codex/archived_sessions` |
| Commit | `git log` của mọi repo có trong kyuc trên máy này: mọi nhánh local, trừ merge commit, tối đa 5.000 commit mới nhất |
| agy | `~/.gemini/{antigravity-cli,antigravity,antigravity-ide}/brain/*/.system_generated/logs/` |

## Code map

- `internal/source/` — `Parser` cho từng agent: `Files`, `Parse` từ vị trí đã đọc
- `internal/ingest/ingest.go` — `Run`: chọn file đổi, che, cắt, ghi; `roots.go`: thư mục → gốc git và remote
- `internal/store/ingest.go` — `Apply` ghi tin, `LinkChildren` nối phiên con
- `internal/redact/redact.go` — `Clean`, `CleanCut`
- `internal/daemon/daemon.go` — quét 15 giây một lần

## Luồng xử lý

1. So kích thước, giờ sửa của file với bảng `files`; chỉ đọc phần mới, mỗi lượt tối đa 32 MB.
2. Đổi thư mục làm việc thành gốc git; worktree tính vào repo gốc.
3. Che secret, rồi cắt: input 4.000 ký tự đầu + 1.000 cuối, output 1.500 + 500. Lời chat giữ nguyên.
4. Ghi tin, dòng code đã thêm, và các đoạn để tìm kiếm trong một transaction.
5. Có tin mới thì nối phiên con trong 6 giờ gần nhất.

`search`, `show`, `sessions`, `tree`, `blame` tự nạp tin mới trước khi trả lời.

Commit của mỗi repo nằm trong một phiên riêng `git:<tên>-<mã>`, tin có `role=commit`, hash ở `output`; chỉ chạy `git log` khi nhánh thay đổi. Phiên này được đẩy, đồng bộ như phiên chat, nhưng không hiện trong `sessions`, `range`, số liệu, và `prune` không xoá. Commit rebase giữ một bản, theo hash mới nhất.

## Che secret

`redact` thay bằng `[REDACTED]`:

- mẫu token quen thuộc (GitHub, GitLab, AWS, Google, Slack, Stripe, JWT, private key…)
- `password=…`, `token: …`, `Authorization`, `curl -u`, mật khẩu trong URL
- giá trị của các khoá nhạy cảm trong `.env*` ở gốc dự án
- regex trong `redact_extra`

Che theo mẫu nên có thể sót. Thêm luật rồi chạy `kyuc redact` để che lại dữ liệu cũ, hoặc xoá phiên bằng `kyuc forget`.

## Quy tắc & lưu ý

- Mỗi tin có khoá riêng trong phiên nên nạp lại không trùng.
- Không ghi gì vào thư mục log của agent.
- `role=user` chỉ dành cho người thật; tin trong phiên con là `agent`.
- Claude và Codex ghi sẵn phiên cha. agy, `codex exec`, `claude -p` do agent khác gọi thì suy ra từ lệnh gọi trùng thời điểm, nên có thể nối thiếu.
- `/tmp` và thư mục trong `ignore` không được lưu.
