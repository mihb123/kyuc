import { useMemo } from 'react'
import { AGENTS, Agent, agentFill, agentName } from '@/components/shared/agent'
import { Tooltip, TooltipPopup, TooltipTrigger } from '@/components/ui/tooltip'
import type { Activity } from '@/lib/api-types'
import { count, day } from '@/lib/format'
import { cn } from '@/lib/utils'

interface Column {
  key: string
  label: string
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
    const [d, m, y] = day(at.getTime()).split('/')
    const parts = byDay.get(`${y}-${m}-${d}`) ?? []
    return { key: `${y}-${m}-${d}`, label: day(at.getTime()), parts, total: parts.reduce((sum, p) => sum + p.messages, 0) }
  })
}

export function ActivityChart({ rows, days }: { rows: Activity[]; days: number }) {
  const list = useMemo(() => columns(rows, days), [rows, days])
  const top = Math.max(1, ...list.map((c) => c.total))
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-4">
        {AGENTS.map((name) => (
          <Agent key={name} name={name} />
        ))}
        <span className="text-muted-foreground text-sm tabular-nums">Cao nhất {count(top)} tin một ngày</span>
      </div>
      <div className="flex h-44 items-stretch border-b">
        {list.map((column) => (
          <Tooltip key={column.key}>
            <TooltipTrigger
              aria-label={`${column.label}: ${count(column.total)} tin`}
              className="flex min-w-0 flex-1 flex-col justify-end rounded-t-sm px-px outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
            >
              {column.parts.map((part) => (
                <span key={part.agent} className={cn('block w-full first:rounded-t-xs', agentFill(part.agent))} style={{ height: `${(part.messages / top) * 100}%` }} />
              ))}
            </TooltipTrigger>
            <TooltipPopup>
              <div className="flex flex-col gap-0.5 tabular-nums">
                <strong>{column.label}</strong>
                {column.parts.length === 0 && <span>Không có tin</span>}
                {column.parts.map((part) => (
                  <span key={part.agent}>
                    {agentName(part.agent)}: {count(part.messages)} tin, {count(part.sessions)} phiên
                  </span>
                ))}
              </div>
            </TooltipPopup>
          </Tooltip>
        ))}
      </div>
      <div className="flex justify-between text-muted-foreground text-xs tabular-nums">
        <span>{list[0]?.label}</span>
        <span>Hôm nay</span>
      </div>
    </div>
  )
}
