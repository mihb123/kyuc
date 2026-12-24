# kyuc

English · [Tiếng Việt](README.md)

Saves every chat between you and your agents, and between agents (Claude Code, Codex, Antigravity `agy`), so you can find **what was decided and why**. Runs on your machine, one SQLite file, no account.

```bash
curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
kyuc install          # connect Claude, Codex, agy and run in the background
kyuc search "why did we drop squash merge"
```

Supports Linux amd64 and arm64. Update with `kyuc update`. Change the language with `kyuc lang en` or `kyuc lang vi`.

## Features

- **Automatic saving** of every agent's chats, old history included, with secrets redacted before they are stored. [ingest](docs/en/feature/ingest.md)
- **Search** chats, commits and decisions by keyword and meaning, your own words first; `kyuc find` is a fast Meilisearch lookup; tuned for Vietnamese, with filters inside the query. [search](docs/en/feature/search.md)
- **Decisions and blame:** record what was settled; go from a line of code back to what you asked for and what the agent decided. [decisions-blame](docs/en/feature/decisions-blame.md)
- **Between 2 commits:** one command lists the commits, files, decisions, requests and sessions of that period. [range](docs/en/feature/range.md)
- **Continue an old session:** say "continue session <id>" and the agent reads the whole session, whichever agent it came from. [agents](docs/en/feature/agents.md#continue-a-session)
- **Web page** on your machine: activity by day, pick 2 commits and see them on a timeline, read sessions again. [web](docs/en/feature/web.md)
- **Projects** by path, merged and synced across machines, kept for as long as you like. [projects-sync](docs/en/feature/projects-sync.md)
- **Agents use it themselves** through MCP and the `kyuc` skill, installed for every agent. [agents](docs/en/feature/agents.md)

## Examples

```bash
kyuc search --all '"tailscale" agent:claude after:3mo'
kyuc show claude:75ad04d0#112
kyuc show 75ad04d0 --format raw > session.txt  # a whole session, tool results included
kyuc ask "how did we decide to deploy?"        # sends excerpts to Claude for an answer
kyuc decide "Queue" --choice "NATS" --why "already running" --rejected "Redis: one more service"
kyuc range v0.1.0..v0.2.0                      # everything between 2 commits
kyuc web                                       # browse visually
kyuc blame internal/store/store.go:40-60
kyuc project merge ~/shop server2:/var/www/shop && kyuc sync server2
kyuc login                                     # share the history of every machine through your own server
```

All commands: `kyuc --help` or [docs/en/cli.md](docs/en/cli.md).

## Privacy

Data lives in `~/.local/share/kyuc`. Only these commands use the network: `ask` (sends excerpts to Claude), `sync`, `login` and every command after signing in ([your own server](docs/en/feature/server.md)), `update` and `model pull` (downloads). Secrets are redacted by pattern, so some may slip through; see [how redaction works](docs/en/feature/ingest.md#redacting-secrets).

## Development

Pure Go, no CGO; the web page uses React and TypeScript (building it needs Node 24). `make help` lists the commands. Documentation: [docs/en/index.md](docs/en/index.md), conventions for agents: [AGENTS.en.md](AGENTS.en.md).

## License

[MIT](LICENSE)
