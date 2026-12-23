import { AsteriskIcon, BotIcon, HexagonIcon, type LucideIcon, OrbitIcon, UserRoundIcon } from 'lucide-react'
import { cn } from '@/lib/utils'

export const AGENTS = ['claude', 'codex', 'agy'] as const

interface Look {
  name: string
  icon: LucideIcon
  fill: string
  bar: string
  mark: string
}

const LOOK: Record<string, Look> = {
  claude: { name: 'Claude', icon: AsteriskIcon, fill: 'bg-agent-claude', bar: 'border-agent-claude bg-agent-claude/20', mark: 'border-agent-claude/40 bg-agent-claude/10 text-agent-claude' },
  codex: { name: 'Codex', icon: HexagonIcon, fill: 'bg-agent-codex', bar: 'border-agent-codex bg-agent-codex/20', mark: 'border-agent-codex/40 bg-agent-codex/10 text-agent-codex' },
  agy: { name: 'agy', icon: OrbitIcon, fill: 'bg-agent-agy', bar: 'border-agent-agy bg-agent-agy/20', mark: 'border-agent-agy/40 bg-agent-agy/10 text-agent-agy' },
}
const OTHER: Look = { name: '', icon: BotIcon, fill: 'bg-muted-foreground', bar: 'border-muted-foreground bg-muted', mark: 'bg-muted text-muted-foreground' }

const look = (agent: string): Look => LOOK[agent] ?? OTHER

export const agentName = (agent: string): string => look(agent).name || agent
export const agentFill = (agent: string): string => look(agent).fill
export const agentBar = (agent: string): string => look(agent).bar

const mark = 'inline-flex size-6 shrink-0 items-center justify-center rounded-md border [&>svg]:size-3.5'

export function AgentMark({ name, className }: { name: string; className?: string }) {
  const { icon: Icon, mark: tone } = look(name)
  return (
    <span title={agentName(name) || 'Agent'} className={cn(mark, tone, className)}>
      <Icon aria-hidden />
      <span className="sr-only">{agentName(name) || 'Agent'}</span>
    </span>
  )
}

export function PersonMark({ className }: { className?: string }) {
  return (
    <span aria-hidden className={cn(mark, 'border-primary bg-primary text-primary-foreground', className)}>
      <UserRoundIcon />
    </span>
  )
}

export function Agent({ name, className }: { name: string; className?: string }) {
  return (
    <span className={cn('inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap', className)}>
      <span aria-hidden className={cn('size-2 rounded-full', agentFill(name))} />
      {agentName(name)}
    </span>
  )
}
