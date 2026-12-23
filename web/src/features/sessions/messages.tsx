import { ChevronRightIcon } from 'lucide-react'
import { memo } from 'react'
import { Markdown } from '@/components/shared/markdown'
import { Badge } from '@/components/ui/badge'
import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { Message } from '@/lib/api-types'
import { short, time } from '@/lib/format'
import { cn } from '@/lib/utils'

const WHO: Record<string, string> = { user: 'Bạn', agent: 'Agent khác', assistant: 'Agent' }
const trigger =
  'group flex w-full min-w-0 cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-left text-sm outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring [&>svg]:size-4 [&>svg]:shrink-0 [&>svg]:transition-transform data-panel-open:[&>svg]:rotate-90'

export type Block = { kind: 'text'; message: Message } | { kind: 'tools'; first: number; messages: Message[] }

export function group(messages: Message[]): Block[] {
  const out: Block[] = []
  for (const message of messages) {
    const last = out.at(-1)
    if (message.Role !== 'tool') out.push({ kind: 'text', message })
    else if (last?.kind === 'tools') last.messages.push(message)
    else out.push({ kind: 'tools', first: message.N, messages: [message] })
  }
  return out
}

function names(messages: Message[]): string {
  const tally = new Map<string, number>()
  for (const m of messages) tally.set(m.Tool, (tally.get(m.Tool) ?? 0) + 1)
  return [...tally].map(([tool, n]) => (n > 1 ? `${tool} ×${n}` : tool)).join(', ')
}

function ToolCall({ message: m, open }: { message: Message; open: boolean }) {
  return (
    <Collapsible defaultOpen={open} id={`n${m.N}`} className="scroll-mt-20">
      <CollapsibleTrigger className={trigger}>
        <ChevronRightIcon />
        <span className="shrink-0 font-medium">{m.Tool}</span>
        {m.Failed && <Badge variant="error">Lỗi</Badge>}
        <code className="truncate text-muted-foreground text-xs">{short(m.Input, 200)}</code>
      </CollapsibleTrigger>
      <CollapsiblePanel>
        <div className="flex flex-col gap-2 px-3 pb-3 pl-9">
          <pre className="max-h-[50dvh] overflow-auto whitespace-pre-wrap break-words rounded-lg border bg-muted p-3 text-xs">{m.Input}</pre>
          {m.Output && <pre className="max-h-[50dvh] overflow-auto whitespace-pre-wrap break-words rounded-lg border p-3 text-muted-foreground text-xs">{m.Output}</pre>}
        </div>
      </CollapsiblePanel>
    </Collapsible>
  )
}

export const ToolGroup = memo(function ToolGroup({ messages, focus }: { messages: Message[]; focus: number }) {
  const failed = messages.filter((m) => m.Failed).length
  const inside = messages.some((m) => m.N === focus)
  return (
    <Collapsible defaultOpen={inside} className={cn('min-w-0 rounded-xl border', inside && 'ring-2 ring-ring')}>
      <CollapsibleTrigger className={trigger}>
        <ChevronRightIcon />
        <span className="shrink-0 tabular-nums">{messages.length} lệnh</span>
        <span className="truncate text-muted-foreground">{names(messages)}</span>
        {failed > 0 && <Badge variant="error">{failed} lỗi</Badge>}
      </CollapsibleTrigger>
      <CollapsiblePanel>
        <div className="flex flex-col divide-y border-t">
          {messages.map((m) => (
            <ToolCall key={m.ID} message={m} open={m.N === focus} />
          ))}
        </div>
      </CollapsiblePanel>
    </Collapsible>
  )
})

export const TextMessage = memo(function TextMessage({ message: m, focused }: { message: Message; focused: boolean }) {
  const asked = m.Role === 'user' || m.Role === 'agent'
  return (
    <article id={`n${m.N}`} className={cn('flex min-w-0 scroll-mt-20 flex-col gap-2 rounded-xl px-4 py-3', asked && 'bg-muted', focused && 'ring-2 ring-ring')}>
      <header className="flex items-center gap-2 text-sm">
        <strong className="font-medium">{WHO[m.Role] ?? m.Role}</strong>
        <span className="text-muted-foreground tabular-nums">
          #{m.N}, {time(m.TS)}
        </span>
      </header>
      <Markdown text={m.Text} />
    </article>
  )
})
