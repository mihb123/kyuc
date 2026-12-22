# Tìm kiếm

## Mục tiêu

Hỏi bằng tiếng Việt tự nhiên, ra đúng đoạn chat hoặc quyết định, kể cả khi dùng từ khác lúc chat.

## Phạm vi hiện tại

- Từ khoá: có dấu và không dấu. Ngữ nghĩa: chỉ khi câu tìm có dấu.
- Bộ lọc trong câu tìm (`agent:`, `title:`, `wrote:`…): xem [cli.md](../cli.md#kyuc-search).
- `kyuc ask`: gửi các đoạn tìm được cho `ask_command`, trả lời kèm ref.

## Code map

- `internal/search/query.go` — `Parse`: tách bộ lọc, cụm loại trừ
- `internal/app/scope.go`, `period.go` — đổi bộ lọc và thời gian thành `store.Filter`
- `internal/store/search.go` — `Filter`, `MatchText`, `EachVector`, `Latest`
- `internal/search/search.go` — `Run`: trộn hai cách tìm, bỏ trùng
- `internal/embed/` — tạo vector
- `internal/app/ask.go` — `Ask`

## Luồng xử lý

1. Tách bộ lọc; không có từ nào thì trả tin mới nhất khớp bộ lọc.
2. Từ khoá: lấy 200 đoạn theo BM25 trên hai cột `raw` (có dấu) và `folded` (bỏ dấu).
3. Có dấu và không có `"cụm"`: thêm 200 đoạn gần nghĩa nhất, tương đồng từ 0,70.
4. Trộn theo thứ hạng (RRF, k = 20); quyết định còn hiệu lực nhân 1,3.
5. Bỏ đoạn trùng, cắt trích đoạn 320 ký tự.

## Ngữ nghĩa

EmbeddingGemma 2 Q8 qua `llama-server` chạy như tiến trình con của `kyuc serve`, tự tắt sau 5 phút rảnh. Mỗi đoạn từ 40 ký tự có một vector int8 768 chiều. Vector tạo ở nền và nhường khi có câu hỏi. Tắt bằng `"embedding": false`, khi đó chỉ tìm theo từ khoá.

## Quy tắc & lưu ý

- Đổi cách xếp hạng hoặc model: đo trước và sau, ghi vào [research](../research/embedding-tieng-viet.md).
- Câu không dấu không dùng vector vì model gần như không hiểu; đo thấy kéo kết quả xuống.
- Phiên đã lưu trữ bị ẩn, trừ khi có `is:archived`.
