import { type ReactElement, type ReactNode, useMemo, useState } from 'react'
import { Link } from 'react-router'
import { AgentMark, agentBar, agentFill, agentName } from '@/components/shared/agent'
import { Panel } from '@/components/shared/page'
import { Toggle } from '@/components/shared/toggle'
import { Button } from '@/components/ui/button'
import { Tooltip, TooltipPopup, TooltipTrigger } from '@/components/ui/tooltip'
import { buildScale, moments, type Scale } from '@/features/range/scale'
import type { RangeSession, RangeView } from '@/lib/api-types'
import { clock, count, day, duration, short, time } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { cn } from '@/lib/utils'

function Hint({ trigger, children }: { trigger: ReactElement; children: ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger render={trigger} />
      <TooltipPopup className="max-w-80">
        <div className="flex flex-col gap-0.5 break-words text-left">{children}</div>
      </TooltipPopup>
    </Tooltip>
  )
}

function Lane({ label, children }: { label: ReactNode; children: ReactNode }) {
  return (
    <li className="grid min-w-0 grid-cols-1 gap-x-5 px-2.5 py-1 md:grid-cols-[17rem_minmax(0,1fr)] md:items-center">
      <div className="min-w-0">{label}</div>
      <div className="relative h-8 min-w-0">{children}</div>
    </li>
  )
}

function SessionLane({ entry, scale }: { entry: RangeSession; scale: Scale }) {
  const links = useLinks()
  const s = entry.session
  const title = s.Title || short(entry.messages[0]?.Text ?? '', 80) || s.UID
  const left = scale.at(entry.first_at)
  const width = Math.max(0, scale.at(entry.last_at) - left)
  const open = links.session(s.UID, entry.from)
  return (
    <Lane
      label={
        <Link to={open} className="flex min-w-0 items-center gap-2 text-[0.8125rem] hover:underline pointer-coarse:min-h-8">
          <AgentMark name={s.Agent} className="size-5" />
          <span className="truncate" title={title}>
            {title}
          </span>
        </Link>
      }
    >
      <Hint
        trigger={
          <Link
            to={open}
            aria-label={`Mở phiên ${title}`}
            className={cn('absolute top-2 h-4 min-w-2 rounded-sm border outline-none focus-visible:ring-2 focus-visible:ring-ring', agentBar(s.Agent))}
            style={{ left: `min(${left}%, calc(100% - 0.5rem))`, width: `${width}%` }}
          />
        }
      >
        <strong className="font-medium">{title}</strong>
        <span>
          {agentName(s.Agent)}, {s.Project}
        </span>
        <span>
          {time(entry.first_at)} đến {time(entry.last_at)} ({duration(entry.last_at - entry.first_at)})
        </span>
      </Hint>
      {entry.messages
        .filter((m) => m.N >= entry.from)
        .map((m) => (
          <Hint
            key={m.ID}
            trigger={
              <Link
                to={links.session(s.UID, m.N)}
                aria-label={`Yêu cầu lúc ${time(m.TS)}`}
                className={cn('absolute top-1 h-6 w-1.5 -translate-x-1/2 rounded-full ring-2 ring-card outline-none focus-visible:ring-ring', agentFill(s.Agent))}
                style={{ left: `${scale.at(m.TS)}%` }}
              />
            }
          >
            <strong className="font-medium">Yêu cầu lúc {time(m.TS)}</strong>
            <span>{short(m.Text, 240)}</span>
          </Hint>
        ))}
    </Lane>
  )
}

const LANES = 10

export function Timeline({ view }: { view: RangeView }) {
  const links = useLinks()
  const [fold, setFold] = useState(true)
  const [all, setAll] = useState(false)
  const lanes = all || view.sessions.length <= LANES + 2 ? view.sessions : view.sessions.slice(0, LANES)
  const points = useMemo(() => moments(view), [view])
  const scale = useMemo(() => buildScale(points, fold), [points, fold])
  const canFold = useMemo(() => buildScale(points, true).folded, [points])
  const sameDay = day(view.start) === day(view.end)
  const decisions = view.decisions ?? []
  return (
    <Panel
      title="Trục thời gian"
      flush
      description="Thanh ngang là phiên chat, vạch đậm là yêu cầu. Phiên lấy theo thời gian nên có thể có phiên không liên quan."
      action={canFold && <Toggle label="Thu gọn lúc nghỉ" checked={fold} onChange={setFold} />}
    >
      <ol className="flex flex-col">
        <Lane label={<span className="text-muted-foreground text-xs">{canFold && fold ? 'Khoảng nghỉ đã thu gọn' : 'Đúng tỉ lệ thời gian'}</span>}>
          {scale.ticks.map((tick, i) => (
            <span
              key={tick.left}
              className={cn(
                'absolute top-2 whitespace-nowrap text-muted-foreground text-xs tabular-nums',
                i > 0 && i < scale.ticks.length - 1 && '-translate-x-1/2 max-sm:hidden',
                i === scale.ticks.length - 1 && '-translate-x-full',
              )}
              style={{ left: `${tick.left}%` }}
            >
              {sameDay ? clock(tick.ms) : `${day(tick.ms).slice(0, 5)} ${clock(tick.ms)}`}
            </span>
          ))}
        </Lane>
        <Lane label={<span className="font-medium text-sm">Commit</span>}>
          {view.commits.map((c) => (
            <Hint
              key={c.hash}
              trigger={
                <Link
                  to={links.range(`${c.hash}^`, c.hash)}
                  aria-label={`Commit ${c.hash}`}
                  className="absolute top-2 size-4 -translate-x-1/2 rounded-full bg-foreground ring-2 ring-card outline-none after:absolute after:-inset-1 focus-visible:ring-ring"
                  style={{ left: `${scale.at(c.at)}%` }}
                />
              }
            >
              <strong className="font-medium">{c.subject}</strong>
              <span>
                {c.hash}, {time(c.at)}
              </span>
            </Hint>
          ))}
        </Lane>
        {decisions.length > 0 && (
          <Lane label={<span className="font-medium text-sm">Quyết định</span>}>
            {decisions.map((d) => (
              <Hint
                key={d.UID}
                trigger={
                  <button
                    type="button"
                    aria-label={`Quyết định ${d.Title}`}
                    className="absolute top-2.5 size-3 -translate-x-1/2 rotate-45 rounded-[2px] bg-warning ring-2 ring-card outline-none focus-visible:ring-ring"
                    style={{ left: `${scale.at(d.CreatedAt)}%` }}
                  />
                }
              >
                <strong className="font-medium">{d.Title}</strong>
                <span>{d.Choice}</span>
                <span>{time(d.CreatedAt)}</span>
              </Hint>
            ))}
          </Lane>
        )}
        {lanes.map((entry) => (
          <SessionLane key={entry.session.UID} entry={entry} scale={scale} />
        ))}
      </ol>
      {lanes.length < view.sessions.length && (
        <div className="border-t p-2 text-center">
          <Button variant="ghost" size="sm" onClick={() => setAll(true)}>
            Hiện thêm {count(view.sessions.length - lanes.length)} phiên
          </Button>
        </div>
      )}
    </Panel>
  )
}
