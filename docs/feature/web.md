# Trang web

## Mục tiêu

Nhìn toàn bộ lịch sử bằng mắt: ngày nào làm gì, giữa 2 commit có những phiên và quyết định nào.

## Phạm vi hiện tại

`kyuc web` in ra một link. Cờ: [cli.md](../cli.md#kyuc-web).

| Trang | Có gì |
|---|---|
| Tổng quan | Số liệu, biểu đồ tin mỗi ngày theo agent, phiên và quyết định gần đây |
| Commit | Tích 2 commit để mở khoảng; "Chi tiết" để xem riêng một commit |
| Giữa 2 commit | Trục thời gian commit, quyết định, phiên, yêu cầu, tự thu gọn lúc nghỉ; file kèm diff; [luật chọn phiên](range.md#quy-tắc--lưu-ý) |
| Phiên chat | Đọc lại cả phiên, ẩn hiện lệnh, mở phiên con |
| Quyết định, tìm kiếm | Như `kyuc decisions`, `kyuc search` |

## Code map

- `cmd/kyuc/web.go` — lệnh, gợi ý khi chạy qua ssh
- `internal/web/server.go` — cổng, khoá, header bảo mật
- `internal/web/api.go` — các đường dẫn `/api/*`
- `internal/web/schema.go` — sinh `web/src/lib/api-types.ts` từ kiểu Go
- `web/src/app/` — khung trang, chọn dự án, điều hướng; `web/src/features/<trang>/` — từng trang
- `web/src/components/ui/` — component [coss ui](https://coss.com/ui) (shadcn trên Base UI); `components/shared/` — phần dùng chung của kyuc
- `internal/app/repo.go`, `internal/store/activity.go` — danh sách commit, diff, số liệu theo ngày

## Sửa giao diện

| Việc | Lệnh |
|---|---|
| Xem ngay khi sửa | `bin/kyuc web`, mở link nó in ra, rồi `KYUC_WEB=<link> make web-dev` |
| Đổi kiểu trả về của API | `make web-types`; chỗ nào của giao diện chưa sửa theo thì typecheck báo lỗi |
| Thêm component | `cd web && npx shadcn@latest add @coss/<tên>` |
| Build vào binary | `make build` |
| Lint, typecheck, build như CI | `scripts/check.sh web` |

## Quy tắc & lưu ý

- Cổng ngẫu nhiên lần đầu, sau đó dùng lại để link không đổi; cổng đang bận thì chọn cổng khác.
- Mặc định chỉ mở ở `127.0.0.1`. `--host` là http không mã hoá, chỉ dùng trong mạng tin được.
- Chỉ nhận GET. Thiếu khoá trả 401; tên miền lạ trả 403 để chặn DNS rebinding.
- Chữ từ lịch sử chat hiện qua React và `react-markdown`, không dùng `dangerouslySetInnerHTML`; ảnh trong chat chỉ hiện tên, không tải.
- CSP cấm script và thẻ style viết thẳng trong trang.
- `go build` khi chưa `make web` vẫn chạy, nhưng `kyuc web` sẽ báo thiếu giao diện.
- Chỉ xem được commit của repo nằm trên máy đang chạy lệnh.
