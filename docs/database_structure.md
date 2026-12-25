# Database

`~/.local/share/kyuc/kyuc.db`, SQLite WAL. Schema gốc: `internal/store/migrations/`. `kyuc sql` mở chỉ đọc. Thời gian là mili giây Unix.

| Migration | Nội dung |
|---|---|
| `00001_init.sql` | Toàn bộ bảng, view |
| `00002_archived.sql` | `sessions.archived` |
| `00003_accents.sql` | `accent_words`, `accent_pairs` |
| `00004_shell_edits.sql` | Xoá `files` để đọc lại log một lần, lấy lệnh shell có ghi file |
| `00005_tokens.sql` | `tokens` |
| `00006_find_queue.sql` | `find_queue` và trigger; bỏ khỏi tìm kiếm các câu từ chối tool bị lưu nhầm là lời người dùng |

Đổi schema: thêm file `0000N_*.sql` mới; `PRAGMA user_version` giữ số đã chạy.

| Bảng / view | Nội dung |
|---|---|
| `v_messages` | View để tra: project, session, n, role, text, tool, input, output, at |
| `v_decisions` | View quyết định kèm tên dự án |
| `projects`, `project_paths` | Dự án và các `(host, path)` thuộc về nó |
| `project_rules` | Luật tên thư mục → tên dự án; `project` rỗng là luật đã bỏ |
| `sessions` | Phiên; `child`, `parent_uid`, `parent_key` trỏ về lệnh gọi ở phiên cha; `archived` = 1 là ẩn khỏi tìm kiếm |
| `messages` | Tin và lệnh tool; `n` là số trong ref `claude:…#n`. Input cắt ở 5.000 ký tự, output ở 2.000 |
| `edits` | Các dòng agent đã thêm vào từng file, dùng cho `blame`; `path` rỗng là nguyên lệnh shell có ghi file |
| `decisions` | Quyết định; `replaced_by` khác rỗng là đã bị thay |
| `chunks`, `chunks_fts` | Đoạn ≤ 1.200 byte để tìm; `raw` có dấu, `folded` bỏ dấu; `vec` là vector int8 384 chiều, `fine` là vector 1024 chiều của model GPU, rỗng là chưa tạo |
| `files` | Vị trí đã đọc của từng file log |
| `find_queue` | Đoạn chờ nạp sang Meilisearch |
| `deleted_sessions` | Phiên và quyết định đã xoá, không nạp lại |
| `tokens` | Token của [server trung tâm](feature/server.md), chỉ giữ sha256; `kind` là `device` hoặc `browser`; `parent` là token đã mở phiên trình duyệt |
| `accent_words`, `accent_pairs` | Số lần gặp mỗi từ và cặp từ, dùng để khôi phục dấu; xoá sạch rồi học lại khi có phiên bị xoá |
| `meta` | Cờ nội bộ, tên model đang dùng |

Hàm thêm: `fold(x)` bỏ dấu và viết thường.

```bash
kyuc sql "select at, project, substr(text,1,80) from v_messages where role='user' and text like '%hoá đơn%' order by at desc limit 20"
```
