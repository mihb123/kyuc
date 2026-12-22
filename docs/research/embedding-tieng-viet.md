# Chọn embedding cho tiếng Việt (23/12/2026)

Đo trên lịch sử chat thật: 40 câu hỏi diễn đạt khác câu gốc (20 có dấu, 20 không dấu), mỗi câu một đoạn đích. Máy i5-9500T, chỉ CPU. Mẫu nhỏ: chênh một câu là 0,05 ở cột có dấu/không dấu.

**So model (540 đoạn):**

| | R@5 có dấu | R@5 không dấu | Tốc độ | RAM |
|---|---|---|---|---|
| FTS5 bỏ dấu | 0,65 | **0,90** | | |
| EmbeddingGemma 2 Q8 | **0,70** | 0,10 | ~1.500 ký tự/s | 0,64 GB |
| Qwen3-Embedding 0.6B Q8 | 0,65–0,70 | 0,20–0,40 | ~660 ký tự/s | 1,2 GB |
| multilingual-e5-small GGUF | hỏng bộ tách từ hoặc không nạp được | | | |

**Cách kết hợp (1.540 đoạn, EmbeddingGemma 2):**

| | R@1 | R@5 | MRR | R@5 có dấu |
|---|---|---|---|---|
| Chỉ FTS (cột có dấu + bỏ dấu) | 0,30 | 0,68 | 0,466 | 0,55 |
| Chỉ vector | 0,17 | 0,33 | 0,245 | 0,55 |
| **RRF k=20, vector chỉ dùng khi câu có dấu** | **0,42** | **0,72** | **0,561** | **0,65** |
| RRF k=60, vector dùng cho mọi câu | 0,28 | 0,50 | 0,407 | 0,65 |

Đã thử, không tốt hơn: cụm 2 âm tiết, bỏ từ đệm, lượt tìm riêng cho từ hiếm. Sàn tương đồng 0,70 không đổi điểm, giữ để chặn nhiễu khi vector chưa tạo đủ.
