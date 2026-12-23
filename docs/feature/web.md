# Trang web

## Mục tiêu

Nhìn toàn bộ lịch sử bằng mắt: ngày nào làm gì, giữa 2 commit có những phiên và quyết định nào.

## Phạm vi hiện tại

`kyuc web` in ra một link. Cờ: [cli.md](../cli.md#kyuc-web).

| Trang | Có gì |
|---|---|
| Tổng quan | Số liệu, biểu đồ tin mỗi ngày theo agent, phiên và quyết định gần đây |
| Commit | Chọn "Từ" và "Đến" để mở khoảng; hoặc xem riêng một commit |
| Giữa 2 commit | Trục thời gian commit, quyết định, phiên, yêu cầu; file kèm diff; [luật chọn phiên](range.md#quy-tắc--lưu-ý) |
| Phiên chat | Đọc lại cả phiên, ẩn hiện lệnh, mở phiên con |
| Quyết định, tìm kiếm | Như `kyuc decisions`, `kyuc search` |

## Code map

- `cmd/kyuc/web.go` — lệnh, gợi ý khi chạy qua ssh
- `internal/web/server.go` — cổng, khoá, header bảo mật
- `internal/web/api.go` — các đường dẫn `/api/*`
- `internal/web/static/` — giao diện, không có bước build: `app.js` (điều hướng), `views.js` (từng trang), `charts.js`, `lib.js`
- `internal/app/repo.go`, `internal/store/activity.go` — danh sách commit, diff, số liệu theo ngày

## Quy tắc & lưu ý

- Cổng ngẫu nhiên lần đầu, sau đó dùng lại để link không đổi; cổng đang bận thì chọn cổng khác.
- Mặc định chỉ mở ở `127.0.0.1`. `--host` là http không mã hoá, chỉ dùng trong mạng tin được.
- Chỉ nhận GET. Thiếu khoá trả 401; tên miền lạ trả 403 để chặn DNS rebinding.
- Chữ từ lịch sử chat luôn đưa vào trang dưới dạng text, không ghép HTML.
- Chỉ xem được commit của repo nằm trên máy đang chạy lệnh.
