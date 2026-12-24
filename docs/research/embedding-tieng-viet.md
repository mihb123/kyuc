# Chọn embedding cho tiếng Việt (23/12/2026)

Đo trên lịch sử chat thật, máy i5-9500T chỉ dùng CPU. Mỗi câu hỏi diễn đạt khác câu gốc và có một đoạn đích. Mẫu nhỏ: chênh một câu là khoảng 0,03 ở từng nhóm. MRR càng cao càng tốt, 1 là luôn đứng đầu.

## Lần 4: model GPU và câu tiếng Anh (25/12/2026)

2.043 phiên, 32.218 đoạn có vector. 70 đoạn đích, mỗi đoạn hỏi bằng 3 cách: tiếng Việt có dấu, không dấu, tiếng Anh. Câu do một model chạy trên máy viết, tìm trong mọi dự án bằng lệnh `kyuc search` thật.

| MRR (R@1 / R@5) | Có dấu | Không dấu | Tiếng Anh |
|---|---|---|---|
| Trước (v0.15.0) | 0,631 (0,51 / 0,79) | 0,648 (0,56 / 0,77) | 0,429 (0,33 / 0,59) |
| Model nhẹ, sửa cách xếp câu tiếng Anh | 0,631 (0,51 / 0,79) | 0,648 (0,56 / 0,77) | 0,496 (0,39 / 0,70) |
| **Có máy GPU** | **0,775 (0,70 / 0,89)** | **0,735 (0,64 / 0,87)** | **0,757 (0,66 / 0,87)** |

- **Ưu tiên người nói:** trọng số 3 giữ lời agent trong 5 kết quả đầu ở 52% trên 46 câu agent từng tìm thật (trước: 58%). Trọng số 1,2 cho 70%, đổi lại MRR không dấu 0,790. Trọng số này chọn trên chính 70 đoạn đích ở trên; các hệ số khác chỉnh trên bộ câu riêng.
- **Thời gian:** 1,2–1,3 giây mỗi câu trên Quadro RTX 8000 lúc GPU còn chạy một model khác; model nhẹ 0,6 giây.
- **So model** trên 8.146 đoạn, chỉ tính vector, MRR có dấu / tiếng Anh: Nemotron-3.5-Embed-8B 0,812 / 0,822; bản 1B 0,741 / 0,733. Cắt 8B còn 1024 chiều int8: 0,795 / 0,799; còn 512 chiều thì tụt rõ (0,749 có dấu).
- **Xếp hạng lại** 60 câu mỗi loại, MRR có dấu / tiếng Anh: bản 1B 0,843 / 0,826; bản 8B 0,850 / 0,848 nhưng mất khoảng 3 giây mỗi câu, nên loại.
- **Đã loại:** thêm tiêu đề phiên và yêu cầu trước đó vào đoạn khi xếp hạng: MRR có dấu tụt từ 0,839 xuống 0,778.

## Lần 3: ưu tiên lời người dùng, thêm commit (25/12/2026)

68 câu viết trước khi xem kết quả, tìm trong từng dự án, trên khoảng 23.000 đoạn có vector gồm 11.000 commit. Đích là 26 lời người dùng, 14 lời agent, 8 quyết định, 20 commit.

| MRR (R@5) | Lời người dùng | Quyết định | Commit | Lời agent | Tất cả |
|---|---|---|---|---|---|
| Trước | 0,614 (0,85) | 0,893 (0,88) | 0 (0) | 0,712 (0,71) | 0,486 (0,57) |
| **`kyuc search`** | **0,781 (0,88)** | 0,875 (1,00) | **0,817 (0,95)** | 0,350 (0,64) | **0,714 (0,87)** |
| `kyuc find` | 0,445 (0,50) | 0,656 (0,75) | 0,654 (0,85) | 0,330 (0,57) | 0,508 (0,65) |

Với 81 câu agent từng tìm thật, tỉ lệ lời agent trong 5 kết quả đầu giảm từ 74% xuống 32% (`find`: 53%).

- **Đánh đổi:** câu mà đáp án nằm trong lời agent tụt từ hạng 1 xuống khoảng hạng 3, vẫn thường nằm trong 5 kết quả đầu. Cần đúng loại đó thì lọc `role:assistant`.
- Hai nửa bộ câu cho cùng xu hướng. Nhóm quyết định chỉ 8 câu nên chênh 0,02 là nhiễu.
- **Đã loại:** xếp hạng riêng từng nhóm rồi trộn: lời agent tụt mạnh hơn (MRR 0,16–0,33) mà lời người dùng không hơn. Trọng số commit 1,6: lấn cả quyết định (0,677).
- `kyuc find` kém ở câu diễn đạt khác từ gốc là đúng thiết kế: nó chỉ khớp từ. Bù lại giữa 22–29 ms, p95 45–56 ms, so với khoảng 200 ms của `search` trước khi sửa.

## Lần 2: nhẹ hơn, nhanh hơn, hiểu câu không dấu

62 câu (30 có dấu, 32 không dấu), 1.263 đoạn, trộn với từ khoá:

| | MRR | R@1 | R@5 | MRR có dấu | MRR không dấu |
|---|---|---|---|---|---|
| Chỉ từ khoá | 0,498 | 0,37 | 0,61 | 0,466 | 0,527 |
| Trước đây: EmbeddingGemma 2, bỏ qua câu không dấu | 0,561 | 0,42 | 0,71 | 0,598 | 0,527 |
| Bekko a8m + khôi phục dấu | 0,572 | 0,50 | 0,68 | 0,528 | 0,612 |
| **Bekko a25m + khôi phục dấu** | **0,604** | **0,50** | **0,74** | **0,575** | **0,631** |
| EmbeddingGemma 2 + khôi phục dấu | 0,640 | 0,53 | 0,77 | 0,598 | 0,679 |

| Model (Q8, llama.cpp b13630) | File | RAM riêng | RAM kể cả file ánh xạ | Tạo vector, 3 luồng | Truy vấn | Khởi động |
|---|---|---|---|---|---|---|
| EmbeddingGemma 2 | 310 MB | 147–260 MB | 446–560 MB | ~1.500 ký tự/s | 58–62 ms | 1,3–1,7 s |
| **Bekko a25m** | 137 MB | 52–101 MB | 196–245 MB | ~5.000 ký tự/s | 11 ms | 0,8 s |
| Bekko a8m | 119 MB | 51–109 MB | 178–236 MB | ~16.000 ký tự/s | 4–5 ms | 0,8 s |

**Trên toàn bộ lịch sử** (15.800 đoạn, chạy `kyuc search --all` thật, khó hơn vì nhiều đoạn gần giống nhau):

| | MRR | R@1 | R@5 | R@10 | Thời gian giữa | p95 |
|---|---|---|---|---|---|---|
| Chỉ từ khoá | 0,271 | 0,19 | 0,35 | 0,42 | 150 ms | 190 ms |
| **Bản hiện tại** | **0,346** | **0,26** | **0,42** | **0,56** | 222 ms | 262 ms |

Model đang tắt thì lần tìm đầu mất 0,85–0,87 giây. Đang tạo vector ở nền: giữa 211 ms, chậm nhất 0,96 giây.

- **Chọn a25m:** điểm chung cao hơn bản cũ, tốn khoảng một phần ba. Riêng câu có dấu thấp hơn chút (0,575 so với 0,598), bù lại câu không dấu cao hơn nhiều. EmbeddingGemma + khôi phục dấu chính xác nhất nhưng tạo vector chậm hơn 3 lần, RAM riêng gấp 2–3 lần.
- **Khôi phục dấu** đúng 336/357 âm tiết, là phần tăng điểm nhiều nhất. Không có nó, mọi model đều gần 0 với câu không dấu.
- **Đã loại:** Bekko static (chỉ tra bảng, rất nhẹ, nhưng bỏ dấu nên thua cả từ khoá); Granite 97M (kém a8m, chậm hơn 3 lần); EmbeddingGemma Q4 (RAM và tốc độ không giảm); các model PhoBERT (cần tách từ trước, nặng ~540 MB).
- Đổi k của RRF (5–40) hay trọng số vector (0,7–2) trên toàn bộ lịch sử chỉ chênh trong mức nhiễu, giữ k = 20, trọng số 1.
- Sàn tương đồng: 0,30 không đổi điểm, từ 0,35 bắt đầu giảm.

## Lần 1

40 câu, 1.540 đoạn, EmbeddingGemma 2:

| | R@1 | R@5 | MRR |
|---|---|---|---|
| Chỉ từ khoá | 0,30 | 0,68 | 0,466 |
| Chỉ vector | 0,17 | 0,33 | 0,245 |
| Trộn RRF k = 20 | 0,42 | 0,72 | 0,561 |
| Trộn RRF k = 60 | 0,28 | 0,50 | 0,407 |

Không tốt hơn: cụm 2 âm tiết, bỏ từ đệm, lượt tìm riêng cho từ hiếm. Qwen3-Embedding 0.6B ngang EmbeddingGemma 2 nhưng gấp đôi RAM.
