import { cn } from '@/lib/utils'

const NAMES: Record<string, string> = { claude: 'Claude', codex: 'Codex', agy: 'agy' }
export const AGENTS = ['claude', 'codex', 'agy'] as const

const FILL: Record<string, string> = { claude: 'bg-agent-claude', codex: 'bg-agent-codex', agy: 'bg-agent-agy' }
const BAR: Record<string, string> = {
  claude: 'border-agent-claude bg-agent-claude/20',
  codex: 'border-agent-codex bg-agent-codex/20',
  agy: 'border-agent-agy bg-agent-agy/20',
}

export const agentName = (agent: string): string => NAMES[agent] ?? agent
export const agentFill = (agent: string): string => FILL[agent] ?? 'bg-muted-foreground'
export const agentBar = (agent: string): string => BAR[agent] ?? 'border-muted-foreground bg-muted'

export function Agent({ name, className }: { name: string; className?: string }) {
  return (
    <span className={cn('inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap text-muted-foreground text-sm', className)}>
      <span aria-hidden className={cn('size-2 rounded-full', agentFill(name))} />
      {agentName(name)}
    </span>
  )
}
