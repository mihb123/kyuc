# Database

`~/.local/share/kyuc/kyuc.db`, SQLite WAL. Schema gốc: `internal/store/migrations/`. `kyuc sql` mở chỉ đọc. Thời gian là mili giây Unix.

| Bảng / view | Nội dung |
|---|---|
| `v_messages` | View để tra: project, session, n, role, text, tool, input, output, at |
| `v_decisions` | View quyết định kèm tên dự án |
| `projects`, `project_paths` | Dự án và các `(host, path)` thuộc về nó |
| `sessions` | Phiên; `child`, `parent_uid`, `parent_key` trỏ về lệnh gọi ở phiên cha |
| `messages` | Tin và lệnh tool; `n` là số trong ref `claude:…#n`. Input cắt ở 5.000 ký tự, output ở 2.000 |
| `edits` | Các dòng agent đã thêm vào từng file, dùng cho `blame` |
| `decisions` | Quyết định; `replaced_by` khác rỗng là đã bị thay |
| `chunks`, `chunks_fts` | Đoạn ≤ 1.200 byte để tìm; `raw` có dấu, `folded` bỏ dấu; `vec` là vector int8 768 chiều |
| `files` | Vị trí đã đọc của từng file log |
| `deleted_sessions` | Phiên đã xoá, không nạp lại |

```bash
kyuc sql "select at, project, substr(text,1,80) from v_messages where role='user' and text like '%hoá đơn%' order by at desc limit 20"
```
