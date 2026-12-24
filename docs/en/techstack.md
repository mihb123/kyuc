# Tech stack

| Area | Uses | For |
|---|---|---|
| Language | Go 1.26, `CGO_ENABLED=0` | One static binary, the standard library's `flag` for the CLI |
| Database | `modernc.org/sqlite` 1.62, FTS5 | SQLite rewritten in Go, full-text search |
| Unicode | `golang.org/x/text` | Dropping Vietnamese diacritics |
| MCP | `modelcontextprotocol/go-sdk` 1.9 | `kyuc mcp` |
| Web page | React 19, TypeScript 7, Vite 8, Tailwind 4, [coss ui](https://coss.com/ui) (shadcn, Base UI), TanStack Query, react-router | `kyuc web`, built and embedded in the binary |
| Embedding | see [feature/search.md](feature/search.md#meaning) | Search by meaning |
| Fast search | [Meilisearch 1.60.2](feature/search.md#fast-search-with-meilisearch) | `kyuc find` |
| Background | systemd `--user` | `kyuc serve` |
| Code checks | golangci-lint 2.15, `test/arch`, `go test -race`, oxlint, `tsc` | See [testing.md](testing.md) |
| CI, release | GitHub Actions on GitHub runners | See [deployment_guide.md](deployment_guide.md#release) |
