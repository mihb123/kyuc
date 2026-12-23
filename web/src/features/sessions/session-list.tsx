import { Link } from 'react-router'
import { Agent } from '@/components/shared/agent'
import type { Session } from '@/lib/api-types'
import { count, time } from '@/lib/format'
import { useLinks } from '@/lib/links'

export function SessionList({ sessions }: { sessions: Session[] }) {
  const links = useLinks()
  return (
    <ul className="flex flex-col divide-y *:py-3 *:first:pt-0 *:last:pb-0">
      {sessions.map((s) => (
        <li key={s.UID} className="flex min-w-0 flex-col gap-1">
          <div className="flex min-w-0 items-center justify-between gap-3">
            <Link to={links.session(s.UID)} className="truncate font-medium hover:underline">
              {s.Title || s.UID}
            </Link>
            <Agent name={s.Agent} />
          </div>
          <span className="truncate text-muted-foreground text-sm tabular-nums">
            {time(s.UpdatedAt)}, {s.Project}, {count(s.Messages)} tin
          </span>
        </li>
      ))}
    </ul>
  )
}
