# Tài liệu kyuc

[English](en/index.md) · Tiếng Việt

| Bạn cần | Đọc |
|---|---|
| Cài, cấu hình, sao lưu, phát hành | [deployment_guide.md](deployment_guide.md) |
| Mọi lệnh và cờ | [cli.md](cli.md) (sinh từ `--help`) |
| Hiểu luồng dữ liệu, ranh giới package | [architecture.md](architecture.md) |
| Viết SQL, đổi schema | [database_structure.md](database_structure.md) |
| Thư viện, công cụ | [techstack.md](techstack.md) |
| Chạy và thêm test | [testing.md](testing.md) |
| Sửa một tính năng | bảng dưới, mỗi file có Code map |

## Tính năng (25/12/2026)

| File | Nội dung | Trạng thái |
|---|---|---|
| [feature/ingest.md](feature/ingest.md) | Đọc log Claude, Codex, agy; nối phiên con; che secret | Xong |
| [feature/search.md](feature/search.md) | Từ khoá, ngữ nghĩa, bộ lọc, `ask` | Xong |
| [feature/decisions-blame.md](feature/decisions-blame.md) | `decide`, `decisions`, `blame` | Xong |
| [feature/range.md](feature/range.md) | `range`: mọi thứ giữa 2 commit | Xong |
| [feature/web.md](feature/web.md) | `web`: xem trực quan trong trình duyệt | Xong |
| [feature/server.md](feature/server.md) | Server trung tâm: `server`, `login`, `token`, `push` | Xong |
| [feature/projects-sync.md](feature/projects-sync.md) | Dự án, luật gộp (`config`), `sync`, export/import, lưu trữ, xoá | Xong; `sync` mới thử với hai máy giả lập |
| [feature/agents.md](feature/agents.md) | `install`, MCP, skill `kyuc`, `update` | Xong |
| [feature/i18n.md](feature/i18n.md) | Tiếng Việt và tiếng Anh, `lang` | Xong |

Việc còn lại: [plan/roadmap.md](plan/roadmap.md). Số đo tìm kiếm: [research/embedding-tieng-viet.md](research/embedding-tieng-viet.md).

## Quy ước viết tài liệu

- Tiếng Việt, ngắn, số liệu lấy từ code. Đổi lệnh hoặc cờ thì chạy `make docs-cli`.
- Mỗi file có bản tiếng Anh cùng tên trong `docs/en/`; sửa bản nào thì sửa luôn bản kia.
- Mỗi điều ở một chỗ, chỗ khác link sang. Kiểm link bằng `make docs-check`.
