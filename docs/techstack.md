# Công nghệ

| Mảng | Dùng | Để làm gì |
|---|---|---|
| Ngôn ngữ | Go 1.26, `CGO_ENABLED=0` | Một binary tĩnh, `flag` của thư viện chuẩn cho CLI |
| Database | `modernc.org/sqlite` 1.62, FTS5 | SQLite viết lại bằng Go, tìm toàn văn |
| Unicode | `golang.org/x/text` | Bỏ dấu tiếng Việt |
| MCP | `modelcontextprotocol/go-sdk` 1.9 | `kyuc mcp` |
| Trang web | React 19, TypeScript 7, Vite 8, Tailwind 4, [coss ui](https://coss.com/ui) (shadcn, Base UI), TanStack Query, react-router | `kyuc web`, build rồi nhúng vào binary |
| Embedding | xem [feature/search.md](feature/search.md#ngữ-nghĩa) | Tìm theo nghĩa |
| Tìm nhanh | [Meilisearch 1.60.2](feature/search.md#tìm-nhanh-bằng-meilisearch) | `kyuc find` |
| Chạy nền | systemd `--user` | `kyuc serve` |
| Kiểm code | golangci-lint 2.15, `test/arch`, `go test -race`, oxlint, `tsc` | Xem [testing.md](testing.md) |
| CI, phát hành | GitHub Actions trên runner của GitHub | Xem [deployment_guide.md](deployment_guide.md#phát-hành) |
