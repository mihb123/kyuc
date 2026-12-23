import type { Message } from '@/lib/api-types'

const KINDS: { test: RegExp; label: (n: number) => string }[] = [
  { test: /^(bash|run_command|exec|exec_command|shell|repl)$/i, label: (n) => `chạy ${n} lệnh` },
  { test: /^(read|view_file|read_file|list_dir|codegraph_node)$/i, label: (n) => `đọc ${n} lần` },
  { test: /^(edit|write|edit_file|write_file|write_to_file|replace_file_content|multi_replace_file_content|apply_patch|notebookedit)$/i, label: (n) => `sửa ${n} lần` },
  { test: /^(grep|glob|grep_search|codegraph_explore|toolsearch)$/i, label: (n) => `tìm ${n} lần` },
  { test: /^(webfetch|websearch|search_web|read_url_content)$/i, label: (n) => `tra web ${n} lần` },
  { test: /^(agent|task|spawn_agent)$/i, label: (n) => `gọi ${n} agent` },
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
  if (other > 0) parts.push(`dùng ${other} công cụ khác`)
  const text = parts.join(', ')
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function edited(messages: Message[]): string[] {
  const names = messages.flatMap((m) => (m.Edits ?? []).map((e) => e.Path.split('/').at(-1) ?? '')).filter(Boolean)
  return [...new Set(names)]
}
