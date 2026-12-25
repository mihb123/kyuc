package main

var refEN = [][2]string{{"<REF>", "claude:75ad04d0#112 is message 112, claude:75ad04d0 is the whole session; ids can be shortened while they stay unique"}}

var english = map[string]help{
	"search": {
		args:   "<QUERY>...",
		short:  "Search chats, commits and decisions",
		params: [][2]string{{"<QUERY>...", "Words to find, \"phrases\", and filters such as agent:claude"}},
		long: `Searches the project of the current folder by default. Passages that match more words come first; decisions, your own words and commit messages rank above what agents said. A query with Vietnamese diacritics is also ranked by meaning; for any other query, passages that are only close in meaning come after the keyword matches. Case does not matter.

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

Put - before a filter to exclude it, for example -agent:codex (time filters cannot be excluded). Quote values that contain spaces: title:"billing page". With filters only and no words, the newest messages are printed first.`,
		examples: []string{`kyuc search "why did we drop squash merge"`, `kyuc search --all '"tailscale" after:3mo'`, `kyuc search 'wrote:scripts/ship.sh#L20-L40'`},
	},
	"find": {
		args:   "<KEYWORDS>...",
		short:  "Fast keyword search with Meilisearch",
		params: [][2]string{{"<KEYWORDS>...", "Words to find, \"phrases\", and every filter of kyuc search"}},
		long: `Use it when you know the words: names, codes, file names, error messages. Tolerates typos, missing diacritics and an unfinished last word. It does not search by meaning; for a question use kyuc search.

Searches the project of the current folder by default. Passages that match more words come first; between equal matches, decisions, then your own words and commit messages, then what agents said. New messages show up after about 15 seconds. When Meilisearch is not installed, is off, or the service is not running, it searches with SQLite and says so.`,
		examples: []string{"kyuc find tailscale serve", `kyuc find "deploi oracel"`, `kyuc find --all '"not found" role:user after:1mo'`, "kyuc find role:commit invoice"},
	},
	"ask": {
		args:     "<QUESTION>...",
		short:    "Answer a question from the history, with refs to the source chat",
		params:   [][2]string{{"<QUESTION>...", "The question; every kyuc search filter works here"}},
		long:     "Sends the passages found to ask_command from the config (Claude Haiku by default). It only answers about past work, it does not do new work.",
		examples: []string{`kyuc ask "how did we decide to deploy?"`},
	},
	"show": {
		args:   "[REF]",
		short:  "Open the chat around a ref, or a whole session",
		params: refEN,
		long: `Formats (--format):
  prose    what the user and the agent said
  steps    adds the commands the agent ran, without tool results
  full     adds tool input and output, long parts are cut
  raw      like full but uncut, read again from the agent's original log
  outline  only the requests, decisions and edited files`,
		examples: []string{"kyuc show claude:75ad04d0#112", "kyuc show 75ad04d0 --format steps --max 25000", "kyuc show 75ad04d0 --format raw > session.txt", "kyuc show claude:75ad04d0 --format outline", "kyuc show claude:75ad04d0 --role user", "kyuc show claude:75ad04d0 -m 1-40 --format full"},
	},
	"sessions": {
		short:    "List sessions, newest first",
		examples: []string{"kyuc sessions --all --agent codex --from 7d"},
	},
	"tree": {
		args:   "[REF]",
		short:  "Show the session tree: which agent called which",
		params: refEN,
		long:   "Prints from the root session down. Without a ref it uses the current session when run inside Claude Code.",
	},
	"blame": {
		args:   "<FILE>[:LINE[-LINE]]",
		short:  "Show why a line of code exists: what you asked for, what the agent decided",
		params: [][2]string{{"<FILE>", "File to look at, relative to the current folder"}},
		long: `When a line matches something an agent wrote, it points to the exact edit. Otherwise it guesses from the commit time and says so.

Formats (--format):
  outline  each line range with a short request
  prose    grouped by request: your words, the proposal you approved, what the agent said about this code, decisions
  full     like prose, uncut`,
		examples: []string{"kyuc blame scripts/ship.sh:28", "kyuc blame -L 40,60 internal/store/store.go", "kyuc blame scripts/ship.sh:28 --role user", "kyuc blame scripts/ship.sh:28 --role agent,decision", "kyuc blame scripts/ship.sh --format prose"},
	},
	"range": {
		args:   "<FROM>[..<TO>]",
		short:  "Show everything between 2 commits: commits, files, decisions, sessions",
		params: [][2]string{{"<FROM>[..<TO>]", "Hash, tag or branch, older commit first; TO defaults to HEAD. <FROM> <TO> works too"}},
		long: `Takes the sessions with messages from when commit FROM was written until commit TO landed on the branch: sessions of this project, their child sessions, and sessions of other projects that edited files or committed here. Archived sessions are skipped.

Formats (--format):
  outline  commits, files, decisions, the requests of each session
  prose    adds everything the user and the agents said
  full     adds commands, tool output, and the diff

With --role it prints only the commits and what the chosen side said, without the file list and diff.`,
		examples: []string{"kyuc range v0.1.0..v0.2.0", "kyuc range HEAD~5", "kyuc range v0.1.0..v0.2.0 --role user", "kyuc range v0.1.0..v0.2.0 --role agent,decision", "kyuc range a27a3e7..HEAD --format full > between-commits.txt"},
	},
	"web": {
		short:    "Open the web page to browse visually",
		long:     "Read-only. Once signed in to the central server it shows the data of every machine, while commits and diffs come from the repo on this machine. Shows activity by day, the commit list, everything between 2 commits on a timeline, sessions, decisions, and search. The printed link carries its own key. With --host, only pick a network you trust (Tailscale, LAN), because the connection is plain http.",
		examples: []string{"kyuc web", "kyuc web --host 100.64.0.1"},
	},
	"sql": {
		args:     "<SQL>",
		short:    "Run a read-only SQL query on the data of this machine",
		params:   [][2]string{{"<SQL>", "Tables and views: v_messages, v_decisions, sessions, edits…"}},
		long:     "An extra function fold(x) compares text without diacritics or case.",
		examples: []string{`kyuc sql "select agent, count(*) from sessions group by 1"`},
	},

	"decide": {
		args:     "<QUESTION> --choice <CHOICE>",
		short:    "Record a decision",
		params:   [][2]string{{"<QUESTION>", "What is being decided, in one line"}},
		long:     "Linked to the current chat automatically. Decisions rank higher in search.",
		examples: []string{`kyuc decide "Queue" --choice "NATS" --why "already running" --rejected "Redis: one more service"`},
	},
	"decisions": {
		short:    "List decisions still in effect",
		long:     "With --role it also prints what was said that led to each decision.",
		examples: []string{"kyuc decisions --role user", "kyuc decisions --role agent"},
	},

	"project": {
		args:  "[merge|split|rename] ...",
		short: "List, merge, split or rename projects",
		params: [][2]string{
			{"(nothing)", "List projects, suggest merges when they share a git remote"},
			{"merge <KEEP> <MERGED>...", "Merge the later projects into the first one"},
			{"merge --same-name", "Merge every project that shares a name; the same name with different git remotes is skipped and reported"},
			{"split <PATH>", "Split one path back into its own project"},
			{"rename <PROJECT> <NAME>", "Change the display name"},
		},
		long:     "A project is a name, a path on this machine, or host:path of another machine.",
		examples: []string{"kyuc project merge ~/shop server2:/var/www/shop"},
	},
	"config": {
		args:  "[project [<PROJECT> <FOLDER>...]]",
		short: "Remember which folders belong to a project, merged on every machine",
		params: [][2]string{
			{"(nothing)", "Print the current rules"},
			{"project <PROJECT> <FOLDER>...", "A folder with this name, and everything inside it, always belongs to that project"},
			{"project --remove <FOLDER>...", "Drop the rule; what is already merged stays, split it with kyuc project split"},
		},
		long:     "Rules cover existing folders and new ones. Names ignore case and accept * and ? (in single quotes). After kyuc login the rules live on the central server and other machines pick them up on their next push.",
		examples: []string{"kyuc config project shop shop-old 'shop-wt*'", "kyuc config project --remove shop-old"},
	},
	"sync": {
		args:   "<SSH HOST>",
		short:  "Sync both ways with kyuc on another machine",
		params: [][2]string{{"<SSH HOST>", "The ssh host; it needs kyuc installed too"}},
		long:   "Only missing sessions are sent. Deleting and archiving do not spread to the other machine.",
	},
	"push": {
		args:     "[SSH HOST]",
		short:    "Push this machine's history to the central server",
		params:   [][2]string{{"[SSH HOST]", "Defaults to the server from kyuc login; with a host it pushes over ssh, and that machine also needs kyuc"}},
		long:     "One way: only what is missing is sent, the data on this machine stays as it is. After kyuc login the background service pushes new data by itself; set auto_push to false in the config to stop that. A new project with the same name as one on the server is merged into it, unless the git remotes differ.",
		examples: []string{"kyuc push", "kyuc push myserver"},
	},
	"export": {
		args:   "[FILE]",
		short:  "Export the data to a .jsonl.gz file",
		params: [][2]string{{"[FILE]", "Defaults to kyuc-<date time>.jsonl.gz; an existing file is never overwritten"}},
	},
	"import": {
		args:   "<FILE>",
		short:  "Import an exported file",
		params: [][2]string{{"<FILE>", "Exported file, or - to read stdin"}},
		long:   "Importing the same file again creates no duplicates.",
	},
	"archive": {
		args:   "<REF>",
		short:  "Hide a session from search but keep the data",
		params: refEN,
		long:   "Find it again with is:archived or kyuc sessions --archived. Once signed in to the central server it is hidden there too.",
	},
	"unarchive": {
		args:   "<REF>",
		short:  "Bring an archived session back",
		params: refEN,
	},
	"forget": {
		args:  "<REF|DECISION ID>",
		short: "Preview or permanently delete one session or decision",
		long:  "Without --force it only prints what would be deleted. Once signed in to the central server it deletes on both this machine and the server. The agent's original log is not touched, and a deleted session is not loaded again.",
	},
	"prune": {
		args:     "<DAYS>d",
		short:    "Preview or permanently delete old sessions",
		params:   [][2]string{{"<DAYS>d", "Delete sessions without new messages in this many days"}},
		long:     "Only deletes on this machine, not on the central server. Without --force it only counts the sessions that would be deleted.",
		examples: []string{"kyuc prune 365d"},
	},
	"redact": {
		short: "Redact secrets in stored data again with the current rules",
		long:  "Run it after adding redact_extra to the config. It only covers this machine; for data already on the central server, run it there. Redacted parts cannot be restored.",
	},

	"status": {short: "Show counts, disk use and the state of the background service"},
	"install": {
		short:    "Connect Claude, Codex, agy and run in the background",
		long:     "Registers the MCP server, installs the kyuc skill (usage guide) and adds a note to each agent's instruction file. Safe to run again.",
		examples: []string{"kyuc install"},
	},
	"login": {
		args:     "[SERVER]",
		short:    "Register this machine with the central server",
		params:   [][2]string{{"[SERVER]", "Tailscale machine name or https address; by default it is found on the Tailscale network"}},
		long:     "A machine on the same Tailscale network that the server allows needs no input: the server recognizes it, issues a token, and the token is saved here. From then on every read command, MCP and kyuc web use the data on the server, and new history on this machine is pushed there by itself. Without a connection it reads the data on this machine.",
		examples: []string{"kyuc login", "kyuc login myserver", "kyuc login https://kyuc.example.com --token -"},
	},
	"logout": {
		short: "Revoke the token of this machine and stop using the central server",
		long:  "The data on this machine and on the server is kept.",
	},
	"token": {
		args:  "[create|revoke] ...",
		short: "List, create, revoke sign-in tokens of the central server",
		params: [][2]string{
			{"(empty)", "List the machines and browsers that are signed in"},
			{"create <NAME>", "Create a token for a machine outside the Tailscale network"},
			{"revoke <ID>", "Revoke it right away, including browsers that signed in with that token"},
		},
		long:     "Run it on a signed-in machine or on the server itself.",
		examples: []string{"kyuc token", "kyuc token create ci-machine", "kyuc token revoke 1a2b3c4d"},
	},
	"server": {
		args:     "[on|off]",
		short:    "Show, turn on, turn off the central server on this machine",
		long:     "Opens kyuc to the Tailscale network over https with tailscale serve, port 7443. Only accounts in --allow can sign in by themselves; other machines need a token.",
		examples: []string{"kyuc server on", "kyuc server on --allow me@example.com"},
	},
	"uninstall": {short: "Remove the connections and the background service, keep the data"},
	"update": {
		short: "Check for or install a new version from GitHub",
		long:  "Downloads the latest version, checks its sha256, replaces the binary, reinstalls the guidance for connected agents and restarts the background service. The old version is kept as kyuc.old.",
	},
	"lang": {
		args:     "[vi|en]",
		short:    "Show or change the language of kyuc",
		params:   [][2]string{{"[vi|en]", "Without a value it prints the current language"}},
		long:     "Until you choose, it follows the machine's language (LANG): Vietnamese or English. KYUC_LANG=vi changes a single command. The web page has its own switch in the sidebar. Afterwards run kyuc install so the agent guidance changes too.",
		examples: []string{"kyuc lang en", "KYUC_LANG=vi kyuc --help"},
	},
	"model": {
		args:  "pull | gpu on | gpu off",
		short: "Download the embedding model and Meilisearch, turn on the GPU models",
		long: `gpu on downloads the large models (about 12 GB, needs about 16 GB of NVIDIA GPU memory) and uses them to search by meaning and to rerank results.
When this machine is signed in with kyuc login, it also does this work for the central server, so the server needs no GPU. When the GPU machine is off, kyuc goes back to the light model.
gpu off only stops using them; the files are in the gpu folder of the data directory.`,
	},
	"serve": {short: "Run the background service in this window"},
	"mcp": {
		short: "Run the MCP server over stdio for agents",
		long:  "Once signed in to the central server it reads from there; local: true reads only this machine.",
	},

	"manifest": {short: "Session list for kyuc sync"},
}
