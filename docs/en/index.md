# kyuc documentation

English · [Tiếng Việt](../index.md)

| You need to | Read |
|---|---|
| Install, configure, back up, release | [deployment_guide.md](deployment_guide.md) |
| See every command and flag | [cli.md](cli.md) (generated from `--help`) |
| Understand the data flow and package boundaries | [architecture.md](architecture.md) |
| Write SQL, change the schema | [database_structure.md](database_structure.md) |
| Know the libraries and tools | [techstack.md](techstack.md) |
| Run and add tests | [testing.md](testing.md) |
| Change a feature | the table below, each file has a code map |

## Features (2026-12-25)

| File | Covers | Status |
|---|---|---|
| [feature/ingest.md](feature/ingest.md) | Reading Claude, Codex and agy logs; linking child sessions; redacting secrets | Done |
| [feature/search.md](feature/search.md) | Keywords, meaning, filters, `ask` | Done |
| [feature/decisions-blame.md](feature/decisions-blame.md) | `decide`, `decisions`, `blame` | Done |
| [feature/range.md](feature/range.md) | `range`: everything between 2 commits | Done |
| [feature/web.md](feature/web.md) | `web`: browse visually | Done |
| [feature/server.md](feature/server.md) | Central server: `server`, `login`, `token`, `push` | Done |
| [feature/projects-sync.md](feature/projects-sync.md) | Projects, merge rules (`config`), `sync`, export/import, archive, delete | Done; `sync` only tried with two simulated machines |
| [feature/agents.md](feature/agents.md) | `install`, MCP, the `kyuc` skill, `update` | Done |
| [feature/i18n.md](feature/i18n.md) | Vietnamese and English, `lang` | Done |

What is left: [plan/roadmap.md](plan/roadmap.md). Search measurements: [research/embedding-tieng-viet.md](research/embedding-tieng-viet.md).

## Writing rules

- Short, with facts taken from the code. After changing a command or flag, run `make docs-cli`.
- Every file has a Vietnamese version with the same name in `docs/`; change both together.
- Say each thing in one place and link to it from elsewhere. Check links with `make docs-check`.
