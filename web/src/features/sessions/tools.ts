import type { Message } from '@/lib/api-types'
import { t } from '@/lib/i18n'

const KINDS: { test: RegExp; label: (n: number) => string }[] = [
  { test: /^(bash|run_command|exec|exec_command|shell|repl)$/i, label: t.did.run },
  { test: /^(read|view_file|read_file|list_dir|codegraph_node)$/i, label: t.did.read },
  { test: /^(edit|write|edit_file|write_file|write_to_file|replace_file_content|multi_replace_file_content|apply_patch|notebookedit)$/i, label: t.did.edit },
  { test: /^(grep|glob|grep_search|codegraph_explore|toolsearch)$/i, label: t.did.find },
  { test: /^(webfetch|websearch|search_web|read_url_content)$/i, label: t.did.web },
  { test: /^(agent|task|spawn_agent)$/i, label: t.did.agent },
]

export const toolName = (tool: string): string => tool.replace(/^mcp__(.+?)__(.+)$/, '$1: $2')

export function summary(messages: Message[]): string {
  const tally = KINDS.map(() => 0)
  let other = 0
  for (const m of messages) {
    const kind = KINDS.findIndex((k) => k.test.test(m.Tool))
    if (kind < 0) other++
    else tally[kind] = (tally[kind] ?? 0) + 1
  }
  const parts = KINDS.flatMap((k, i) => (tally[i] ? [k.label(tally[i])] : []))
  if (other > 0) parts.push(t.did.other(other))
  const text = parts.join(', ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function edited(messages: Message[]): string[] {
  const names = messages.flatMap((m) => (m.Edits ?? []).map((e) => e.Path.split('/').at(-1) ?? '')).filter(Boolean)
  return [...new Set(names)]
}
