# Tìm kiếm

## Mục tiêu

Hỏi bằng tiếng Việt hoặc tiếng Anh tự nhiên, ra đúng đoạn chat hoặc quyết định, kể cả khi dùng từ khác lúc chat.

## Phạm vi hiện tại

- Từ khoá và ngữ nghĩa, cho cả câu có dấu lẫn không dấu.
- Bộ lọc trong câu tìm (`agent:`, `title:`, `wrote:`…): xem [cli.md](../cli.md#kyuc-search).
- `kyuc ask`: gửi các đoạn tìm được cho `ask_command`, trả lời kèm ref.

## Code map

- `internal/search/query.go` — `Parse`: tách bộ lọc, cụm loại trừ
- `internal/app/scope.go`, `period.go` — đổi bộ lọc và thời gian thành `store.Filter`
- `internal/store/search.go` — `Filter`, `MatchText`, `EachVector`, `Latest`
- `internal/search/search.go` — `Run`: trộn hai cách tìm, bỏ trùng
- `internal/embed/` — chạy model, tạo vector
- `internal/accent/`, `internal/store/accent.go` — khôi phục dấu
- `internal/app/ask.go` — `Ask`

## Luồng xử lý

1. Tách bộ lọc; không có từ nào thì trả tin mới nhất khớp bộ lọc.
2. Từ khoá: lấy 200 đoạn theo BM25 trên hai cột `raw` (có dấu) và `folded` (bỏ dấu).
3. Song song, nếu không có `"cụm"`: câu không dấu được khôi phục dấu, rồi lấy 200 đoạn gần nghĩa nhất, tương đồng từ 0,30.
4. Trộn theo thứ hạng (RRF, k = 20); quyết định còn hiệu lực nhân 1,3.
5. Bỏ đoạn trùng, cắt trích đoạn 320 ký tự.

Câu sau bước 3 vẫn không có dấu tiếng Việt, ví dụ câu tiếng Anh, thì xếp theo từ khoá; đoạn chỉ gần nghĩa nối vào sau.

## Ngữ nghĩa

Model [Bekko a25m](https://huggingface.co/hotchpotch/bekko-embedding-v1-a25m-GGUF) (giấy phép MIT, bản Q8, 137 MB) qua `llama-server`, tiến trình con của `kyuc serve`, tự tắt sau 30 phút rảnh. Chạy trên Linux amd64 và arm64, vector hai bên khớp nhau (cosine 0,9999). Cả hai file tải về được ghim phiên bản và sha256; model chỉ là dữ liệu, không kèm code. Mỗi đoạn từ 40 ký tự có một vector int8 384 chiều.

- Vector tạo ở nền bằng 2 luồng CPU (`threads`), nhường khi có câu hỏi.
- Dưới 80% số đoạn có vector thì xếp theo từ khoá, đoạn gần nghĩa chỉ nối vào cuối.
- Đổi model trong code (`embed.Model`) thì mọi vector tự tạo lại.
- Tắt bằng `"embedding": false`.

**Khôi phục dấu:** model gần như không hiểu tiếng Việt không dấu. `kyuc` đếm từ và cặp từ trong chính lịch sử chat, rồi chọn chuỗi có dấu hợp lý nhất cho câu hỏi. Bản có dấu chỉ dùng để tìm theo nghĩa, từ khoá vẫn dùng câu gốc.

## Quy tắc & lưu ý

- Đổi cách xếp hạng hoặc model: đo trước và sau, ghi vào [research](../research/embedding-tieng-viet.md).
- Phiên đã lưu trữ bị ẩn, trừ khi có `is:archived`.
