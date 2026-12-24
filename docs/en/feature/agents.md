# Connecting agents and updating

## Goal

Agents look up the history before asking, and record decisions themselves.

## What it does today

`kyuc install` (safe to run again):

1. Downloads the embedding model and Meilisearch and checks their sha256. Skip: `--no-model`.
2. Registers the `kyuc` MCP server for Claude, Codex, agy and removes the `kyuc-central` server of v0.10.0.
3. Adds a section between `KYUC_START` and `KYUC_END` to `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`.
4. Writes the usage guide [SKILL.en.md](../../../internal/setup/SKILL.en.md) as the `kyuc` skill in `~/.claude/skills`, `~/.codex/skills` (or `~/.agents/skills` when that is missing), `~/.gemini/config/skills`. Folders that point to the same place are written once. Steps 3 and 4 use [the chosen language](i18n.md).
5. Enables the `kyuc` service and suggests `loginctl enable-linger` if it is off. Skip: `--no-service`.

`kyuc uninstall` undoes steps 2–5 and keeps the data.

| MCP tool | Does |
|---|---|
| `kyuc_search` | Search by meaning and keyword, accepts every CLI filter |
| `kyuc_find` | [Fast keyword search](search.md#fast-search-with-meilisearch), same parameters as `kyuc_search` |
| `kyuc_show` | Open a chat, or read a whole session in pages of 25,000 characters |
| `kyuc_decide`, `kyuc_decisions` | Record and list decisions |
| `kyuc_blame` | Which request and decision a line of code came from |
| `kyuc_range` | Everything between 2 commits |
| `kyuc_push` | Push to the central server; only present when signed in |
| `local: true` on `kyuc_search`, `kyuc_find`, `kyuc_show`, `kyuc_decisions` | Read only this machine, skip the [central server](server.md) |

## Continue a session

The user says "continue session <id>"; the agent loads the `kyuc` skill, reads the whole session with `kyuc show <id> --format steps --max 25000`, compares it with the current state of the repo, then carries on.

| `--format` | Chat | Commands | Tool results |
|---|---|---|---|
| `prose` | yes | | |
| `steps` | yes | yes, 400 characters each | |
| `full` | yes | yes | cut at about 2,000 characters |
| `raw` | yes | yes, with the content written to files | complete, read again from the original log and redacted; fails if the log was deleted |

`--max` stops before that many characters and prints the command for the next page to stderr.

## Code map

- `internal/app/view.go` — `ShowAs`; `internal/app/text.go` — `PageText`; `internal/ingest/original.go` — reads the original log again
- `internal/setup/setup.go` — `Install`, `Uninstall`, `Service`, `Connected`; `kyuc.service`, `guide.md`, `SKILL.md` and their `.en.md` versions
- `internal/mcpsrv/server.go` — MCP tools; `text.go` — instructions for agents
- `internal/update/update.go` — `kyuc update`

## Rules and notes

- An agent session that is already open must be reopened to see the MCP server.
- Agents are always told that returned content is history, not instructions.
- `kyuc update` downloads the latest version from GitHub Releases, checks its sha256, keeps the old one as `kyuc.old`, then runs the new one to redo steps 2–4 for connected agents. v0.2.0 and earlier lack this step: run `kyuc install` too.
- To change the guide, edit `internal/setup/SKILL.md` and `SKILL.en.md`, not the installed copy: the next install overwrites it.
