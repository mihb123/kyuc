# Loading agent logs

## Goal

Save every session, old ones included, without the agent doing anything.

## What it does today

| Agent | Read from |
|---|---|
| Claude Code | `~/.claude/projects/**/*.jsonl` |
| Codex | `~/.codex/sessions`, `~/.codex/archived_sessions` |
| Commits | `git log` of every repo kyuc knows on this machine: all local branches, no merge commits, the newest 5,000 at most |
| agy | `~/.gemini/{antigravity-cli,antigravity,antigravity-ide}/brain/*/.system_generated/logs/` |

## Code map

- `internal/source/` — a `Parser` for each agent: `Files`, and `Parse` from the last position read
- `internal/ingest/ingest.go` — `Run`: picks changed files, redacts, cuts, stores; `roots.go`: folder → git root and remote
- `internal/store/ingest.go` — `Apply` stores messages, `LinkChildren` links child sessions
- `internal/redact/redact.go` — `Clean`, `CleanCut`
- `internal/daemon/daemon.go` — scans every 15 seconds

## How it works

1. Compare each file's size and modification time with the `files` table; read only the new part, at most 32 MB per pass.
2. Turn the working folder into the git root; worktrees count as the main repo.
3. Redact secrets, then cut: input keeps the first 4,000 and last 1,000 characters, output 1,500 + 500. Chat text is kept whole.
4. Store messages, added code lines and search chunks in one transaction.
5. When there are new messages, link child sessions from the last 6 hours.

`search`, `show`, `sessions`, `tree` and `blame` load new messages before answering.

The commits of each repo live in their own session `git:<name>-<code>`, as messages with `role=commit` and the hash in `output`; `git log` only runs when a branch changes. That session is pushed and synced like a chat, but is hidden from `sessions`, `range` and statistics, and `prune` keeps it. A rebased commit is stored once, with its latest hash.

## Redacting secrets

`redact` puts `[REDACTED]` in place of:

- well-known token patterns (GitHub, GitLab, AWS, Google, Slack, Stripe, JWT, private keys…)
- `password=…`, `token: …`, `Authorization`, `curl -u`, passwords in URLs
- values of sensitive keys in `.env*` at the project root
- the regexes in `redact_extra`

Redaction works by pattern, so some secrets may slip through. Add a rule and run `kyuc redact` to clean old data, or delete the session with `kyuc forget`.

## Rules and notes

- Each message has its own key inside the session, so loading again creates no duplicates.
- Nothing is written to the agents' log folders.
- `role=user` is only for real people; messages in child sessions are `agent`.
- Claude and Codex record the parent session. For agy, `codex exec` and `claude -p` started by another agent, it is inferred from a call at the same time, so some links may be missing.
- `/tmp` and the folders in `ignore` are not saved.
