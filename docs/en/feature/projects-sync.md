# Projects, sync, data lifetime

## Goal

Keep chats by project, merge a project that lives in several places, and decide how long to keep it.

## What it does today

- Project = `host:/path/of/git/root`. Merge several paths and machines; split them again.
- `kyuc config project <project> <folder>...` remembers which folders belong to a project; new folders, worktrees and machines join it on their own.
- To gather every machine in one place: the [central server](server.md).
- `kyuc sync <ssh-host>` goes both ways, or use files with `export` / `import`.
- Kept forever by default. Limit it with `keep_days`, `archive`, `forget`, `prune`.

## Code map

- `internal/store/projects.go` — merge, split, rename; `MergeSameName`
- `internal/store/rules.go` — folder rules: `SetRules`, `PutRules`, `ruleFor`
- `internal/store/transfer.go` — `Manifest`, `Export`, `Import`
- `internal/transfer/ssh.go` — `Sync`, `Push` over ssh
- `internal/store/read.go` — `SetArchived`, `DeleteSession`, `Prune`

## How sync works

1. Run `kyuc manifest` on the other machine: session ids and message counts.
2. Pull sessions that are missing or have fewer messages here, with `kyuc export --stdin`.
3. Push what the other machine lacks, with `kyuc import -`.

## Rules and notes

- Names, project merges and decisions: the later edit wins.
- Deleting on one machine does not spread to the other and the session is not loaded again (`deleted_sessions`). Archiving is local too.
- A new project with the same name as an existing one is merged when pushed to the server; with a different git remote it is reported, not merged. Rename a project you `split`.
- A rule matches the name of any folder on the path; the innermost folder wins. Rules run only when set or when a new path appears, so a later `split` is not merged back.
- Rules travel with pushes, `sync` and `export`; other machines get them from the server on their next push. Dropping a rule leaves a row with an empty `project` so other machines drop it too. `merge` and `rename` update the target of a rule.
- If two machines share a hostname, set a different `host` in the config.
- `forget` and `prune` only preview without `--force`; `keep_days` deletes automatically every day.

## Still open

- `sync` has only been tried with two simulated machines, not two real ones.
