# Install, configure, release

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/mihb123/kyuc/main/install.sh | sh
kyuc install
kyuc status
```

On a server, also run `sudo loginctl enable-linger "$USER"` so kyuc keeps running after you leave ssh. On an arm64 machine that installed kyuc before embedding supported arm64: `kyuc update && kyuc model pull`.

What `kyuc install` does: [feature/agents.md](feature/agents.md). The first load of the whole history takes a few minutes.

Check where a package came from (optional): `gh attestation verify kyuc_linux_amd64.tar.gz -R mihb123/kyuc`.

## Operate

| Command | Does |
|---|---|
| `kyuc update` | Move to the latest version |
| `cp ~/.local/bin/kyuc.old ~/.local/bin/kyuc.tmp && mv ~/.local/bin/kyuc.tmp ~/.local/bin/kyuc && systemctl --user restart kyuc` | Go back to the previous version |
| `journalctl --user -u kyuc` | Logs |
| `kyuc export backup.jsonl.gz` | Back up; restore with `kyuc import backup.jsonl.gz` |

If the new version added a migration, the old one cannot open the database: back up before going back.

## Configuration: `~/.config/kyuc/config.json`

| Key | Default | Meaning |
|---|---|---|
| `keep_days` | `0` | Days to keep a session; `0` keeps it forever |
| `host` | hostname | Name of this machine when syncing |
| `ignore` | `[]` | Folders not to save, besides `/tmp` |
| `redact_extra` | `[]` | Extra redaction regexes; run `kyuc redact` after changing them |
| `embedding` | `true` | When off, search uses keywords only |
| `meilisearch` | `true` | When off, Meilisearch is not downloaded or run; `kyuc find` uses SQLite |
| `threads` | `2` | CPU threads for embedding |
| `gpu` | `false` | Use the GPU models on this machine; change it with `kyuc model gpu on` or `off` |
| `central` | empty | Address of the [central server](feature/server.md); written by `kyuc login` |
| `auto_push` | `true` | Push new data to the central server automatically |
| `server` | empty | Port and allowed accounts when this machine is the server; written by `kyuc server on` |
| `lang` | written by `kyuc install` | `vi` or `en`; change it with `kyuc lang`, see [i18n](feature/i18n.md) |
| `ask_command` | `claude -p …` | Command that takes the prompt on stdin for `kyuc ask` |

After a change: `systemctl --user restart kyuc`.

| Environment variable | Meaning |
|---|---|
| `KYUC_HOME` | Moves the database, config and model; use it for experiments |
| `KYUC_LANG` | `vi` or `en`, wins over the config |
| `KYUC_SSH` | Command to use instead of `ssh` when syncing |

## Development

```bash
git clone https://github.com/mihb123/kyuc && cd kyuc
make test lint build
make dev      # run in the background with test data in ~/.cache/kyuc-dev
```

## Release

```mermaid
flowchart LR
  P["PR"] -->|"lint, test, build, web"| C["CI on GitHub"]
  C -->|"rebase and merge"| M["main"]
  M -->|"release.yml"| R["GitHub Release"]
  R -->|"install.sh, kyuc update"| U["user's machine"]
```

- The version comes from commit titles (`scripts/version.sh`): `feat` bumps the middle number; `fix`, `perf`, `refactor`, `build` bump the last one; other types do not release.
- `scripts/package.sh` builds the web page, then Linux amd64 and arm64 with `checksums.txt`. Each package has a GitHub provenance attestation.
- Merging installs nothing on the developer's machine.
