# Everything between 2 commits

## Goal

One command answers: from commit A to commit B, what changed, why, who asked, which agent did it.

## What it does today

`kyuc range A..B` prints commits, files, decisions and sessions. `--format prose` adds what the user and agents said; `--format full` adds commands, output and the diff. `--role user` or `--role agent` prints only the commits and that side's words. Flags: [cli.md](../cli.md#kyuc-range).

## Code map

- `internal/app/range.go` — `Range`: reads git, picks messages, links commits to sessions
- `internal/app/range_text.go` — `RangeText`
- `internal/store/range.go` — `SessionsBetween`: picks sessions

## Rules and notes

- Time window: from the author time of A, or of the branch point if that is earlier, to the committer time of the last commit. Rebasing keeps the author time, so no session is lost.
- Sessions included: sessions of the project and their children; sessions of other projects that edited files or ran a commit command in this repo (their children are only counted). Archived sessions are skipped.
- For a session that started before A, the last request before A is printed too.
- A commit is linked to the `git commit` or `ship.sh pr` command running at that moment; if the commit title is not in the command, it is marked as a guess.
- Files edited by shell commands are missing from the `edited:` line and appear only under changed files.
