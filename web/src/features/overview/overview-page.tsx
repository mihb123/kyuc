import { Link } from 'react-router'
import { DecisionBrief } from '@/components/shared/decision-item'
import { PageHeader, Panel, Stat, Stats } from '@/components/shared/page'
import { TextLink } from '@/components/shared/ref-link'
import { Loaded, Nothing } from '@/components/shared/state'
import { ActivityChart } from '@/features/overview/activity-chart'
import { SessionList } from '@/features/sessions/session-list'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import type { ProjectItem } from '@/lib/api-types'
import { count, day, when } from '@/lib/format'
import { url, useLinks } from '@/lib/links'

function ProjectRow({ project: p }: { project: ProjectItem }) {
  return (
    <li className="relative flex min-w-0 items-baseline gap-3 px-4 py-2.5 has-[a:hover]:bg-accent">
      <Link
        to={url('/', { p: p.uid })}
        className="min-w-0 flex-1 truncate text-[0.9375rem] outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
      >
        {p.name}
      </Link>
      <span className="shrink-0 text-muted-foreground text-sm tabular-nums">{count(p.sessions)} phiên</span>
      <span className="w-22 shrink-0 text-right font-mono text-muted-foreground text-xs">{when(p.last_at)}</span>
    </li>
  )
}

export function OverviewPage() {
  const links = useLinks()
  const project = links.project
  const name = useProjectName()
  const overview = useApi('overview', { project, days: 60 })
  const sessions = useApi('sessions', { project, limit: 10 })
  const decisions = useApi('decisions', { project })
  const projects = useApi('projects', {}, { enabled: project === '' })
  const since = overview.data?.summary.since ?? 0
  return (
    <>
      <PageHeader title={name || 'Mọi dự án'} description={since > 0 ? `Lịch sử từ ${day(since)} đến nay` : 'Lịch sử chat của Claude, Codex và agy'} />
      <Loaded query={overview}>
        {({ summary, activity, days }) => (
          <>
            <Stats>
              <Stat label="Phiên chat" value={count(summary.sessions)} to={links.to('/sessions')} />
              <Stat label="Yêu cầu của bạn" value={count(summary.requests)} />
              <Stat label="Quyết định" value={count(summary.decisions)} to={links.to('/decisions')} />
              <Stat label="File đã sửa" value={count(summary.files)} />
              <Stat label="Agent gọi agent" value={count(summary.children)} />
              <Stat label="Tin và lệnh" value={count(summary.messages)} />
            </Stats>
            <ActivityChart rows={activity} days={days} />
          </>
        )}
      </Loaded>
      <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <Panel title="Phiên gần đây" flush action={<TextLink to={links.to('/sessions')}>Xem tất cả</TextLink>}>
          <Loaded query={sessions}>{({ items }) => (items.length > 0 ? <SessionList sessions={items} /> : <Nothing title="Chưa có phiên nào" />)}</Loaded>
        </Panel>
        <div className="flex min-w-0 flex-col gap-6">
          {!project && (
            <Panel title="Dự án vừa làm" flush>
              <Loaded query={projects}>
                {(items) => (
                  <ul className="flex flex-col divide-y">
                    {items
                      .toSorted((a, b) => b.last_at - a.last_at)
                      .slice(0, 5)
                      .map((p) => (
                        <ProjectRow key={p.uid} project={p} />
                      ))}
                  </ul>
                )}
              </Loaded>
            </Panel>
          )}
          <Panel title="Quyết định gần đây" flush action={<TextLink to={links.to('/decisions')}>Xem tất cả</TextLink>}>
            <Loaded query={decisions}>
              {(items) =>
                items.length > 0 ? (
                  <ul className="flex flex-col divide-y">
                    {items.slice(0, project ? 6 : 4).map((d) => (
                      <DecisionBrief key={d.UID} decision={d} />
                    ))}
                  </ul>
                ) : (
                  <Nothing title="Chưa có quyết định nào" hint="Agent ghi lại khi bạn chốt một lựa chọn." />
                )
              }
            </Loaded>
          </Panel>
        </div>
      </div>
    </>
  )
}
