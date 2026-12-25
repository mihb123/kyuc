# Tìm kiếm

## Mục tiêu

Hỏi bằng tiếng Việt hoặc tiếng Anh tự nhiên, ra đúng đoạn chat hoặc quyết định, kể cả khi dùng từ khác lúc chat.

## Phạm vi hiện tại

| Lệnh, MCP | Dùng khi | Cách tìm |
|---|---|---|
| `kyuc search`, `kyuc_search` | Hỏi theo ý | Từ khoá (FTS5) trộn với ngữ nghĩa |
| `kyuc find`, `kyuc_find` | Biết đúng từ: tên, mã, file, thông báo lỗi | Từ khoá bằng Meilisearch, chịu được gõ sai và thiếu dấu |

- Cả hai mặc định chỉ tìm trong dự án của thư mục hiện tại; `--project` nhận tên, thư mục con hoặc worktree; `--all` là mọi dự án. Thư mục chưa thuộc dự án nào thì tìm mọi dự án và báo rõ.
- Tìm trong lời chat, commit message và quyết định; lệnh tool chỉ khi có `role:tool`.
- Bộ lọc trong câu tìm (`agent:`, `title:`, `wrote:`…): xem [cli.md](../cli.md#kyuc-search).
- `kyuc ask`: gửi các đoạn tìm được cho `ask_command`, trả lời kèm ref.

## Code map

- `internal/search/query.go` — `Parse`: tách bộ lọc, cụm loại trừ
- `internal/app/scope.go`, `period.go` — đổi bộ lọc và thời gian thành `store.Filter`
- `internal/store/search.go` — `Filter`, `MatchText`, `EachVector`, `Latest`
- `internal/search/search.go` — `Run`: trộn hai cách tìm, xếp hạng lại bằng GPU (`rerank`), bỏ trùng
- `internal/search/quick.go` — `Quick`: tìm qua Meilisearch, lỗi thì dùng SQLite
- `internal/meili/` — tải, chạy Meilisearch; `internal/daemon/find.go`, `internal/store/find.go` — nạp chỉ mục
- `internal/source/git.go` — đọc commit
- `internal/embed/` — chạy model nhẹ, tạo vector; `gpu.go` — model GPU
- `internal/worker/` — hàng đợi việc cho máy GPU; `internal/daemon/gpu.go` — nối vào tiến trình nền
- `internal/textx/vietnamese.go` — nhận ra tiếng Việt không dấu
- `internal/accent/`, `internal/store/accent.go` — khôi phục dấu
- `internal/app/ask.go` — `Ask`

## Luồng xử lý

1. Tách bộ lọc; không có từ nào thì trả tin mới nhất khớp bộ lọc.
2. Từ khoá: lấy 200 đoạn theo BM25 trên hai cột `raw` (có dấu) và `folded` (bỏ dấu).
3. Song song: câu tiếng Việt không dấu được khôi phục dấu, rồi lấy 200 đoạn gần nghĩa nhất. Có `"cụm"` thì chỉ giữ đoạn chứa đúng cụm đó; câu chỉ gồm cụm trong ngoặc kép thì bỏ bước này.
4. Trộn theo thứ hạng (RRF, k = 20), rồi nhân trọng số theo người nói.
5. Có máy GPU: xếp lại 16 đoạn gần nghĩa nhất và 10 đoạn khớp từ khoá nhất theo điểm của model xếp hạng, độ gần nghĩa và người nói.
6. Bỏ đoạn trùng, cắt trích đoạn 320 ký tự.

## Ưu tiên theo người nói

| Quyết định còn hiệu lực | Lời bạn | Commit | Lời agent | Agent giao việc cho agent |
|---|---|---|---|---|
| 2 | 1,6 | 1,3 | 1 | 0,8 |

Dùng chung cho `search` và `find` (`weights` trong `search.go`). Kết quả commit dẫn tới đoạn chat đã tạo ra nó nếu tìm thấy.

## Tìm nhanh bằng Meilisearch

[Meilisearch](https://github.com/meilisearch/meilisearch) 1.60.2 (bản Community, giấy phép MIT, 356 MB) là tiến trình con của `kyuc serve`, chỉ mở ở `127.0.0.1` với khoá ngẫu nhiên mỗi lần chạy, không gửi thống kê. `kyuc install` và `kyuc model pull` tải về, kiểm sha256.

- Trigger ghi mọi đoạn thêm, xoá, đổi vai vào `find_queue`; tiến trình nền nạp sang Meilisearch, tin mới có mặt sau khoảng 15 giây. Lệnh tool không nạp.
- Kết quả luôn được lọc lại và lấy nội dung từ SQLite, nên phiên đã xoá hoặc lưu trữ không hiện ra.
- Chỉ mục khoảng 0,3 GB cho 35.000 đoạn, dựng lại từ đầu dưới 1 phút; RAM 0,4 GB lúc nạp. Xoá thư mục `~/.local/share/kyuc/meili/data-*` khi service đang tắt thì lần chạy sau tự dựng lại.
- Chưa cài, đang tắt (`"meilisearch": false`) hoặc service không chạy thì `find` dùng SQLite và báo lý do.

## Ngữ nghĩa

Model [Bekko a25m](https://huggingface.co/hotchpotch/bekko-embedding-v1-a25m-GGUF) (giấy phép MIT, bản Q8, 137 MB) qua `llama-server`, tiến trình con của `kyuc serve`, tự tắt sau 30 phút rảnh. Chạy trên Linux amd64 và arm64, vector hai bên khớp nhau (cosine 0,9999). Cả hai file tải về được ghim phiên bản và sha256; model chỉ là dữ liệu, không kèm code. Mỗi đoạn từ 40 ký tự có một vector int8 384 chiều.

- Vector tạo ở nền bằng 2 luồng CPU (`threads`), nhường khi có câu hỏi.
- Dưới 80% số đoạn có vector thì xếp theo từ khoá, đoạn gần nghĩa chỉ nối vào cuối.
- Đổi model trong code (`embed.Model`) thì mọi vector tự tạo lại.
- Tắt bằng `"embedding": false`.

**Khôi phục dấu:** model gần như không hiểu tiếng Việt không dấu. `kyuc` đếm từ và cặp từ trong chính lịch sử chat, rồi chọn chuỗi có dấu hợp lý nhất cho câu hỏi. Bản có dấu chỉ dùng để tìm theo nghĩa, từ khoá vẫn dùng câu gốc.

## Model GPU

Tuỳ chọn, bật bằng `kyuc model gpu on` trên máy Linux amd64 có GPU NVIDIA. Kết quả đúng hơn hẳn, nhất là câu tiếng Anh: [số đo](../research/embedding-tieng-viet.md).

| Việc | Model | Tải về |
|---|---|---|
| Vector (int8, 1024 chiều đầu) | Nemotron-3.5-Embed-8B, Q8 | 8,5 GB |
| Xếp hạng lại | Nemotron-3.5-Rerank-1B, f16 | 2,3 GB |
| Chạy model | llama.cpp bản CUDA 12.8 | 0,85 GB |

- Máy GPU tự gọi ra để nhận việc: của chính nó và của server trung tâm nếu đã `kyuc login`. Không mở cổng nào.
- Vector lớn nằm ở cột `fine`, cạnh vector nhẹ ở cột `vec`. Đủ 80% mới dùng; chưa đủ, hoặc máy GPU không trả lời trong 12 giây, thì dùng model nhẹ.
- Chọn GPU còn trống nhiều bộ nhớ nhất; nhả bộ nhớ sau 30 phút rảnh. Service cần thêm khoảng 2–3 GB RAM, nên giới hạn RAM mềm được nâng từ 1,2 lên 6 GB khi bật. Câu tìm đầu tiên sau khi nhả mất khoảng 7 giây để nạp lại.
- Giấy phép hai model: OpenMDW-1.1.

## Quy tắc & lưu ý

- Đổi cách xếp hạng hoặc model: đo trước và sau, ghi vào [research](../research/embedding-tieng-viet.md).
- Phiên đã lưu trữ bị ẩn, trừ khi có `is:archived`.
