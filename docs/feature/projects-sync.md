# Dự án, đồng bộ, vòng đời dữ liệu

## Mục tiêu

Giữ chat theo dự án, gộp được dự án nằm ở nhiều nơi, và tự quyết định giữ bao lâu.

## Phạm vi hiện tại

- Dự án = `host:đường/dẫn gốc git`. Gộp nhiều đường dẫn, nhiều máy; tách lại được.
- Gom mọi máy về một chỗ: [server trung tâm](server.md).
- `kyuc sync <ssh-host>` hai chiều, hoặc `export` / `import` bằng file.
- Mặc định giữ mãi. Giới hạn bằng `keep_days`, `archive`, `forget`, `prune`.

## Code map

- `internal/store/projects.go` — gộp, tách, đổi tên; `MergeSameName`
- `internal/store/transfer.go` — `Manifest`, `Export`, `Import`
- `internal/transfer/ssh.go` — `Sync`, `Push` qua ssh
- `internal/store/read.go` — `SetArchived`, `DeleteSession`, `Prune`

## Luồng đồng bộ

1. Chạy `kyuc manifest` ở máy kia: mã phiên và số tin.
2. Kéo phiên còn thiếu hoặc ít tin hơn qua `kyuc export --stdin`.
3. Đẩy phần máy kia thiếu qua `kyuc import -`.

## Quy tắc & lưu ý

- Tên, cách gộp dự án và quyết định: bản sửa sau thắng.
- Xoá ở một máy không lan sang máy kia và không bị nạp lại (`deleted_sessions`). Lưu trữ cũng chỉ ở máy này.
- Dự án mới trùng tên với dự án có sẵn thì được gộp khi đẩy lên server; khác git remote thì không gộp, chỉ báo. Dự án đã tách (`split`) thì đổi tên.
- Hai máy trùng hostname thì đặt `host` khác nhau trong cấu hình.
- `forget`, `prune` chỉ xem trước nếu thiếu `--force`; `keep_days` xoá tự động mỗi ngày.

## Còn để lại

- Chưa thử `sync` với hai máy thật, mới thử với hai máy giả lập.
