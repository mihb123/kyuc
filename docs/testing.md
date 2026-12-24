# Kiểm thử

| Lệnh | Việc |
|---|---|
| `make test` | Unit test với `-race` |
| `make lint` | golangci-lint, luật kiến trúc; thêm gorocheck nếu máy có cài |
| `scripts/check.sh web` | Kiểu TypeScript khớp API Go, oxlint, typecheck, build giao diện |
| `make docs-check` | Link trong tài liệu, mỗi file có đủ bản Việt và Anh |
| `scripts/ship.sh check` | lint + test + giao diện, bỏ qua bước không liên quan hoặc đã xanh |

CI chạy lint, test, build, giao diện song song cho mỗi PR. Pre-push chạy lint.

| Test | Giữ điều gì | Tính năng |
|---|---|---|
| `cmd/kyuc/help_test.go` | Mọi lệnh có `--help` ở cả hai thứ tiếng; `docs/cli.md`, `docs/en/cli.md` khớp với help; gợi ý khi gõ sai | [cli.md](cli.md) |
| `internal/source/source_test.go` | Đọc đúng định dạng log của từng agent | [ingest](feature/ingest.md) |
| `internal/redact/redact_test.go` | Che secret, không che nhầm code | [ingest](feature/ingest.md) |
| `internal/store/store_test.go` | Nạp lại không trùng, gộp + đồng bộ + xoá, bộ lọc | [projects-sync](feature/projects-sync.md) |
| `internal/search/*_test.go` | Tách bộ lọc; câu không dấu vẫn tìm được theo nghĩa; đổi model thì tạo lại vector | [search](feature/search.md) |
| `internal/accent/accent_test.go` | Khôi phục dấu theo ngữ cảnh | [search](feature/search.md) |
| `internal/update/update_test.go` | Từ chối gói sai sha256 | [agents](feature/agents.md) |
| `test/arch/layout_test.go` | Ranh giới import, file Go tối đa 600 dòng; câu hiện cho người dùng có đủ hai thứ tiếng | [architecture](architecture.md), [i18n](feature/i18n.md) |

Thử tay với dữ liệu riêng: đặt `KYUC_HOME=<thư mục>` trước mọi lệnh `kyuc`.
