import { Link, useSearchParams } from 'react-router'
import { Agent } from '@/components/shared/agent'
import { PageHeader, Section } from '@/components/shared/page'
import { Loaded, Nothing } from '@/components/shared/state'
import { Badge } from '@/components/ui/badge'
import { useApi } from '@/hooks/use-api'
import type { Result } from '@/lib/api-types'
import { count, time } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { useProjectName } from '@/hooks/use-project-name'

const ROLE: Record<string, string> = { user: 'Bạn', agent: 'Agent khác', assistant: 'Agent', tool: 'Lệnh', decision: 'Quyết định' }

function Hit({ result: r }: { result: Result }) {
  const links = useLinks()
  const title = r.title || (r.role === 'decision' ? 'Mở đoạn chat của quyết định' : r.ref)
  return (
    <li className="flex min-w-0 flex-col gap-1.5">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground text-sm tabular-nums">
        <Badge variant={r.role === 'decision' ? 'warning' : 'secondary'}>{ROLE[r.role] ?? r.role}</Badge>
        {r.agent && <Agent name={r.agent} />}
        <span>
          {time(r.at)}, {r.project}
        </span>
      </div>
      {r.ref ? (
        <Link to={links.session(r.ref)} className="break-words font-medium hover:underline">
          {title}
        </Link>
      ) : (
        <span className="font-medium">{title}</span>
      )}
      <p className="break-words text-sm">{r.snippet}</p>
    </li>
  )
}

export function SearchPage() {
  const [params] = useSearchParams()
  const { project } = useLinks()
  const name = useProjectName()
  const q = params.get('q') ?? ''
  const query = useApi('search', { q, project, limit: 40 }, { enabled: q !== '' })
  if (!q) {
    return (
      <>
        <PageHeader title="Tìm kiếm" />
        <Nothing title="Gõ câu cần tìm ở ô phía trên" hint='Viết có dấu để tìm theo nghĩa. Tên riêng đặt trong ngoặc kép, ví dụ "tailscale".' />
      </>
    )
  }
  return (
    <>
      <PageHeader title={`Kết quả cho “${q}”`} description={name || 'Mọi dự án'} />
      <Loaded query={query}>
        {({ results, note }) =>
          results.length > 0 ? (
            <Section title={`${count(results.length)} đoạn`} description={note || undefined}>
              <ul className="flex flex-col divide-y *:py-4 *:first:pt-0 *:last:pb-0">
                {results.map((r) => (
                  <Hit key={`${r.ref}${r.decision ?? ''}`} result={r} />
                ))}
              </ul>
            </Section>
          ) : (
            <Nothing title="Không có kết quả" hint="Thử cách diễn đạt khác, viết có dấu, hoặc chọn mọi dự án." />
          )
        }
      </Loaded>
    </>
  )
}
