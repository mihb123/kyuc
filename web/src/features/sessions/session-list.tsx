import { memo } from 'react'
import { Link } from 'react-router'
import { AgentMark } from '@/components/shared/agent'
import { DayRule } from '@/components/shared/page'
import type { Session } from '@/lib/api-types'
import { clock, count, counted, groupByDay, when } from '@/lib/format'
import { t } from '@/lib/i18n'
import { useLinks } from '@/lib/links'
import { cn } from '@/lib/utils'

const SessionRow = memo(function SessionRow({ session: s, grouped }: { session: Session; grouped: boolean }) {
  const links = useLinks()
  const showProject = !links.project
  return (
    <li className="relative flex min-w-0 items-start gap-3 rounded-lg px-2.5 py-2 has-[a:hover]:bg-accent">
      <AgentMark name={s.Agent} />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 sm:flex-row sm:items-baseline sm:gap-4">
        <Link
          to={links.session(s.UID)}
          title={s.Title || s.UID}
          className="line-clamp-2 min-w-0 flex-1 wrap-anywhere text-sm leading-6 outline-none after:absolute after:inset-0 after:rounded-lg focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset sm:line-clamp-1"
        >
          {s.Title || s.UID}
        </Link>
        <span className="flex shrink-0 gap-3 text-[0.8125rem] text-muted-foreground tabular-nums">
          {showProject && <span className="max-w-40 truncate">{s.Project}</span>}
          <span className="sm:w-24 sm:text-right">{counted(t.messageCount, s.Messages)}</span>
        </span>
      </div>
      <time dateTime={new Date(s.UpdatedAt).toISOString()} className={cn('min-w-10 shrink-0 text-right text-muted-foreground text-xs leading-6 tabular-nums', !grouped && 'sm:w-24')}>
        {grouped ? clock(s.UpdatedAt) : when(s.UpdatedAt)}
      </time>
    </li>
  )
})

export function SessionList({ sessions }: { sessions: Session[] }) {
  return (
    <ul className="flex flex-col">
      {sessions.map((s) => (
        <SessionRow key={s.UID} session={s} grouped={false} />
      ))}
    </ul>
  )
}

export function SessionDays({ sessions }: { sessions: Session[] }) {
  return (
    <div className="flex flex-col gap-4">
      {groupByDay(sessions, (s) => s.UpdatedAt).map((group) => (
        <section key={group.key} className="flex flex-col gap-1">
          <DayRule label={group.label} count={count(group.items.length)} />
          <ul className="flex flex-col">
            {group.items.map((s) => (
              <SessionRow key={s.UID} session={s} grouped />
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}
