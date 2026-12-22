# Quyết định và blame

## Mục tiêu

Biết đã chốt gì, đã loại gì, và dòng code này do yêu cầu nào mà có.

## Phạm vi hiện tại

- `kyuc decide` ghi vấn đề, lựa chọn, lý do, phương án bị loại; `--replaces` thay quyết định cũ.
- `kyuc blame` chỉ ra tin đã viết từng dòng và yêu cầu gốc.
- `wrote:FILE#L10-L20` trong `kyuc search` tìm trong các phiên đã viết những dòng đó.

## Code map

- `internal/app/app.go` — `Decide`: gắn với đoạn chat hiện tại
- `internal/store/decisions.go` — bảng `decisions`
- `internal/blame/blame.go` — `File`: so dòng, đoán theo commit
- `internal/store/read.go` — `EditsOf`, `SessionAt`

## Luồng blame

1. Lấy các dòng agent đã thêm vào file (bảng `edits`), mới nhất trước.
2. Dòng hiện tại trùng nội dung thì trỏ đúng tin đó.
3. Không trùng: lấy commit của dòng, tìm phiên có lệnh commit trong 15 phút trước đó, ghi là đoán.
4. Vẫn không có thì chỉ in commit.

## Quy tắc & lưu ý

- Dòng có dưới 6 chữ hoặc số (như `}`) được gộp vào đoạn phía trên.
- File sửa bằng lệnh shell thay vì công cụ sửa file thì không có trong `edits`, chỉ đoán được theo commit.
- Ghi quyết định bằng CLI ngoài Claude Code có thể chỉ gắn được vào phiên hoặc không gắn; dùng `--ref` để chỉ rõ.
