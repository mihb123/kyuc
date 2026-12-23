import { memo } from 'react'
import { Link } from 'react-router'
import { AgentMark } from '@/components/shared/agent'
import { DayRule } from '@/components/shared/page'
import type { Session } from '@/lib/api-types'
import { clock, count, groupByDay, when } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { cn } from '@/lib/utils'

const SessionRow = memo(function SessionRow({ session: s, grouped }: { session: Session; grouped: boolean }) {
  const links = useLinks()
  const showProject = !links.project
  return (
    <li className="relative flex min-w-0 items-start gap-3 px-4 py-2.5 has-[a:hover]:bg-accent">
      <AgentMark name={s.Agent} className="mt-px" />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-baseline sm:gap-4">
        <Link
          to={links.session(s.UID)}
          title={s.Title || s.UID}
          className="line-clamp-2 min-w-0 flex-1 wrap-anywhere text-[0.9375rem] outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset sm:line-clamp-1"
        >
          {s.Title || s.UID}
        </Link>
        <span className="flex shrink-0 gap-3 text-muted-foreground text-sm tabular-nums">
          {showProject && <span className="max-w-40 truncate">{s.Project}</span>}
          <span className="sm:w-16 sm:text-right">{count(s.Messages)} tin</span>
        </span>
      </div>
      <time dateTime={new Date(s.UpdatedAt).toISOString()} className={cn('shrink-0 pt-1 text-right font-mono text-muted-foreground text-xs', !grouped && 'sm:w-24')}>
        {grouped ? clock(s.UpdatedAt) : when(s.UpdatedAt)}
      </time>
    </li>
  )
})

export function SessionList({ sessions }: { sessions: Session[] }) {
  return (
    <ul className="flex flex-col divide-y">
      {sessions.map((s) => (
        <SessionRow key={s.UID} session={s} grouped={false} />
      ))}
    </ul>
  )
}

export function SessionDays({ sessions }: { sessions: Session[] }) {
  return (
    <div className="overflow-hidden rounded-lg border bg-card [&>section+section]:border-t">
      {groupByDay(sessions, (s) => s.UpdatedAt).map((group) => (
        <section key={group.key}>
          <DayRule label={group.label} count={count(group.items.length)} />
          <ul className="flex flex-col divide-y">
            {group.items.map((s) => (
              <SessionRow key={s.UID} session={s} grouped />
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
