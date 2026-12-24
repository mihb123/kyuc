# Projects, sync, data lifetime

## Goal

Keep chats by project, merge a project that lives in several places, and decide how long to keep it.

## What it does today

- Project = `host:/path/of/git/root`. Merge several paths and machines; split them again.
- `kyuc push` goes one way to the central server, see [below](#central-server).
- `kyuc sync <ssh-host>` goes both ways, or use files with `export` / `import`.
- Kept forever by default. Limit it with `keep_days`, `archive`, `forget`, `prune`.

## Central server

One machine keeps the history of all machines. Each machine needs kyuc and ssh access to the server:

```bash
kyuc install --central myserver   # once
kyuc push                         # send what the server lacks, this machine's data stays as it is
kyuc search --central '"tailscale"' # read on the server over ssh; works with search, show, decisions
```

Agents use the same `kyuc` MCP server with `central: true`. The server only has what was pushed, so reading from this machine stays the default.

After a push, the server merges projects with the same name (`kyuc project merge --same-name`). The same name with different git remotes is reported, not merged. Rename a project you `split`, or it will be merged again next time.

## Code map

- `internal/store/projects.go` — merge, split, rename; `MergeSameName`
- `internal/store/transfer.go` — `Manifest`, `Export`, `Import`
- `internal/transfer/ssh.go` — `Sync`, `Push`, `Run`
- `cmd/kyuc/central.go` — `--central` in the CLI; `internal/mcpsrv/central.go` — `central: true` in MCP
- `internal/store/read.go` — `SetArchived`, `DeleteSession`, `Prune`

## How sync works

1. Run `kyuc manifest` on the other machine: session ids and message counts.
2. Pull sessions that are missing or have fewer messages here, with `kyuc export --stdin`.
3. Push what the other machine lacks, with `kyuc import -`.

## Rules and notes

- Names, project merges and decisions: the later edit wins.
- Deleting on one machine does not spread to the other and the session is not loaded again (`deleted_sessions`). Archiving is local too.
- If two machines share a hostname, set a different `host` in the config.
- `forget` and `prune` only preview without `--force`; `keep_days` deletes automatically every day.

## Still open

- `sync` has only been tried with two simulated machines, not two real ones.
