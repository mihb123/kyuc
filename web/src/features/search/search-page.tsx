import { SearchIcon } from 'lucide-react'
import { type FormEvent, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { AgentMark } from '@/components/shared/agent'
import { Choice } from '@/components/shared/choice'
import { PageHeader } from '@/components/shared/page'
import { Loaded, Nothing } from '@/components/shared/state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import type { Result } from '@/lib/api-types'
import { when } from '@/lib/format'
import { useLinks, useParamSetter } from '@/lib/links'
import { marks, plain } from '@/lib/text'

const ROLE: Record<string, string> = { user: 'Bạn', agent: 'Agent khác', assistant: 'Agent', tool: 'Lệnh', decision: 'Quyết định' }
const LIMIT = 40

function Marked({ text, query }: { text: string; query: string }) {
  const parts = useMemo(() => marks(plain(text), query), [text, query])
  return parts.map((part) =>
    part.hit ? (
      <mark key={part.at} className="rounded-xs bg-warning/25 text-foreground">
        {part.text}
      </mark>
    ) : (
      <span key={part.at}>{part.text}</span>
    ),
  )
}

function Hit({ result: r, query }: { result: Result; query: string }) {
  const links = useLinks()
  const title = r.role === 'decision' ? 'Quyết định đã chốt' : r.title || r.ref
  return (
    <li className="relative flex min-w-0 gap-3 rounded-lg px-2.5 py-3 has-[a:hover]:bg-accent">
      <AgentMark name={r.agent ?? ''} className="mt-px" />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex min-w-0 items-baseline justify-between gap-3">
          {r.ref ? (
            <Link to={links.session(r.ref)} className="line-clamp-1 min-w-0 font-medium text-sm wrap-anywhere outline-none after:absolute after:inset-0 after:rounded-lg focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset">
              {title}
            </Link>
          ) : (
            <span className="font-medium text-sm">{title}</span>
          )}
          <span className="shrink-0 text-muted-foreground text-xs tabular-nums">{when(r.at)}</span>
        </div>
        <p className="text-body text-sm leading-relaxed wrap-anywhere">
          <Marked text={r.snippet} query={query} />
        </p>
        <div className="flex flex-wrap items-center gap-2 text-muted-foreground text-xs">
          <Badge variant={r.role === 'decision' ? 'warning' : r.role === 'user' ? 'info' : 'secondary'}>{ROLE[r.role] ?? r.role}</Badge>
          <span>{r.project}</span>
        </div>
      </div>
    </li>
  )
}

function Results({ results, note, query }: { results: Result[]; note: string; query: string }) {
  const [role, setRole] = useState('')
  const roles = [...new Set(results.map((r) => r.role))]
  const current = roles.includes(role) ? role : ''
  const shown = current ? results.filter((r) => r.role === current) : results
  const items = [
    { value: '', label: 'Tất cả', count: results.length },
    ...roles.map((r) => ({ value: r, label: ROLE[r] ?? r, count: results.filter((x) => x.role === r).length })),
  ]
  return (
    <div className="flex flex-col gap-3">
      {roles.length > 1 && <Choice label="Lọc theo người nói" items={items} value={current} onChange={setRole} />}
      {note && <p className="text-muted-foreground text-sm first-letter:uppercase">{note}</p>}
      <ul className="flex flex-col">
        {shown.map((r) => (
          <Hit key={`${r.ref}${r.decision ?? ''}`} result={r} query={query} />
        ))}
      </ul>
      {results.length === LIMIT && <p className="text-muted-foreground text-sm">Chỉ hiện {LIMIT} đoạn khớp nhất. Thêm từ khoá để thu hẹp.</p>}
    </div>
  )
}

function SearchForm({ initial }: { initial: string }) {
  const [text, setText] = useState(initial)
  const set = useParamSetter()
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (text.trim()) set({ q: text.trim() }, false)
  }
  return (
    <search>
      <form onSubmit={submit} className="flex gap-2">
        <InputGroup>
          <InputGroupAddon>
            <SearchIcon />
          </InputGroupAddon>
          <InputGroupInput type="search" size="lg" enterKeyHint="search" aria-label="Tìm trong lịch sử" placeholder="Ví dụ: vì sao chọn SQLite" value={text} onChange={(e) => setText(e.target.value)} />
        </InputGroup>
        <Button type="submit" size="lg">
          Tìm
        </Button>
      </form>
    </search>
  )
}

export function SearchPage() {
  const [params] = useSearchParams()
  const { project } = useLinks()
  const name = useProjectName()
  const q = params.get('q') ?? ''
  const query = useApi('search', { q, project, limit: LIMIT }, { enabled: q !== '' })
  return (
    <>
      <PageHeader title="Tìm kiếm" description={project && !name ? '…' : `Trong ${name || 'mọi dự án'}`} />
      <SearchForm key={q} initial={q} />
      {q ? (
        <Loaded query={query}>
          {({ results, note }) =>
            results.length > 0 ? (
              <Results key={q} results={results} note={note} query={q} />
            ) : (
              <Nothing title="Không có kết quả" hint="Thử cách diễn đạt khác, viết có dấu, hoặc chọn mọi dự án." />
            )
          }
        </Loaded>
      ) : (
        <Nothing title="Tìm lại điều đã nói" hint='Viết có dấu để tìm theo nghĩa. Tên riêng đặt trong ngoặc kép, ví dụ "tailscale".' />
      )}
    </>
  )
}
