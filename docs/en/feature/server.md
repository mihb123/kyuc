# Central server

## Goal

One machine keeps the history of all machines. After signing in, the CLI, MCP and `kyuc web` on every machine use that data.

## How to use it

| Where | Command |
|---|---|
| The server machine, once | `kyuc server on` |
| A machine with kyuc | `kyuc login` |
| A machine without kyuc | `curl -fsSL https://<server>:7443/install.sh \| sh` |
| A browser | Open `https://<server>:7443`, press Sign in with Tailscale |
| A machine outside the allowed accounts | `kyuc token create <name>` on a signed-in machine, then `kyuc login https://<server>:7443 --token -` |

The server needs Tailscale with MagicDNS and HTTPS. A tagged server machine has no owner, so name who may sign in: `kyuc server on --allow me@example.com`.

## After signing in

| Action | Data |
|---|---|
| `search`, `ask`, `show`, `sessions`, `tree`, `blame`, `range`, `decisions`, `web`, MCP | Server. Add `--local` (MCP: `local: true`) to read only this machine |
| `decide`, `archive`, `unarchive`, `forget` | Both the server and this machine |
| `project` | Server |
| `sql`, `prune`, `redact`, `export` | This machine only |
| Commits, diffs, file content | The repo on this machine; the server only receives what it needs to search |

- New data is pushed after each log load and before each read command. To stop: `"auto_push": false` in the config, then run `kyuc push` yourself.
- Without a connection, or when the server lacks the item: read commands use the data on this machine and say so on stderr. `project`, `archive` and `forget` fail with an error; `decide` saves here and is sent later.

## How sign-in works

```mermaid
sequenceDiagram
  participant M as "kyuc login"
  participant T as "tailscale serve"
  participant S as "kyuc server"
  M->>M: "find the machine with kyuc on the Tailscale network"
  M->>T: "https, port 7443"
  T->>S: "unix socket, with the caller's Tailscale IP"
  S->>S: "tailscale whois: same tailnet, account is in allow"
  S-->>M: "token, the server keeps only its sha256"
  M->>S: "push the missing history"
```

## Code map

- `internal/server/server.go` — paths, gzip, `install.sh`; `auth.go` — sign-in, tokens, cookies
- `internal/tailnet/tailnet.go` — calls `tailscale`: machine list, `whois`, `serve`
- `internal/remote/remote.go` — client, finds the server
- `internal/app/ops.go` — commands that can run on the server, and when to fall back to this machine; `central.go` — pushing, reading for the web page
- `internal/transfer/push.go` — compares lists, sends only what was added
- `internal/store/tokens.go` — the `tokens` table
- `cmd/kyuc/central.go` — `login`, `logout`, `token`, `server`, `--local`
- `web/src/features/account/` — sign-in page, devices page

## Rules and notes

- The server only listens on a `0600` unix socket and is only opened through `tailscale serve`, never to the internet.
- Machine tokens do not expire; a browser session expires after 30 days without use. Revoking a token also signs out browsers that signed in with it.
- Anyone who can sign in can read the whole history: a server is for one person or a group that trusts each other.
- On a machine the token is in its own `0600` file, not in `config.json`.
- `redact` on this machine does not cover data already pushed: run it on the server too.
- A server older than the caller may report a missing feature: run `kyuc update` on the server first.
- To add a read command: declare an `op` in `internal/app/ops.go`, do not call `store` directly from `cmd`.
