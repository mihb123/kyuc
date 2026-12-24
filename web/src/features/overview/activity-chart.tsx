import { useMemo } from 'react'
import { AGENTS, Agent, agentFill, agentName } from '@/components/shared/agent'
import { Panel } from '@/components/shared/page'
import { Tooltip, TooltipPopup, TooltipTrigger } from '@/components/ui/tooltip'
import { useMediaQuery } from '@/hooks/use-media-query'
import type { Activity } from '@/lib/api-types'
import { count, counted, day, dayKey, dayShort } from '@/lib/format'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

interface Column {
  key: string
  label: string
  short: string
  total: number
  parts: Activity[]
}

function columns(rows: Activity[], days: number): Column[] {
  const byDay = new Map<string, Activity[]>()
  for (const row of rows) byDay.set(row.day, [...(byDay.get(row.day) ?? []), row])
  return Array.from({ length: days }, (_, i) => {
    const at = new Date()
    at.setHours(12, 0, 0, 0)
    at.setDate(at.getDate() - days + 1 + i)
    const key = dayKey(at)
    const parts = byDay.get(key) ?? []
    return { key, label: day(at.getTime()), short: dayShort(at.getTime()), parts, total: parts.reduce((sum, p) => sum + p.messages, 0) }
  })
}

function ceiling(top: number): number {
  const unit = 10 ** Math.floor(Math.log10(top))
  return Math.ceil(top / unit) * unit
}

export function ActivityChart({ rows, days }: { rows: Activity[]; days: number }) {
  const wide = useMediaQuery('sm')
  const shown = wide ? days : Math.min(days, 30)
  const list = useMemo(() => columns(rows, shown), [rows, shown])
  const top = ceiling(Math.max(1, ...list.map((c) => c.total)))
  const step = Math.ceil(shown / (wide ? 6 : 3))
  return (
    <Panel
      title={t.home.chart(shown)}
      action={
        <div className="flex flex-wrap gap-x-4 text-[0.8125rem] text-muted-foreground">
          {AGENTS.map((name) => (
            <Agent key={name} name={name} />
          ))}
        </div>
      }
    >
      <div className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1.5">
        <div aria-hidden className="flex h-44 flex-col justify-between text-right text-muted-foreground text-xs tabular-nums *:-translate-y-1/2 *:last:translate-y-1/2">
          <span>{count(top)}</span>
          <span>{count(top / 2)}</span>
          <span>0</span>
        </div>
        <div className="relative h-44">
          <div aria-hidden className="absolute inset-0 flex flex-col justify-between *:h-px *:bg-border">
            <span />
            <span />
            <span />
          </div>
          <div className="absolute inset-0 flex items-stretch">
            {list.map((column) => (
              <Tooltip key={column.key}>
                <TooltipTrigger
                  tabIndex={-1}
                  aria-label={`${column.label}: ${counted(t.messageCount, column.total)}`}
                  className="flex min-w-0 flex-1 flex-col justify-end px-px outline-none hover:bg-accent sm:px-0.5"
                >
                  {column.parts.map((part) => (
                    <span key={part.agent} className={cn('block w-full first:rounded-t-xs', agentFill(part.agent))} style={{ height: `${(part.messages / top) * 100}%` }} />
                  ))}
                </TooltipTrigger>
                <TooltipPopup>
                  <div className="flex flex-col gap-0.5 tabular-nums">
                    <strong className="font-medium">{column.label}</strong>
                    {column.parts.length === 0 && <span>{t.home.quiet}</span>}
                    {column.parts.map((part) => (
                      <span key={part.agent}>
                        {agentName(part.agent)}: {counted(t.messageCount, part.messages)}, {counted(t.sessionCount, part.sessions)}
                      </span>
                    ))}
                  </div>
                </TooltipPopup>
              </Tooltip>
            ))}
          </div>
        </div>
        <div aria-hidden className="col-start-2 flex text-muted-foreground text-xs tabular-nums">
          {list
            .filter((_, i) => i % step === 0)
            .map((column) => (
              <span key={column.key} className="whitespace-nowrap" style={{ width: `${(step / shown) * 100}%` }}>
                {column.short}
              </span>
            ))}
        </div>
      </div>
    </Panel>
  )
}
