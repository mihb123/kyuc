import { ChevronRightIcon, CornerDownRightIcon } from 'lucide-react'
import { memo, type ReactNode, useState } from 'react'
import { AgentMark, agentName, PersonMark } from '@/components/shared/agent'
import { Markdown } from '@/components/shared/markdown'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from '@/components/ui/collapsible'
import { edited, summary, toolName } from '@/features/sessions/tools'
import type { Message } from '@/lib/api-types'
import { clock, day, dayLabel, short, time } from '@/lib/format'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

const LONG = 1800
const TALL = 24
const trigger =
  'flex w-full min-w-0 cursor-pointer items-center gap-2 rounded-md px-2 py-1 text-left text-[0.8125rem] outline-none pointer-coarse:min-h-10 hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring [&>svg:first-child]:size-3.5 [&>svg:first-child]:shrink-0 [&>svg:first-child]:text-muted-foreground [&>svg:first-child]:transition-transform data-panel-open:[&>svg:first-child]:rotate-90'

type Text = { kind: 'text'; message: Message; day: string; lead: boolean }
type Tools = { kind: 'tools'; first: number; messages: Message[] }
export type Block = Text | Tools

export function group(messages: Message[], tools: boolean): Block[] {
  const out: Block[] = []
  let speaker = ''
  let today = ''
  for (const message of messages) {
    const last = out.at(-1)
    if (message.Role === 'tool') {
      if (!tools) continue
      if (last?.kind === 'tools') last.messages.push(message)
      else out.push({ kind: 'tools', first: message.N, messages: [message] })
      continue
    }
    const date = message.TS > 0 ? day(message.TS) : today
    const changed = date !== today
    out.push({ kind: 'text', message, day: changed ? dayLabel(message.TS) : '', lead: changed || message.Role !== speaker || message.Role !== 'assistant' })
    speaker = message.Role
    today = date
  }
  return out
}

function Row({ mark, children }: { mark?: ReactNode; children: ReactNode }) {
  return (
    <div className="grid min-w-0 grid-cols-1 sm:grid-cols-[1.5rem_minmax(0,1fr)] sm:gap-x-3">
      <div className="max-sm:hidden">{mark}</div>
      <div className="min-w-0">{children}</div>
    </div>
  )
}

function ToolCall({ message: m, open }: { message: Message; open: boolean }) {
  return (
    <Collapsible defaultOpen={open} id={`n${m.N}`} className="scroll-mt-20">
      <CollapsibleTrigger className={trigger}>
        <ChevronRightIcon />
        <span className="shrink-0 font-medium">{toolName(m.Tool)}</span>
        {m.Failed && <Badge variant="error">{t.session.failed}</Badge>}
        <code className="min-w-0 truncate text-muted-foreground text-xs">{short(m.Input, 200)}</code>
      </CollapsibleTrigger>
      <CollapsiblePanel>
        <div className="flex flex-col gap-2 py-2 pr-2 pl-7">
          <pre className="max-h-[50dvh] overflow-auto whitespace-pre-wrap rounded-lg border bg-card p-3 text-xs leading-relaxed wrap-anywhere">{m.Input}</pre>
          {m.Output && <pre className="max-h-[50dvh] overflow-auto whitespace-pre-wrap rounded-lg border p-3 text-muted-foreground text-xs leading-relaxed wrap-anywhere">{m.Output}</pre>}
        </div>
      </CollapsiblePanel>
    </Collapsible>
  )
}

export const ToolGroup = memo(function ToolGroup({ messages, focus }: { messages: Message[]; focus: number }) {
  const failed = messages.filter((m) => m.Failed).length
  const inside = messages.some((m) => m.N === focus)
  const files = edited(messages)
  return (
    <Row>
      <Collapsible defaultOpen={inside} className={cn('min-w-0 rounded-md sm:-ml-2', inside && 'ring-2 ring-ring')}>
        <CollapsibleTrigger className={trigger}>
          <ChevronRightIcon />
          <span className="min-w-0 truncate text-muted-foreground">
            {summary(messages)}
            {files.length > 0 && <span className="font-mono text-foreground text-xs"> {files.join(', ')}</span>}
          </span>
          {failed > 0 && <Badge variant="error">{t.session.failedCount(failed)}</Badge>}
        </CollapsibleTrigger>
        <CollapsiblePanel>
          <div className="ml-3.5 flex flex-col border-l pl-2">
            {messages.map((m) => (
              <ToolCall key={m.ID} message={m} open={m.N === focus} />
            ))}
          </div>
        </CollapsiblePanel>
      </Collapsible>
    </Row>
  )
})

interface TextProps {
  message: Message
  agent: string
  day: string
  lead: boolean
  focused: boolean
}

export const TextMessage = memo(function TextMessage({ message: m, agent, day: label, lead, focused }: TextProps) {
  const asked = m.Role !== 'assistant'
  const long = asked && (m.Text.length > LONG || m.Text.split('\n').length > TALL)
  const [open, setOpen] = useState(focused)
  const mine = m.Role === 'user'
  const mark = mine ? <PersonMark /> : asked ? <AgentMark name="" /> : <AgentMark name={agent} />
  const who = mine ? t.you : asked ? t.otherAgent : agentName(agent)
  return (
    <>
      {label && (
        <div className="flex items-center gap-3 text-muted-foreground text-xs">
          <span>{label}</span>
          <span aria-hidden className="h-px flex-1 bg-border" />
        </div>
      )}
      <article id={`n${m.N}`} className={cn('scroll-mt-20 rounded-md', focused && 'outline-2 outline-ring outline-offset-4')}>
        <Row mark={lead && mark}>
          {lead && (
            <header className="mb-1 flex h-6 items-center gap-2 text-sm">
              <span className="sm:hidden">{mark}</span>
              <strong className="font-medium">{who}</strong>
              <time title={`#${m.N}, ${time(m.TS)}`} className="text-muted-foreground text-xs tabular-nums">
                {m.TS > 0 && clock(m.TS)}
              </time>
            </header>
          )}
          <div className={cn('min-w-0 text-[0.9375rem]', asked && 'w-fit max-w-full rounded-xl border bg-card px-3.5 py-2.5')}>
            <div className={cn(long && !open && 'max-h-64 overflow-hidden mask-b-from-60%')}>
              <Markdown text={m.Text} breaks={asked} />
            </div>
            {long && (
              <Button variant="ghost" size="sm" className="mt-1 -ml-2" aria-expanded={open} onClick={() => setOpen(!open)}>
                <CornerDownRightIcon />
                {open ? t.session.less : t.session.more}
              </Button>
            )}
          </div>
        </Row>
      </article>
    </>
  )
})
