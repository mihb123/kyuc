# Database

`~/.local/share/kyuc/kyuc.db`, SQLite in WAL mode. The schema itself: `internal/store/migrations/`. `kyuc sql` opens it read-only. Times are Unix milliseconds.

| Migration | Content |
|---|---|
| `00001_init.sql` | All tables and views |
| `00002_archived.sql` | `sessions.archived` |
| `00003_accents.sql` | `accent_words`, `accent_pairs` |
| `00004_shell_edits.sql` | Clears `files` so the logs are read once more, picking up shell commands that write files |
| `00005_tokens.sql` | `tokens` |
| `00006_find_queue.sql` | `find_queue` and its triggers; removes from search the tool refusals that were stored as user messages |

Schema changes: add a new `0000N_*.sql` file; `PRAGMA user_version` holds the last one applied.

| Table / view | Content |
|---|---|
| `v_messages` | View for lookups: project, session, n, role, text, tool, input, output, at |
| `v_decisions` | View of decisions with the project name |
| `projects`, `project_paths` | Projects and the `(host, path)` pairs that belong to them |
| `project_rules` | Rules from folder name to project name; an empty `project` is a dropped rule |
| `sessions` | Sessions; `child`, `parent_uid`, `parent_key` point at the call in the parent session; `archived` = 1 hides it from search |
| `messages` | Messages and tool calls; `n` is the number in the ref `claude:…#n`. Input is cut at 5,000 characters, output at 2,000 |
| `edits` | Lines an agent added to each file, used by `blame`; an empty `path` is a whole shell command that writes files |
| `decisions` | Decisions; a non-empty `replaced_by` means it was replaced |
| `chunks`, `chunks_fts` | Chunks of ≤ 1,200 bytes for search; `raw` keeps diacritics, `folded` drops them; `fine` is the 1024-dimension vector of the GPU model, `vec` is a 384-dimension int8 vector, empty until created |
| `files` | How far each log file has been read |
| `find_queue` | Chunks waiting to go to Meilisearch |
| `deleted_sessions` | Deleted sessions and decisions, never loaded again |
| `tokens` | Tokens of the [central server](feature/server.md), sha256 only; `kind` is `device` or `browser`; `parent` is the token that opened a browser session |
| `accent_words`, `accent_pairs` | How often each word and word pair occurs, used to restore diacritics; cleared and relearned when a session is deleted |
| `meta` | Internal flags, the name of the current model |

Extra function: `fold(x)` drops diacritics and lowercases.

```bash
kyuc sql "select at, project, substr(text,1,80) from v_messages where role='user' and text like '%invoice%' order by at desc limit 20"
```
