# Web page

## Goal

See the whole history at a glance: what happened each day, which sessions and decisions lie between 2 commits.

## What it does today

`kyuc web` prints a link. Flags: [cli.md](../cli.md#kyuc-web). Once signed in it shows the data of every machine; the page on the [server](server.md) is the same, plus sign-in and a Devices page.

| Page | Shows |
|---|---|
| Every page | Sidebar: project picker, recent sessions, language, light/dark theme. `Ctrl K`: go to a session, page or project, or search the whole history |
| Overview | Numbers, a chart of messages per day by agent, recent sessions, projects and decisions |
| Commits | Select 2 commits to open the range; click a title to see one commit |
| Between 2 commits | Tabs: Story (timeline; requests, commits and decisions in time order), Changed files with diffs, Sessions; [how sessions are picked](range.md#rules-and-notes) |
| Sessions | List by day, filter by agent and title. Inside a session: contents by request, show or hide commands, open child sessions |
| Decisions | Same as `kyuc decisions`, by day |
| Search | Same as `kyuc search`, with matches highlighted and a filter by speaker |

## Code map

- `cmd/kyuc/web.go` — the command, hints when run over ssh
- `internal/web/server.go` — port, key, security headers
- `internal/web/api.go` — the `/api/*` paths
- `internal/app/title.go` — display names for sessions without a title
- `internal/web/schema.go` — generates `web/src/lib/api-types.ts` from Go types
- `web/src/index.css` — colors, fonts, scrollbars
- `web/src/app/` — page frame, project picker, navigation, `Ctrl K` (`palette.tsx`); `web/src/features/<page>/` — each page
- `web/src/components/ui/` — [coss ui](https://coss.com/ui) components (shadcn on Base UI); `components/shared/` — shared parts of kyuc
- `web/src/locales/` — text on the page, [two languages](i18n.md)
- `internal/app/repo.go`, `internal/store/activity.go` — commit list, diffs, numbers by day

## Changing the page

| Task | Command |
|---|---|
| See changes live | `bin/kyuc web`, open the link it prints, then `KYUC_WEB=<link> make web-dev` |
| Change an API return type | `make web-types`; typecheck reports the places in the page that still need the change |
| Add a component | `cd web && npx shadcn@latest add @coss/<name>` |
| Build into the binary | `make build` |
| Lint, typecheck and build like CI | `scripts/check.sh web` |

## Rules and notes

- The port is random the first time, then reused so the link stays the same; if it is busy, another one is chosen.
- It listens only on `127.0.0.1` by default. `--host` is unencrypted http, use it only on a network you trust.
- Only GET is accepted. A missing key returns 401; an unknown host name returns 403 to stop DNS rebinding.
- Text from chats is shown through React and `react-markdown`, never `dangerouslySetInnerHTML`; images in chats show only their name and are not loaded.
- Sessions without a title (all Codex and agy sessions) show their first request; the title filter searches it too. Stored data is not changed.
- The look follows the [Linear](https://www.shadcn.io/design/linear) style; the light version is derived because the original is dark only. Colors come only from the tokens in `index.css`. Fonts must cover Vietnamese characters.
- The CSP forbids inline scripts and style tags. CSS that Base UI injects itself (such as `.base-ui-disable-scrollbar`) must already be in `index.css`, or raw scrollbars appear.
- `go build` works without `make web`, but `kyuc web` then reports that the page is missing.
- Commits and diffs can only be seen with `kyuc web` on a machine that has the repo.
