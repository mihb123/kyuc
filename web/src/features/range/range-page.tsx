import { ArrowRightIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router'
import { AgentMark } from '@/components/shared/agent'
import { Lines, PageHeader, Stat, Stats } from '@/components/shared/page'
import { RefLink } from '@/components/shared/ref-link'
import { Loaded, Nothing } from '@/components/shared/state'
import { Subject } from '@/components/shared/subject'
import { Tabs, TabsList, TabsPanel, TabsTab } from '@/components/ui/tabs'
import { Feed } from '@/features/range/feed'
import { Files, lines } from '@/features/range/files'
import { RangeForm } from '@/features/range/range-form'
import { Timeline } from '@/features/range/timeline'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import type { RangeSession, RangeView } from '@/lib/api-types'
import { clock, count, counted, short, span } from '@/lib/format'
import { t } from '@/lib/i18n'
import { useLinks, useParamSetter } from '@/lib/links'

const TABS = ['story', 'files', 'sessions']

function SessionItem({ entry }: { entry: RangeSession }) {
  const links = useLinks()
  const s = entry.session
  const files = entry.files ?? []
  return (
    <li className="flex min-w-0 gap-3 px-4 py-4">
      <AgentMark name={s.Agent} className="mt-px" />
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div className="flex min-w-0 flex-col gap-0.5">
          <Link to={links.session(s.UID, entry.from)} className="line-clamp-2 font-medium text-sm wrap-anywhere hover:underline">
            {s.Title || s.UID}
          </Link>
          <span className="flex flex-wrap gap-x-3 text-[0.8125rem] text-muted-foreground tabular-nums">
            <span>{s.Project}</span>
            <span>{span(entry.first_at, entry.last_at)}</span>
            <span>{t.range.messages(entry.from, entry.to)}</span>
            {entry.other_children ? <span>{t.range.moreChildren(entry.other_children)}</span> : null}
            {s.ParentUID && <RefLink to={s.ParentUID}>{t.callerSession}</RefLink>}
          </span>
        </div>
        {entry.messages.length > 0 && (
          <ul className="flex flex-col border-l">
            {entry.messages.map((m) => (
              <li key={m.ID}>
                <Link to={links.session(s.UID, m.N)} className="flex gap-3 rounded-r-md px-3 py-1.5 text-sm hover:bg-accent">
                  <span className="shrink-0 text-muted-foreground text-xs leading-5 tabular-nums">{clock(m.TS)}</span>
                  <span className="min-w-0 wrap-anywhere">
                    {m.N < entry.from && <span className="text-muted-foreground">{t.range.before} </span>}
                    {short(m.Text, 240)}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
        {files.length > 0 && (
          <p className="text-[0.8125rem] text-muted-foreground wrap-anywhere">
            {t.range.edited} <span className="font-mono text-xs">{files.join(', ')}</span>
          </p>
        )}
      </div>
    </li>
  )
}

function TabLabel({ children, total }: { children: ReactNode; total: number }) {
  return (
    <>
      {children} <span className="font-normal text-muted-foreground text-xs tabular-nums">{count(total)}</span>
    </>
  )
}

function RangeBody({ view: v, project }: { view: RangeView; project: string }) {
  const [params] = useSearchParams()
  const set = useParamSetter()
  const tab = TABS.find((name) => name === params.get('tab')) ?? 'story'
  const decisions = v.decisions ?? []
  const asks = v.sessions.reduce((sum, s) => sum + s.messages.filter((m) => m.Role === 'user' && m.N >= s.from).length, 0)
  const added = v.files.reduce((sum, f) => sum + lines(f.added), 0)
  const deleted = v.files.reduce((sum, f) => sum + lines(f.deleted), 0)
  return (
    <>
      <Stats>
        <Stat label={t.commits} value={count(v.commits.length)} />
        <Stat label={counted(t.range.lines, v.files.length)} value={<span className="[&_span]:text-lg sm:[&_span]:text-xl"><Lines added={count(added)} deleted={count(deleted)} /></span>} />
        <Stat label={t.yourRequests} value={count(asks)} />
        <Stat label={t.decisions} value={count(decisions.length)} />
        <Stat label={t.sessions} value={count(v.sessions.length)} />
      </Stats>
      <Tabs value={tab} onValueChange={(next: string) => set({ tab: next === 'story' ? undefined : next })} className="gap-6">
        <div className="scrollbar-none overflow-x-auto overflow-y-hidden border-b pb-px">
          <TabsList variant="underline">
            <TabsTab value="story" className="pointer-coarse:h-10">
              {t.range.story}
            </TabsTab>
            <TabsTab value="files" className="pointer-coarse:h-10">
              <TabLabel total={v.files.length}>{t.range.files}</TabLabel>
            </TabsTab>
            <TabsTab value="sessions" className="pointer-coarse:h-10">
              <TabLabel total={v.sessions.length}>{t.sessions}</TabLabel>
            </TabsTab>
          </TabsList>
        </div>
        <TabsPanel value="story" className="flex min-w-0 flex-col gap-6">
          <Timeline view={v} />
          <Feed view={v} />
        </TabsPanel>
        <TabsPanel value="files" className="min-w-0">
          <Files files={v.files} project={project} range={`${v.from}..${v.to}`} />
        </TabsPanel>
        <TabsPanel value="sessions" className="min-w-0">
          {v.sessions.length > 0 ? (
            <ul className="flex flex-col divide-y rounded-xl border bg-card">
              {v.sessions.map((entry) => (
                <SessionItem key={entry.session.UID} entry={entry} />
              ))}
            </ul>
          ) : (
            <Nothing title={t.range.noSessions} />
          )}
        </TabsPanel>
      </Tabs>
    </>
  )
}

export function RangePage() {
  const [params] = useSearchParams()
  const { project } = useLinks()
  const name = useProjectName()
  const from = params.get('from') ?? ''
  const to = params.get('to') ?? 'HEAD'
  const ready = project !== '' && from !== ''
  const query = useApi('range', { project, range: `${from}..${to}` }, { enabled: ready })
  if (!ready) return <Nothing title={t.range.notPicked} hint={t.range.notPickedHint} />
  const v = query.data
  const only = from === `${to}^` ? v?.commits[0] : undefined
  const heading = only ? (
    <Subject text={only.subject} />
  ) : (
    <span className="flex flex-wrap items-center gap-x-2.5 font-mono text-lg sm:text-xl">
      {from}
      <ArrowRightIcon aria-hidden className="size-5 text-muted-foreground" />
      <span className="sr-only">{t.to}</span>
      {to}
    </span>
  )
  const where = only ? `${only.hash}, ${only.author}, ` : v && (v.from !== from || v.to !== to) ? `${v.from} ${t.to} ${v.to}, ` : ''
  return (
    <>
      <PageHeader title={only ? only.subject : `${from} ${t.to} ${to}`} heading={heading} description={v ? `${where}${name && `${name}, `}${span(v.start, v.end)}` : name}>
        <RangeForm key={`${from}..${to}`} from={from} to={to} />
      </PageHeader>
      <Loaded query={query}>{(view) => <RangeBody view={view} project={project} />}</Loaded>
    </>
  )
}
