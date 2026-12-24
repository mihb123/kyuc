# Testing

| Command | Does |
|---|---|
| `make test` | Unit tests with `-race` |
| `make lint` | golangci-lint, architecture rules; gorocheck too when installed |
| `scripts/check.sh web` | TypeScript types match the Go API, oxlint, typecheck, web build |
| `make docs-check` | Links in the documentation, every file exists in Vietnamese and English |
| `scripts/ship.sh check` | lint + test + web, skipping steps that are unrelated or already green |

CI runs lint, test, build and web in parallel for every PR. Pre-push runs lint.

| Test | Protects | Feature |
|---|---|---|
| `cmd/kyuc/help_test.go` | Every command has `--help` in both languages; `docs/cli.md` and `docs/en/cli.md` match the help; hints for typos | [cli.md](cli.md) |
| `internal/source/source_test.go` | Each agent's log format is read correctly | [ingest](feature/ingest.md) |
| `internal/redact/redact_test.go` | Secrets are redacted, code is not | [ingest](feature/ingest.md) |
| `internal/store/store_test.go` | Loading twice creates no duplicates; merge + sync + delete; filters | [projects-sync](feature/projects-sync.md) |
| `internal/search/*_test.go` | Filter parsing; queries without diacritics still match by meaning; a new model recreates the vectors | [search](feature/search.md) |
| `internal/accent/accent_test.go` | Diacritics are restored from context | [search](feature/search.md) |
| `internal/update/update_test.go` | Packages with a wrong sha256 are refused | [agents](feature/agents.md) |
| `test/arch/layout_test.go` | Import boundaries, Go files of at most 600 lines; user-facing text exists in both languages | [architecture](architecture.md), [i18n](feature/i18n.md) |

To try things by hand with separate data: put `KYUC_HOME=<folder>` before every `kyuc` command.
