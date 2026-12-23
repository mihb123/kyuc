import { GavelIcon, GitCommitHorizontalIcon } from 'lucide-react'
import { type ReactNode, useMemo } from 'react'
import { Link } from 'react-router'
import { AgentMark, agentName, PersonMark } from '@/components/shared/agent'
import { DecisionItem } from '@/components/shared/decision-item'
import { Panel } from '@/components/shared/page'
import { RefLink } from '@/components/shared/ref-link'
import { Subject } from '@/components/shared/subject'
import type { Decision, Message, RangeCommit, RangeView, Session } from '@/lib/api-types'
import { clock, count, dayLabel, groupByDay, short } from '@/lib/format'
import { useLinks } from '@/lib/links'

type Event =
  | { kind: 'commit'; key: string; at: number; commit: RangeCommit }
  | { kind: 'decision'; key: string; at: number; decision: Decision }
  | { kind: 'ask'; key: string; at: number; message: Message; session: Session }

function events(view: RangeView): Event[] {
  const all: Event[] = [
    ...view.commits.map((commit): Event => ({ kind: 'commit', key: commit.hash, at: commit.at, commit })),
    ...(view.decisions ?? []).map((decision): Event => ({ kind: 'decision', key: decision.UID, at: decision.CreatedAt, decision })),
    ...view.sessions.flatMap((s) => s.messages.filter((m) => m.N >= s.from).map((message): Event => ({ kind: 'ask', key: `m${message.ID}`, at: message.TS, message, session: s.session }))),
  ]
  return all.toSorted((a, b) => a.at - b.at)
}

const node = 'inline-flex size-6 items-center justify-center rounded-md border [&>svg]:size-3.5'

function Ask({ message: m, session: s }: { message: Message; session: Session }) {
  const links = useLinks()
  return (
    <>
      <Link to={links.session(s.UID, m.N)} className="line-clamp-3 text-[0.9375rem] wrap-anywhere outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring">
        {short(m.Text, 400)}
      </Link>
      <span className="text-muted-foreground text-sm">
        {m.Role === 'user' ? 'Bạn nói với' : 'Agent khác giao cho'} {agentName(s.Agent)}, phiên “{short(s.Title || s.UID, 60)}”
      </span>
    </>
  )
}

function Made({ commit: c }: { commit: RangeCommit }) {
  const links = useLinks()
  return (
    <>
      <Link to={links.range(`${c.hash}^`, c.hash)} className="font-medium text-[0.9375rem] wrap-anywhere outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring">
        <Subject text={c.subject} />
      </Link>
      <span className="flex flex-wrap items-baseline gap-x-3 text-muted-foreground text-sm">
        <code className="text-xs">{c.hash}</code>
        <span>{c.author}</span>
        {c.ref ? <RefLink to={c.ref}>{c.guess ? 'Đoạn chat đã commit (đoán theo giờ)' : 'Đoạn chat đã commit'}</RefLink> : <span>Không có agent nào chạy lệnh commit này</span>}
      </span>
    </>
  )
}

function look(event: Event): { mark: ReactNode; body: ReactNode } {
  switch (event.kind) {
    case 'commit':
      return {
        mark: (
          <span title="Commit" className={`${node} border-foreground bg-foreground text-background`}>
            <GitCommitHorizontalIcon aria-hidden />
            <span className="sr-only">Commit</span>
          </span>
        ),
        body: <Made commit={event.commit} />,
      }
    case 'decision':
      return {
        mark: (
          <span title="Quyết định" className={`${node} border-warning bg-warning/20 text-warning-foreground`}>
            <GavelIcon aria-hidden />
            <span className="sr-only">Quyết định</span>
          </span>
        ),
        body: <DecisionItem decision={event.decision} inFeed />,
      }
    case 'ask':
      return { mark: event.message.Role === 'user' ? <PersonMark /> : <AgentMark name="" />, body: <Ask message={event.message} session={event.session} /> }
  }
}

export function Feed({ view }: { view: RangeView }) {
  const days = useMemo(() => groupByDay(events(view), (e) => e.at), [view])
  const total = days.reduce((sum, d) => sum + d.items.length, 0)
  return (
    <Panel title="Diễn biến" count={count(total)} flush>
      {total === 0 && <p className="p-4 text-muted-foreground text-sm">Không có commit, yêu cầu hay quyết định nào trong khoảng này.</p>}
      {days.map((d) => (
        <section key={d.key} className="not-first:border-t">
          <h3 className="px-4 pt-3 font-medium text-muted-foreground text-xs">{dayLabel(d.items[0]?.at ?? 0)}</h3>
          <ol className="flex flex-col py-2">
            {d.items.map((event) => {
              const { mark, body } = look(event)
              return (
                <li key={event.key} className="group/event relative flex min-w-0 gap-3 px-4 py-2.5">
                  <span aria-hidden className="absolute top-0 bottom-0 left-7 w-px bg-border group-first/event:top-3 group-last/event:bottom-auto group-last/event:h-3 sm:left-[5.5rem]" />
                  <time className="w-12 shrink-0 pt-1 font-mono text-muted-foreground text-xs max-sm:hidden">{clock(event.at)}</time>
                  <span className="relative h-6 shrink-0 rounded-md bg-card">{mark}</span>
                  <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <time className="font-mono text-muted-foreground text-xs sm:hidden">{clock(event.at)}</time>
                    {body}
                  </div>
                </li>
              )
            })}
          </ol>
        </section>
      ))}
    </Panel>
  )
}
