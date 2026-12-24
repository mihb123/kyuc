import { ChevronRightIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { AgentMark } from '@/components/shared/agent'
import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { Message, View } from '@/lib/api-types'
import { clock, count, short } from '@/lib/format'
import { t } from '@/lib/i18n'
import { useLinks } from '@/lib/links'
import { cn } from '@/lib/utils'

function Block({ title, total, children }: { title: string; total: number; children: ReactNode }) {
  if (total === 0) return null
  return (
    <section className="flex min-w-0 flex-col gap-1">
      <h2 className="flex items-baseline gap-2 px-2 font-medium text-[0.8125rem]">
        {title} <span className="font-normal text-muted-foreground text-xs tabular-nums">{count(total)}</span>
      </h2>
      {children}
    </section>
  )
}

const row = 'flex min-w-0 items-baseline gap-2 rounded-md px-2 py-1.5 text-[0.8125rem] text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring pointer-coarse:min-h-10'

export function SessionAside({ view, asks, active, jump }: { view: View; asks: Message[]; active: number; jump: (n: number) => void }) {
  const links = useLinks()
  const files = view.Files ?? []
  const decisions = view.Decisions ?? []
  return (
    <div className="flex min-w-0 flex-col gap-5">
      <Block title={t.session.requests} total={asks.length}>
        <ol className="flex flex-col">
          {asks.map((m) => (
            <li key={m.ID}>
              <button type="button" onClick={() => jump(m.N)} aria-current={active === m.N ? 'true' : undefined} className={cn(row, 'w-full cursor-pointer text-left', active === m.N && 'bg-accent text-foreground')}>
                <span className="shrink-0 text-xs tabular-nums">{clock(m.TS)}</span>
                <span className="line-clamp-2 min-w-0 wrap-anywhere">{short(m.Text, 90)}</span>
              </button>
            </li>
          ))}
        </ol>
      </Block>
      <Block title={t.decisions} total={decisions.length}>
        <ul className="flex flex-col">
          {decisions.map((d) => (
            <li key={d.UID}>
              <button type="button" disabled={d.N <= 0} onClick={() => jump(d.N)} className={cn(row, 'w-full cursor-pointer flex-col gap-0.5 text-left')}>
                <span>{d.Title}</span>
                <span className="line-clamp-2 text-foreground">{d.Choice}</span>
              </button>
            </li>
          ))}
        </ul>
      </Block>
      <Block title={t.childSessions} total={view.Children.length}>
        <ul className="flex flex-col">
          {view.Children.map((s) => (
            <li key={s.UID}>
              <Link to={links.session(s.UID)} className={cn(row, 'items-center')}>
                <AgentMark name={s.Agent} className="size-5" />
                <span className="line-clamp-2 min-w-0 wrap-anywhere">{s.Title || s.UID}</span>
              </Link>
            </li>
          ))}
        </ul>
      </Block>
      <Block title={t.editedFiles} total={files.length}>
        <ul className="flex max-h-72 flex-col overflow-y-auto px-2 text-sm">
          {files.map((path) => (
            <li key={path} title={path} className="truncate py-0.5 font-mono text-muted-foreground text-xs">
              {path.split('/').at(-1)}
            </li>
          ))}
        </ul>
      </Block>
    </div>
  )
}

export function AsideFold({ children }: { children: ReactNode }) {
  return (
    <Collapsible className="rounded-xl border bg-card">
      <CollapsibleTrigger className="flex min-h-11 w-full cursor-pointer items-center gap-2 px-3 text-left font-medium text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring data-panel-open:[&>svg]:rotate-90">
        <ChevronRightIcon className="size-4 text-muted-foreground transition-transform" />
        {t.session.contents}
      </CollapsibleTrigger>
      <CollapsiblePanel>
        <div className="border-t px-1.5 py-3">{children}</div>
      </CollapsiblePanel>
    </Collapsible>
  )
}
