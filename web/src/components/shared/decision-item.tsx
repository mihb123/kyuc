import { RefLink } from '@/components/shared/ref-link'
import { Badge } from '@/components/ui/badge'
import type { Decision } from '@/lib/api-types'
import { time } from '@/lib/format'
import { cn } from '@/lib/utils'

export function DecisionItem({ decision: d }: { decision: Decision }) {
  return (
    <article className={cn('flex min-w-0 flex-col gap-1.5 break-words', d.ReplacedBy && 'opacity-60')}>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="font-medium">{d.Title}</h3>
        {d.ReplacedBy && <Badge variant="warning">Đã thay</Badge>}
      </div>
      <p>{d.Choice}</p>
      {d.Why && <p className="text-muted-foreground text-sm">Vì: {d.Why}</p>}
      {d.Rejected && <p className="text-muted-foreground text-sm">Đã loại: {d.Rejected}</p>}
      <p className="text-muted-foreground text-sm">
        {time(d.CreatedAt)}, {d.Project}
        {d.Session && (
          <>
            {' · '}
            <RefLink to={d.N > 0 ? `${d.Session}#${d.N}` : d.Session}>Mở đoạn chat</RefLink>
          </>
        )}
      </p>
    </article>
  )
}

export function DecisionList({ decisions }: { decisions: Decision[] }) {
  return (
    <ul className="flex flex-col divide-y *:py-4 *:first:pt-0 *:last:pb-0">
      {decisions.map((d) => (
        <li key={d.UID}>
          <DecisionItem decision={d} />
        </li>
      ))}
    </ul>
  )
}
