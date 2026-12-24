# kyuc — conventions for agents

English copy of [AGENTS.md](AGENTS.md), the file agents load.

A Go CLI that stores the chats and decisions of every agent on the machine. Read [docs/en/architecture.md](docs/en/architecture.md) before changing anything; find files by feature in [docs/en/index.md](docs/en/index.md).

## Steps for every request (required, do them without asking)

```bash
scripts/ship.sh new feat/<short-name>  # new branch from origin/main; on any branch other than main, keep working there
scripts/ship.sh check                  # lint + test what changed
scripts/ship.sh pr "feat(search): ..." "type:feature,area:search" "Closes #3 ..." <your own files…>
scripts/ship.sh merge                  # wait for green CI, rebase and merge, wait for GitHub Actions to release
```

- **Always rebase and merge**, no squash, no merge commit. One idea per commit.
- The commit title sets the version: `feat` bumps the middle number; `fix`, `perf`, `refactor`, `build` bump the last number; other types do not release.
- When two sessions work at once: pass only your own files to `ship.sh pr`; do not commit, revert or stash the other session's changes.
- When CI is red, fix it on that branch and run `ship.sh merge` again.
- Merge and deploy without asking: once released, run `kyuc update` on the central server first, then on this machine, and check with `kyuc status`.

## Environment

- **Public repo.** Keep these out of code, docs, commits and PRs: real chats, customer names, hostnames, private paths, secrets, real names, emails. Commit with a `…@users.noreply.github.com` email (`git config user.email`). CI runs only on GitHub runners, never on personal machines.
- **Releases go to GitHub Releases, nothing is deployed to this machine.** The version in use (`~/.local/bin/kyuc`, `~/.local/share/kyuc`, the `kyuc` service) only changes through `kyuc update`. For experiments point `KYUC_HOME` at another folder (`make dev`).
- `kyuc.db` also holds sessions Claude Code deleted by itself after 30 days: do not delete it, do not `rm` it to "load everything again".

## Code rules

- Schema changes: add a new `internal/store/migrations/0000N_*.sql` file, never edit a merged one.
- All text that enters the DB goes through `redact` (see `ingest.convert`, `app.Decide`).
- Read the agents' logs, never write into the agents' folders (except `kyuc install`).
- Changes to search ranking: measure before and after, record the numbers in [docs/en/research/embedding-tieng-viet.md](docs/en/research/embedding-tieng-viet.md).
- Package boundaries are in `test/arch/layout_test.go`.
- Text shown to users or agents must exist in both Vietnamese and English: [docs/en/feature/i18n.md](docs/en/feature/i18n.md). When you change a document, change the other language too (`docs/en/`, `*.en.md`).
- New or changed commands: declare them in `cmd/kyuc/commands.go`, write the help in `text_vi.go` and `text_en.go`, then run `make docs-cli`. Commands that delete data must preview first and only act with `--force`. Results go to stdout, notices to stderr.

## Issues

For bugs outside the task: `scripts/ship.sh issue "[bug] ..." "type:bug,area:<…>,P2" "<how to reproduce, expected, actual, file:line>"`. Areas: ingest, search, store, sync, agents, cli, infra. Do not pick up `status:needs-user` or `status:blocked` issues on your own.
