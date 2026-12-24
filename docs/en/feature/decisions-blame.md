# Decisions and blame

## Goal

Know what was settled, what was rejected, and which request a line of code came from.

## What it does today

- `kyuc decide` records the question, the choice, the reason and the rejected options; `--replaces` replaces an old decision.
- `kyuc blame FILE:10-20` shows what you asked for and what the agent said, proposed and decided while writing those lines. `--role user` shows only your words, `--role agent,decision` only the agent's side.
- `kyuc blame FILE` lists each line range with its request; `--format prose` groups the whole file by request.
- `kyuc decisions --role user|agent` also prints what led to each decision.
- `wrote:FILE#L10-L20` in `kyuc search` searches the sessions that wrote those lines.

## Code map

- `internal/app/app.go` — `Decide`: links to the current chat
- `internal/store/decisions.go` — the `decisions` table
- `internal/blame/blame.go` — `File`; `match.go`: picks the edit that wrote a line; `git.go`: the time window of each line
- `internal/app/roles.go` — `ExpandRoles`: what `--role` means, shared by every command
- `internal/app/decisions.go` — `DecisionSources`: from a decision to your words and the agent's
- `internal/app/why.go` — `Why`: from a line to your words, the agent's words and decisions; `why_text.go`: prints them
- `internal/source/source.go` — `shellEdits`: recognizes shell commands that write files
- `internal/store/blame.go` — `EditsOf`, `CommitCall`

## How blame works

1. Collect the agent edits of the file (the `edits` table) and the shell commands that write files and mention its name, including sessions opened in other projects.
2. `git blame` gives the commit of each line. Pick the first time the line appeared after the file's previous commit and no later than this commit.
3. No match: find the commit command that ran at that moment and mark it as a guess. Still nothing: print only the commit.
4. Your words: the last message before the edit. If it is short or only an approval ("ok, do it"), also show what the agent proposed just before it and your earlier message, up to 4 messages. For a child agent's session, follow the parents up to your words.
5. The agent's words: the message just before the edit, messages in the turn that mention the file name or identifiers from the lines, and the last message of the turn. `prose` prints only the parts that mention them.
6. Decisions: what was recorded with `kyuc decide` in the same turn.

## Rules and notes

- `--role`: `user` is your words; `agent` is everything agents said (replies to you and work handed to other agents); `assistant` is only the replies; `decision` is the recorded decisions. This is the same in `search`, `ask`, `show`, `range`, `blame`, `decisions` and MCP.
- Line comparison ignores whitespace and `\`. Short lines follow the neighbouring lines of the same commit.
- `sed -i` and generated files do not contain the full lines in the command, so they can only be guessed.
- An agent's internal reasoning is almost never in the logs, so reasons come only from what it said and from recorded decisions.
- Recording a decision from the CLI outside Claude Code may link only to the session, or to nothing; use `--ref` to be exact.
