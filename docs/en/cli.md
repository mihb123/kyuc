# kyuc commands

Generated from `kyuc <command> --help` by `make docs-cli`, do not edit by hand.

```text
Save and search the chats and decisions of every agent on this machine

Usage: kyuc <COMMAND> [FLAGS]

Search and read:
  search      Search chats, commits and decisions
  find        Fast keyword search with Meilisearch
  ask         Answer a question from the history, with refs to the source chat
  show        Open the chat around a ref, or a whole session
  sessions    List sessions, newest first
  tree        Show the session tree: which agent called which
  blame       Show why a line of code exists: what you asked for, what the agent decided
  range       Show everything between 2 commits: commits, files, decisions, sessions
  web         Open the web page to browse visually
  sql         Run a read-only SQL query on the data of this machine

Decisions:
  decide      Record a decision
  decisions   List decisions still in effect

Manage data:
  project     List, merge, split or rename projects
  config      Remember which folders belong to a project, merged on every machine
  sync        Sync both ways with kyuc on another machine
  push        Push this machine's history to the central server
  export      Export the data to a .jsonl.gz file
  import      Import an exported file
  archive     Hide a session from search but keep the data
  unarchive   Bring an archived session back
  forget      Preview or permanently delete one session or decision
  prune       Preview or permanently delete old sessions
  redact      Redact secrets in stored data again with the current rules

Set up and run:
  status      Show counts, disk use and the state of the background service
  install     Connect Claude, Codex, agy and run in the background
  login       Register this machine with the central server
  logout      Revoke the token of this machine and stop using the central server
  token       List, create, revoke sign-in tokens of the central server
  server      Show, turn on, turn off the central server on this machine
  uninstall   Remove the connections and the background service, keep the data
  update      Check for or install a new version from GitHub
  lang        Show or change the language of kyuc
  model       Download the embedding model and Meilisearch, turn on the GPU models
  serve       Run the background service in this window
  mcp         Run the MCP server over stdio for agents

Flags:
  -h, --help     Print help; works after any command
  -V, --version  Print the version

Results go to stdout, notices and errors go to stderr.
Exit codes: 0 success, 1 runtime error, 2 wrong usage.
```

## Search and read

### kyuc search

```text
Search chats, commits and decisions

Usage: kyuc search [FLAGS] <QUERY>...

Arguments:
  <QUERY>...  Words to find, "phrases", and filters such as agent:claude

Flags:
      --agent <AGENT>      Only this agent: claude, codex or agy
      --all                In every project
      --file <FILE>        Only sessions that edited this file
      --from <TIME>        From this time: 2026-11-01, 7d, yesterday
      --json               Print the result as JSON
  -n, --limit <N>          At most n results, up to 100 [default: 10]
      --local              Only read the data on this machine, skip the central server
  -p, --project <PROJECT>  In this project (name or path); defaults to the project of the current folder
      --role <WHO>         Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision, commit, tool; defaults to everything except tool
      --session <SESSION>  Only in this session
      --to <TIME>          Up to the end of this time
  -h, --help               Print this help

Searches the project of the current folder by default. Passages that match more words come first; decisions, your own words and commit messages rank above what agents said. A query with Vietnamese diacritics is also ranked by meaning; for any other query, passages that are only close in meaning come after the keyword matches. Case does not matter.

  "exact phrase"        must contain this phrase, in this order
  -"phrase"             skip passages with this phrase
  project:NAME          in this project
  agent:claude          claude, codex or agy
  role:user             user (you), agent (everything agents said), assistant, decision, commit, tool; separate several with commas
  title:WORD            the session or decision title has this word
  file:PATH             sessions that edited this file
  wrote:FILE#L10-L20    sessions that wrote these current lines of the file
  session:REF           inside one session
  after:7d              since then; accepts 12h, 7d, 2w, 3mo, 2026-11-01, 2026-11, today, yesterday
  before:2026-11-01     before then
  during:2026-11        within that period
  is:archived           archived sessions

Put - before a filter to exclude it, for example -agent:codex (time filters cannot be excluded). Quote values that contain spaces: title:"billing page". With filters only and no words, the newest messages are printed first.

Examples:
  kyuc search "why did we drop squash merge"
  kyuc search --all '"tailscale" after:3mo'
  kyuc search 'wrote:scripts/ship.sh#L20-L40'
```

### kyuc find

```text
Fast keyword search with Meilisearch

Usage: kyuc find [FLAGS] <KEYWORDS>...

Arguments:
  <KEYWORDS>...  Words to find, "phrases", and every filter of kyuc search

Flags:
      --agent <AGENT>      Only this agent: claude, codex or agy
      --all                In every project
      --file <FILE>        Only sessions that edited this file
      --from <TIME>        From this time: 2026-11-01, 7d, yesterday
      --json               Print the result as JSON
  -n, --limit <N>          At most n results, up to 100 [default: 10]
      --local              Only read the data on this machine, skip the central server
  -p, --project <PROJECT>  In this project (name or path); defaults to the project of the current folder
      --role <WHO>         Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision, commit, tool; defaults to everything except tool
      --session <SESSION>  Only in this session
      --to <TIME>          Up to the end of this time
  -h, --help               Print this help

Use it when you know the words: names, codes, file names, error messages. Tolerates typos, missing diacritics and an unfinished last word. It does not search by meaning; for a question use kyuc search.

Searches the project of the current folder by default. Passages that match more words come first; between equal matches, decisions, then your own words and commit messages, then what agents said. New messages show up after about 15 seconds. When Meilisearch is not installed, is off, or the service is not running, it searches with SQLite and says so.

Examples:
  kyuc find tailscale serve
  kyuc find "deploi oracel"
  kyuc find --all '"not found" role:user after:1mo'
  kyuc find role:commit invoice
```

### kyuc ask

```text
Answer a question from the history, with refs to the source chat

Usage: kyuc ask [FLAGS] <QUESTION>...

Arguments:
  <QUESTION>...  The question; every kyuc search filter works here

Flags:
      --agent <AGENT>      Only this agent: claude, codex or agy
      --all                In every project
      --file <FILE>        Only sessions that edited this file
      --from <TIME>        From this time: 2026-11-01, 7d, yesterday
  -n, --limit <N>          Answer from at most n chat excerpts [default: 12]
      --local              Only read the data on this machine, skip the central server
  -p, --project <PROJECT>  In this project (name or path); defaults to the project of the current folder
      --role <WHO>         Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision, commit, tool; defaults to everything except tool
      --session <SESSION>  Only in this session
      --to <TIME>          Up to the end of this time
  -h, --help               Print this help

Sends the passages found to ask_command from the config (Claude Haiku by default). It only answers about past work, it does not do new work.

Examples:
  kyuc ask "how did we decide to deploy?"
```

### kyuc show

```text
Open the chat around a ref, or a whole session

Usage: kyuc show [FLAGS] [REF]

Arguments:
  <REF>  claude:75ad04d0#112 is message 112, claude:75ad04d0 is the whole session; ids can be shortened while they stay unique

Flags:
      --current             The Claude Code session running this command
      --format <FORMAT>     View format: prose, steps, full, raw or outline [default: prose]
      --json                Print the result as JSON
      --local               Only read the data on this machine, skip the central server
      --max <CHARACTERS>    Stop before this many characters and print the command for the next page
  -m, --messages <RANGE>    Message range, for example 1-40
      --role <WHO>          Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision, tool
  -w, --width <CHARACTERS>  Cut each message at this many characters
  -h, --help                Print this help

Formats (--format):
  prose    what the user and the agent said
  steps    adds the commands the agent ran, without tool results
  full     adds tool input and output, long parts are cut
  raw      like full but uncut, read again from the agent's original log
  outline  only the requests, decisions and edited files

Examples:
  kyuc show claude:75ad04d0#112
  kyuc show 75ad04d0 --format steps --max 25000
  kyuc show 75ad04d0 --format raw > session.txt
  kyuc show claude:75ad04d0 --format outline
  kyuc show claude:75ad04d0 --role user
  kyuc show claude:75ad04d0 -m 1-40 --format full
```

### kyuc sessions

```text
List sessions, newest first

Usage: kyuc sessions [FLAGS]

Flags:
      --agent <AGENT>      Only this agent: claude, codex or agy
      --all                In every project
      --archived           Only archived sessions
      --children           Include child sessions started by other agents
      --from <TIME>        From this time: 2026-11-01, 7d, yesterday
      --json               Print the result as JSON
  -n, --limit <N>          At most n sessions [default: 30]
      --local              Only read the data on this machine, skip the central server
  -p, --project <PROJECT>  In this project (name or path); defaults to the project of the current folder
      --to <TIME>          Up to the end of this time
  -h, --help               Print this help

Examples:
  kyuc sessions --all --agent codex --from 7d
```

### kyuc tree

```text
Show the session tree: which agent called which

Usage: kyuc tree [FLAGS] [REF]

Arguments:
  <REF>  claude:75ad04d0#112 is message 112, claude:75ad04d0 is the whole session; ids can be shortened while they stay unique

Flags:
      --json   Print the result as JSON
      --local  Only read the data on this machine, skip the central server
  -h, --help   Print this help

Prints from the root session down. Without a ref it uses the current session when run inside Claude Code.
```

### kyuc blame

```text
Show why a line of code exists: what you asked for, what the agent decided

Usage: kyuc blame [FLAGS] <FILE>[:LINE[-LINE]]

Arguments:
  <FILE>  File to look at, relative to the current folder

Flags:
      --format <FORMAT>  View format: outline, prose or full; defaults to prose when lines are given, outline for a whole file
      --json             Print the result as JSON
  -L, --lines <LINES>    The lines to look at, as in git blame -L: 40,60 or 40,+20
      --local            Only read the data on this machine, skip the central server
      --role <WHO>       Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision; with this flag the format is prose
  -h, --help             Print this help

When a line matches something an agent wrote, it points to the exact edit. Otherwise it guesses from the commit time and says so.

Formats (--format):
  outline  each line range with a short request
  prose    grouped by request: your words, the proposal you approved, what the agent said about this code, decisions
  full     like prose, uncut

Examples:
  kyuc blame scripts/ship.sh:28
  kyuc blame -L 40,60 internal/store/store.go
  kyuc blame scripts/ship.sh:28 --role user
  kyuc blame scripts/ship.sh:28 --role agent,decision
  kyuc blame scripts/ship.sh --format prose
```

### kyuc range

```text
Show everything between 2 commits: commits, files, decisions, sessions

Usage: kyuc range [FLAGS] <FROM>[..<TO>]

Arguments:
  <FROM>[..<TO>]  Hash, tag or branch, older commit first; TO defaults to HEAD. <FROM> <TO> works too

Flags:
      --format <FORMAT>     View format: outline, prose or full; defaults to outline, or prose with --role
      --json                Print the result as JSON
      --local               Only read the data on this machine, skip the central server
  -C, --repo <FOLDER>       The git repo folder [default: .]
      --role <WHO>          Only what who said, comma separated: user (you), agent (everything agents said), assistant (only agent replies), decision, tool
  -w, --width <CHARACTERS>  Cut each message at this many characters, with prose and full
  -h, --help                Print this help

Takes the sessions with messages from when commit FROM was written until commit TO landed on the branch: sessions of this project, their child sessions, and sessions of other projects that edited files or committed here. Archived sessions are skipped.

Formats (--format):
  outline  commits, files, decisions, the requests of each session
  prose    adds everything the user and the agents said
  full     adds commands, tool output, and the diff

With --role it prints only the commits and what the chosen side said, without the file list and diff.

Examples:
  kyuc range v0.1.0..v0.2.0
  kyuc range HEAD~5
  kyuc range v0.1.0..v0.2.0 --role user
  kyuc range v0.1.0..v0.2.0 --role agent,decision
  kyuc range a27a3e7..HEAD --format full > between-commits.txt
```

### kyuc web

```text
Open the web page to browse visually

Usage: kyuc web [FLAGS]

Flags:
      --host <ADDRESS>  Address other machines can open, such as the Tailscale or LAN IP of this machine [default: 127.0.0.1]
      --local           Only read the data on this machine, skip the central server
      --no-open         Do not open the browser
      --port <PORT>     Use this port; defaults to a random one that is remembered
  -h, --help            Print this help

Read-only. Once signed in to the central server it shows the data of every machine, while commits and diffs come from the repo on this machine. Shows activity by day, the commit list, everything between 2 commits on a timeline, sessions, decisions, and search. The printed link carries its own key. With --host, only pick a network you trust (Tailscale, LAN), because the connection is plain http.

Examples:
  kyuc web
  kyuc web --host 100.64.0.1
```

### kyuc sql

```text
Run a read-only SQL query on the data of this machine

Usage: kyuc sql [FLAGS] <SQL>

Arguments:
  <SQL>  Tables and views: v_messages, v_decisions, sessions, edits…

Flags:
      --json  Print the result as JSON
  -h, --help  Print this help

An extra function fold(x) compares text without diacritics or case.

Examples:
  kyuc sql "select agent, count(*) from sessions group by 1"
```

## Decisions

### kyuc decide

```text
Record a decision

Usage: kyuc decide [FLAGS] <QUESTION> --choice <CHOICE>

Arguments:
  <QUESTION>  What is being decided, in one line

Flags:
      --choice <CHOICE>     The choice made (required)
      --ref <REF>           Ref of the source chat; defaults to the current session
      --rejected <OPTIONS>  Options rejected and why
      --replaces <ID>       ID of the old decision this replaces
      --why <REASON>        The main reason
  -h, --help                Print this help

Linked to the current chat automatically. Decisions rank higher in search.

Examples:
  kyuc decide "Queue" --choice "NATS" --why "already running" --rejected "Redis: one more service"
```

### kyuc decisions

```text
List decisions still in effect

Usage: kyuc decisions [FLAGS]

Flags:
      --all                In every project
      --json               Print the result as JSON
  -n, --limit <N>          At most n decisions [default: 50]
      --local              Only read the data on this machine, skip the central server
      --old                Include replaced decisions
  -p, --project <PROJECT>  In this project (name or path); defaults to the project of the current folder
      --role <WHO>         Include what who said that led to the decision, comma separated: user (you), agent (everything agents said), assistant (only agent replies)
  -h, --help               Print this help

With --role it also prints what was said that led to each decision.

Examples:
  kyuc decisions --role user
  kyuc decisions --role agent
```

## Manage data

### kyuc project

```text
List, merge, split or rename projects

Usage: kyuc project [FLAGS] [merge|split|rename] ...

Arguments:
  (nothing)                 List projects, suggest merges when they share a git remote
  merge <KEEP> <MERGED>...  Merge the later projects into the first one
  merge --same-name         Merge every project that shares a name; the same name with different git remotes is skipped and reported
  split <PATH>              Split one path back into its own project
  rename <PROJECT> <NAME>   Change the display name

Flags:
      --json       Print the result as JSON
      --same-name  With merge: merge every project that shares a name, unless the git remotes differ
  -h, --help       Print this help

A project is a name, a path on this machine, or host:path of another machine.

Examples:
  kyuc project merge ~/shop server2:/var/www/shop
```

### kyuc config

```text
Remember which folders belong to a project, merged on every machine

Usage: kyuc config [FLAGS] [project [<PROJECT> <FOLDER>...]]

Arguments:
  (nothing)                      Print the current rules
  project <PROJECT> <FOLDER>...  A folder with this name, and everything inside it, always belongs to that project
  project --remove <FOLDER>...   Drop the rule; what is already merged stays, split it with kyuc project split

Flags:
      --json    Print the result as JSON
      --remove  Drop the rules of these folders
  -h, --help    Print this help

Rules cover existing folders and new ones. Names ignore case and accept * and ? (in single quotes). After kyuc login the rules live on the central server and other machines pick them up on their next push.

Examples:
  kyuc config project shop shop-old 'shop-wt*'
  kyuc config project --remove shop-old
```

### kyuc sync

```text
Sync both ways with kyuc on another machine

Usage: kyuc sync [FLAGS] <SSH HOST>

Arguments:
  <SSH HOST>  The ssh host; it needs kyuc installed too

Flags:
  -h, --help  Print this help

Only missing sessions are sent. Deleting and archiving do not spread to the other machine.
```

### kyuc push

```text
Push this machine's history to the central server

Usage: kyuc push [FLAGS] [SSH HOST]

Arguments:
  [SSH HOST]  Defaults to the server from kyuc login; with a host it pushes over ssh, and that machine also needs kyuc

Flags:
  -h, --help  Print this help

One way: only what is missing is sent, the data on this machine stays as it is. After kyuc login the background service pushes new data by itself; set auto_push to false in the config to stop that. A new project with the same name as one on the server is merged into it, unless the git remotes differ.

Examples:
  kyuc push
  kyuc push myserver
```

### kyuc export

```text
Export the data to a .jsonl.gz file

Usage: kyuc export [FLAGS] [FILE]

Arguments:
  [FILE]  Defaults to kyuc-<date time>.jsonl.gz; an existing file is never overwritten

Flags:
      --stdin  Read session ids from stdin, export to stdout
  -h, --help   Print this help
```

### kyuc import

```text
Import an exported file

Usage: kyuc import [FLAGS] <FILE>

Arguments:
  <FILE>  Exported file, or - to read stdin

Flags:
  -h, --help  Print this help

Importing the same file again creates no duplicates.
```

### kyuc archive

```text
Hide a session from search but keep the data

Usage: kyuc archive [FLAGS] <REF>

Arguments:
  <REF>  claude:75ad04d0#112 is message 112, claude:75ad04d0 is the whole session; ids can be shortened while they stay unique

Flags:
  -h, --help  Print this help

Find it again with is:archived or kyuc sessions --archived. Once signed in to the central server it is hidden there too.
```

### kyuc unarchive

```text
Bring an archived session back

Usage: kyuc unarchive [FLAGS] <REF>

Arguments:
  <REF>  claude:75ad04d0#112 is message 112, claude:75ad04d0 is the whole session; ids can be shortened while they stay unique

Flags:
  -h, --help  Print this help
```

### kyuc forget

```text
Preview or permanently delete one session or decision

Usage: kyuc forget [FLAGS] <REF|DECISION ID>

Flags:
      --force  Really delete; without this flag it is only a preview
  -h, --help   Print this help

Without --force it only prints what would be deleted. Once signed in to the central server it deletes on both this machine and the server. The agent's original log is not touched, and a deleted session is not loaded again.
```

### kyuc prune

```text
Preview or permanently delete old sessions

Usage: kyuc prune [FLAGS] <DAYS>d

Arguments:
  <DAYS>d  Delete sessions without new messages in this many days

Flags:
      --force  Really delete; without this flag it is only a preview
  -h, --help   Print this help

Only deletes on this machine, not on the central server. Without --force it only counts the sessions that would be deleted.

Examples:
  kyuc prune 365d
```

### kyuc redact

```text
Redact secrets in stored data again with the current rules

Usage: kyuc redact [FLAGS]

Flags:
  -h, --help  Print this help

Run it after adding redact_extra to the config. It only covers this machine; for data already on the central server, run it there. Redacted parts cannot be restored.
```

## Set up and run

### kyuc status

```text
Show counts, disk use and the state of the background service

Usage: kyuc status [FLAGS]

Flags:
      --json  Print the result as JSON
  -h, --help  Print this help
```

### kyuc install

```text
Connect Claude, Codex, agy and run in the background

Usage: kyuc install [FLAGS]

Flags:
      --agents <AGENTS>  Only these agents, comma separated; defaults to every agent on this machine
      --no-model         Do not download the embedding model and Meilisearch
      --no-service       Do not install the systemd service
  -h, --help             Print this help

Registers the MCP server, installs the kyuc skill (usage guide) and adds a note to each agent's instruction file. Safe to run again.

Examples:
  kyuc install
```

### kyuc login

```text
Register this machine with the central server

Usage: kyuc login [FLAGS] [SERVER]

Arguments:
  [SERVER]  Tailscale machine name or https address; by default it is found on the Tailscale network

Flags:
      --no-push        Do not push the history now; the background service pushes it later
      --token <TOKEN>  Sign in with an existing token; use - to read it from stdin
  -h, --help           Print this help

A machine on the same Tailscale network that the server allows needs no input: the server recognizes it, issues a token, and the token is saved here. From then on every read command, MCP and kyuc web use the data on the server, and new history on this machine is pushed there by itself. Without a connection it reads the data on this machine.

Examples:
  kyuc login
  kyuc login myserver
  kyuc login https://kyuc.example.com --token -
```

### kyuc logout

```text
Revoke the token of this machine and stop using the central server

Usage: kyuc logout [FLAGS]

Flags:
  -h, --help  Print this help

The data on this machine and on the server is kept.
```

### kyuc token

```text
List, create, revoke sign-in tokens of the central server

Usage: kyuc token [FLAGS] [create|revoke] ...

Arguments:
  (empty)        List the machines and browsers that are signed in
  create <NAME>  Create a token for a machine outside the Tailscale network
  revoke <ID>    Revoke it right away, including browsers that signed in with that token

Flags:
      --json  Print the result as JSON
  -h, --help  Print this help

Run it on a signed-in machine or on the server itself.

Examples:
  kyuc token
  kyuc token create ci-machine
  kyuc token revoke 1a2b3c4d
```

### kyuc server

```text
Show, turn on, turn off the central server on this machine

Usage: kyuc server [FLAGS] [on|off]

Flags:
      --allow <ACCOUNTS>  Tailscale accounts that may sign in by themselves, comma separated, tag:NAME also works; defaults to the owner of this machine
  -h, --help              Print this help

Opens kyuc to the Tailscale network over https with tailscale serve, port 7443. Only accounts in --allow can sign in by themselves; other machines need a token.

Examples:
  kyuc server on
  kyuc server on --allow me@example.com
```

### kyuc uninstall

```text
Remove the connections and the background service, keep the data

Usage: kyuc uninstall [FLAGS]

Flags:
  -h, --help  Print this help
```

### kyuc update

```text
Check for or install a new version from GitHub

Usage: kyuc update [FLAGS]

Flags:
      --check  Only check for a new version, do not download
  -h, --help   Print this help

Downloads the latest version, checks its sha256, replaces the binary, reinstalls the guidance for connected agents and restarts the background service. The old version is kept as kyuc.old.
```

### kyuc lang

```text
Show or change the language of kyuc

Usage: kyuc lang [FLAGS] [vi|en]

Arguments:
  [vi|en]  Without a value it prints the current language

Flags:
  -h, --help  Print this help

Until you choose, it follows the machine's language (LANG): Vietnamese or English. KYUC_LANG=vi changes a single command. The web page has its own switch in the sidebar. Afterwards run kyuc install so the agent guidance changes too.

Examples:
  kyuc lang en
  KYUC_LANG=vi kyuc --help
```

### kyuc model

```text
Download the embedding model and Meilisearch, turn on the GPU models

Usage: kyuc model [FLAGS] pull | gpu on | gpu off

Flags:
  -h, --help  Print this help

gpu on downloads the large models (about 12 GB, needs about 16 GB of NVIDIA GPU memory) and uses them to search by meaning and to rerank results.
When this machine is signed in with kyuc login, it also does this work for the central server, so the server needs no GPU. When the GPU machine is off, kyuc goes back to the light model.
gpu off only stops using them; the files are in the gpu folder of the data directory.
```

### kyuc serve

```text
Run the background service in this window

Usage: kyuc serve [FLAGS]

Flags:
  -h, --help  Print this help
```

### kyuc mcp

```text
Run the MCP server over stdio for agents

Usage: kyuc mcp [FLAGS]

Flags:
  -h, --help  Print this help

Once signed in to the central server it reads from there; local: true reads only this machine.
```
