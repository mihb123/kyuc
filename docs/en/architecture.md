# Architecture

```mermaid
flowchart LR
  A["Claude, Codex, agy logs"] -->|"read what is new, every 15 s"| P["source: parse"]
  P --> R["redact: hide secrets"]
  R --> D[("kyuc.db: SQLite + FTS5")]
  G["git log of each repo"] --> P
  D --> E["embed: llama-server, Bekko a25m"]
  D --> Q["meili: Meilisearch"]
  Q --> S
  E -->|"int8 vectors"| D
  C["CLI"] --> S["search, show, blame, decide"]
  M["MCP for agents"] --> S
  S --> D
  S <-->|"https on the Tailscale network"| K["central server"]
  D <-->|"kyuc sync over ssh"| O["kyuc on another machine"]
```

## Main decisions

| Choice | Why |
|---|---|
| Read log files, no hooks | Never slows or blocks an agent; old history can be loaded too; Codex users do not have to approve a hook. `search`, `show` and `blame` load new messages before answering |
| One DB for the whole machine | Search across projects; the project is a filter |
| Project = `host:/path/of/git/root` | Subfolders and git worktrees count as the main repo. Merging points several paths at one project, and can be undone |
| Once signed in, read from the server; without a connection, read this machine | One answer for every machine; still works offline |
| The server opens through `tailscale serve` | https and device identity are built in, no port is open to the internet |
| Scan vectors directly, no extension | A few tens of thousands of chunks, 384 bytes each |
| The GPU machine calls the server to fetch work | The server needs no GPU and the GPU machine opens no port; when it is off, the server uses the light model |
| Embedding runs as a child process | The Go binary stays pure, no CGO; it stops after 30 idle minutes |

## Packages

```text
cmd/kyuc            commands, flags, help
internal/app        puts the parts together for the CLI and MCP
internal/mcpsrv     MCP tools
internal/web        API for the web page, embeds the built page
web/                the page, React and TypeScript
internal/daemon     background service and its client (unix socket)
internal/source     reads each agent's logs
internal/ingest     redacts, cuts, loads into the DB
internal/redact     hides secrets
internal/store      SQLite, migrations, every SQL statement
internal/search     parses queries, ranks results
internal/embed      the embedding model, the GPU models
internal/worker     job queue for the GPU machine
internal/meili      runs Meilisearch for kyuc find
internal/fetch      downloads files, checks sha256
internal/accent     restores Vietnamese diacritics
internal/i18n       Vietnamese and English text, language choice
internal/blame      line of code → the agent edit that wrote it
internal/transfer   export, import, sync over ssh
internal/server     central server: sign-in, tokens, receiving data
internal/remote     client of the central server
internal/tailnet    calls the tailscale command
internal/setup      agent connections, systemd
internal/update     downloads new versions from GitHub
```

Who may import whom: `test/arch/layout_test.go`. SQL lives only in `internal/store`; `internal/source` and `internal/setup` depend on no other package of the project except `internal/i18n`, which every package may use.

## Background service

| Job | How often |
|---|---|
| Load new log lines, link child sessions | Every 15 seconds, and right away when a read command runs |
| Create missing vectors | When new messages arrive; retried every minute |
| Fetch GPU work from this machine and the central server | Always, when `"gpu": true` |
| Push new data to the central server | After each log load, when signed in |
| Serve as the central server | When `kyuc server on` was run |
| Relearn diacritics statistics | When messages grow by 5%, or after data is deleted or redacted again |
| Delete sessions older than `keep_days` | Daily, only when `keep_days` > 0 |

Commands still work without the service: they load the logs themselves and search by keyword.

## Security

- The data folder is `0700`, the database and socket are `0600`.
- All text goes through `redact` before it is stored: [feature/ingest.md](feature/ingest.md#redacting-secrets).
- `kyuc sql` and every read command use a read-only connection.
- `kyuc web` is read-only, listens on `127.0.0.1` by default and needs the link with its key: [feature/web.md](feature/web.md#rules-and-notes).
- The central server is only open on the Tailscale network, every request needs a token, and the database keeps only the sha256 of tokens: [feature/server.md](feature/server.md#rules-and-notes).
- Downloaded files are checked against a sha256.

Details of each feature: [index.md](index.md).
