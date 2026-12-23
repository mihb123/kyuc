import { CheckIcon } from 'lucide-react'
import { Link } from 'react-router'
import { RefLink } from '@/components/shared/ref-link'
import { Badge } from '@/components/ui/badge'
import type { Decision } from '@/lib/api-types'
import { clock, when } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { cn } from '@/lib/utils'

const origin = (d: Decision): string => (d.N > 0 ? `${d.Session}#${d.N}` : d.Session)

export function DecisionItem({ decision: d, inFeed = false }: { decision: Decision; inFeed?: boolean }) {
  return (
    <article className={cn('flex min-w-0 flex-col gap-2 wrap-anywhere', d.ReplacedBy && 'opacity-70')}>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="text-muted-foreground text-sm">{d.Title}</h3>
        {d.ReplacedBy && <Badge variant="warning">Đã thay</Badge>}
      </div>
      <p className="flex gap-2 font-medium">
        <CheckIcon aria-hidden className="mt-1 size-4 shrink-0 text-success-foreground" />
        <span className="min-w-0 max-w-[75ch]">{d.Choice}</span>
      </p>
      {(d.Why || d.Rejected) && (
        <dl className="grid max-w-[80ch] grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 pl-6 text-sm">
          {d.Why && (
            <>
              <dt className="text-muted-foreground">Vì</dt>
              <dd>{d.Why}</dd>
            </>
          )}
          {d.Rejected && (
            <>
              <dt className="text-muted-foreground">Đã loại</dt>
              <dd className="text-muted-foreground">{d.Rejected}</dd>
            </>
          )}
        </dl>
      )}
      <p className="flex flex-wrap gap-x-3 pl-6 text-muted-foreground text-sm">
        {!inFeed && (
          <>
            <span className="font-mono text-xs leading-5">{clock(d.CreatedAt)}</span>
            <span>{d.Project}</span>
          </>
        )}
        {d.Session && <RefLink to={origin(d)}>Mở đoạn chat</RefLink>}
      </p>
    </article>
  )
}

export function DecisionBrief({ decision: d }: { decision: Decision }) {
  const links = useLinks()
  return (
    <li className="relative flex min-w-0 flex-col gap-0.5 px-4 py-3 has-[a:hover]:bg-accent">
      <div className="flex items-baseline justify-between gap-3 text-muted-foreground text-xs">
        <span className="truncate">{d.Title}</span>
        <span className="shrink-0 font-mono">{when(d.CreatedAt)}</span>
      </div>
      {d.Session ? (
        <Link to={links.session(origin(d))} className="line-clamp-2 text-sm outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset">
          {d.Choice}
        </Link>
      ) : (
        <span className="line-clamp-2 text-sm">{d.Choice}</span>
      )}
    </li>
  )
}
