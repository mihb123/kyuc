import { Link, useSearchParams } from 'react-router'
import { Agent } from '@/components/shared/agent'
import { DecisionList } from '@/components/shared/decision-item'
import { Lines, PageHeader, Section, Stat, Stats } from '@/components/shared/page'
import { RefLink, TextLink } from '@/components/shared/ref-link'
import { Loaded, Nothing } from '@/components/shared/state'
import { Files, lines } from '@/features/range/files'
import { RangeForm } from '@/features/range/range-form'
import { Timeline } from '@/features/range/timeline'
import { useApi } from '@/hooks/use-api'
import type { RangeCommit, RangeSession, RangeView } from '@/lib/api-types'
import { count, short, time } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { useProjectName } from '@/hooks/use-project-name'

function CommitItem({ commit: c }: { commit: RangeCommit }) {
  const links = useLinks()
  return (
    <li className="flex min-w-0 flex-col gap-1">
      <span className="break-words font-medium">{c.subject}</span>
      <span className="text-muted-foreground text-sm tabular-nums">
        <TextLink to={links.range(`${c.hash}^`, c.hash)}>{c.hash}</TextLink>, {time(c.at)}, {c.author}
        {' · '}
        {c.ref ? <RefLink to={c.ref}>{c.guess ? 'Đoạn chat đã commit (đoán theo giờ)' : 'Đoạn chat đã commit'}</RefLink> : 'Không có agent nào chạy lệnh commit này'}
      </span>
    </li>
  )
}

function SessionItem({ entry }: { entry: RangeSession }) {
  const links = useLinks()
  const s = entry.session
  const files = entry.files ?? []
  return (
    <li className="flex min-w-0 flex-col gap-2">
      <div className="flex min-w-0 items-center justify-between gap-3">
        <Link to={links.session(s.UID, entry.from)} className="truncate font-medium hover:underline">
          {s.Title || s.UID}
        </Link>
        <Agent name={s.Agent} />
      </div>
      <span className="text-muted-foreground text-sm tabular-nums">
        {s.Project}, {time(entry.first_at)} đến {time(entry.last_at)}, tin {entry.from} đến {entry.to}
        {entry.other_children ? `, còn ${entry.other_children} phiên con khác` : ''}
        {s.ParentUID && (
          <>
            {' · '}
            <RefLink to={s.ParentUID}>Phiên đã gọi phiên này</RefLink>
          </>
        )}
      </span>
      {entry.messages.length > 0 && (
        <ul className="flex flex-col gap-1">
          {entry.messages.map((m) => (
            <li key={m.ID}>
              <Link to={links.session(s.UID, m.N)} className="flex gap-3 rounded-lg bg-muted px-3 py-2 text-sm hover:bg-accent">
                <span className="shrink-0 text-muted-foreground tabular-nums">#{m.N}</span>
                <span className="min-w-0 break-words">
                  {m.N < entry.from && <span className="text-muted-foreground">(Trước khoảng này) </span>}
                  {short(m.Text, 240)}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
      {files.length > 0 && <p className="break-words text-muted-foreground text-sm">Đã sửa: {files.join(', ')}</p>}
    </li>
  )
}

function RangeBody({ view: v, project }: { view: RangeView; project: string }) {
  const decisions = v.decisions ?? []
  const asks = v.sessions.reduce((sum, s) => sum + s.messages.filter((m) => m.Role === 'user' && m.N >= s.from).length, 0)
  const added = v.files.reduce((sum, f) => sum + lines(f.added), 0)
  const deleted = v.files.reduce((sum, f) => sum + lines(f.deleted), 0)
  return (
    <>
      <Stats>
        <Stat label="Commit" value={count(v.commits.length)} />
        <Stat label={`Dòng, trong ${count(v.files.length)} file`} value={<Lines added={count(added)} deleted={count(deleted)} />} />
        <Stat label="Yêu cầu của bạn" value={count(asks)} />
        <Stat label="Quyết định" value={count(decisions.length)} />
        <Stat label="Phiên chat" value={count(v.sessions.length)} />
      </Stats>
      <Timeline view={v} />
      <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-2">
        <Section title={`Commit (${count(v.commits.length)})`}>
          <ol className="flex flex-col divide-y *:py-3 *:first:pt-0 *:last:pb-0">
            {v.commits.map((c) => (
              <CommitItem key={c.hash} commit={c} />
            ))}
          </ol>
        </Section>
        <Section title={`Quyết định (${count(decisions.length)})`}>
          {decisions.length > 0 ? <DecisionList decisions={decisions} /> : <p className="text-muted-foreground text-sm">Không có quyết định nào được ghi trong khoảng này.</p>}
        </Section>
      </div>
      <Files files={v.files} project={project} range={`${v.from}..${v.to}`} />
      <Section title={`Phiên chat (${count(v.sessions.length)})`}>
        {v.sessions.length > 0 ? (
          <ul className="flex flex-col divide-y *:py-4 *:first:pt-0 *:last:pb-0">
            {v.sessions.map((entry) => (
              <SessionItem key={entry.session.UID} entry={entry} />
            ))}
          </ul>
        ) : (
          <Nothing title="Không có phiên chat nào trong khoảng này" />
        )}
      </Section>
    </>
  )
}

export function RangePage() {
  const [params] = useSearchParams()
  const { project } = useLinks()
  const name = useProjectName()
  const from = params.get('from') ?? ''
  const to = params.get('to') ?? 'HEAD'
  const ready = project !== '' && from !== ''
  const query = useApi('range', { project, range: `${from}..${to}` }, { enabled: ready })
  if (!ready) return <Nothing title="Chưa chọn 2 commit" hint="Chọn dự án, rồi tích 2 commit ở trang Commit." />
  const v = query.data
  return (
    <>
      <PageHeader title={v ? `Giữa ${v.from} và ${v.to}` : `Giữa ${from} và ${to}`} description={v && `${name}, ${time(v.start)} đến ${time(v.end)}`}>
        <RangeForm key={`${from}..${to}`} from={from} to={to} />
      </PageHeader>
      <Loaded query={query}>{(view) => <RangeBody view={view} project={project} />}</Loaded>
    </>
  )
}
