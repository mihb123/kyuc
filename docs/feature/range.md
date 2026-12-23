# Mọi thứ giữa 2 commit

## Mục tiêu

Một lệnh trả lời: từ commit A đến commit B đã đổi gì, vì sao, ai yêu cầu, agent nào làm.

## Phạm vi hiện tại

`kyuc range A..B` in commit, file, quyết định, phiên chat. `--format prose` thêm lời người dùng và agent; `--format full` thêm lệnh, output và diff. `--role user` hoặc `--role agent` chỉ in commit và lời của bên đó. Cờ: [cli.md](../cli.md#kyuc-range).

## Code map

- `internal/app/range.go` — `Range`: đọc git, chọn tin, nối commit với phiên
- `internal/app/range_text.go` — `RangeText`
- `internal/store/range.go` — `SessionsBetween`: chọn phiên

## Quy tắc & lưu ý

- Khoảng thời gian: từ giờ viết (author) của A, hoặc của điểm rẽ nhánh nếu sớm hơn, đến giờ vào nhánh (committer) của commit cuối. Rebase giữ giờ viết nên không làm mất phiên.
- Phiên được lấy: phiên của dự án và phiên con; phiên ở dự án khác có sửa file hoặc chạy lệnh commit trong repo này (phiên con của chúng chỉ đếm). Bỏ qua phiên đã lưu trữ.
- Phiên bắt đầu trước A thì in kèm yêu cầu gần nhất trước đó.
- Commit nối với lệnh `git commit` hoặc `ship.sh pr` đang chạy đúng lúc đó; không thấy tiêu đề commit trong lệnh thì ghi là đoán.
- File sửa bằng lệnh shell không có ở dòng `sửa:`, chỉ có ở mục file đã đổi.
