# Trang web

## Mục tiêu

Nhìn toàn bộ lịch sử bằng mắt: ngày nào làm gì, giữa 2 commit có những phiên và quyết định nào.

## Phạm vi hiện tại

`kyuc web` in ra một link. Cờ: [cli.md](../cli.md#kyuc-web). Đã đăng nhập thì xem dữ liệu của mọi máy; trang ở [server](server.md) giống vậy, thêm đăng nhập và trang Thiết bị.

| Trang | Có gì |
|---|---|
| Mọi trang | Thanh bên: chọn dự án, phiên gần đây, ngôn ngữ, giao diện sáng/tối. `Ctrl K`: tới phiên, trang, dự án hoặc tìm cả lịch sử |
| Tổng quan | Số liệu, biểu đồ tin mỗi ngày theo agent, phiên, dự án và quyết định gần đây |
| Commit | Chọn 2 commit để mở khoảng; bấm tên để xem riêng một commit |
| Giữa 2 commit | Tab Diễn biến (trục thời gian; yêu cầu, commit, quyết định xếp theo giờ), File đổi kèm diff, Phiên chat; [luật chọn phiên](range.md#quy-tắc--lưu-ý) |
| Phiên chat | Danh sách theo ngày, lọc theo agent và tên. Trong phiên: mục lục yêu cầu, ẩn hiện lệnh, mở phiên con |
| Quyết định | Như `kyuc decisions`, xếp theo ngày |
| Tìm kiếm | Như `kyuc search`, tô từ khớp, lọc theo người nói |

## Code map

- `cmd/kyuc/web.go` — lệnh, gợi ý khi chạy qua ssh
- `internal/web/server.go` — cổng, khoá, header bảo mật
- `internal/web/api.go` — các đường dẫn `/api/*`
- `internal/app/title.go` — tên hiển thị cho phiên không có tiêu đề
- `internal/web/schema.go` — sinh `web/src/lib/api-types.ts` từ kiểu Go
- `web/src/index.css` — màu, font, thanh cuộn
- `web/src/app/` — khung trang, chọn dự án, điều hướng, `Ctrl K` (`palette.tsx`); `web/src/features/<trang>/` — từng trang
- `web/src/components/ui/` — component [coss ui](https://coss.com/ui) (shadcn trên Base UI); `components/shared/` — phần dùng chung của kyuc
- `web/src/locales/` — chữ trên trang, [hai thứ tiếng](i18n.md)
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
- Phiên không có tiêu đề (mọi phiên Codex, agy) hiện bằng câu yêu cầu đầu tiên; lọc theo tên cũng tìm trong câu này. Dữ liệu đã lưu không đổi.
- Giao diện theo style [Linear](https://www.shadcn.io/design/linear); bản sáng tự suy ra vì style gốc chỉ có bản tối. Màu chỉ lấy từ token trong `index.css`. Font phải có bộ ký tự tiếng Việt.
- CSP cấm script và thẻ style viết thẳng trong trang. CSS mà Base UI tự chèn (như `.base-ui-disable-scrollbar`) phải có sẵn trong `index.css`, nếu không sẽ hiện thanh cuộn thô.
- `go build` khi chưa `make web` vẫn chạy, nhưng `kyuc web` sẽ báo thiếu giao diện.
- Commit và diff chỉ xem được bằng `kyuc web` ở máy có repo.
