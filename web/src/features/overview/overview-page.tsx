import { DecisionList } from '@/components/shared/decision-item'
import { PageHeader, Section, Stat, Stats } from '@/components/shared/page'
import { TextLink } from '@/components/shared/ref-link'
import { Loaded, Nothing } from '@/components/shared/state'
import { ActivityChart } from '@/features/overview/activity-chart'
import { SessionList } from '@/features/sessions/session-list'
import { useApi } from '@/hooks/use-api'
import { count } from '@/lib/format'
import { useLinks } from '@/lib/links'
import { useProjectName } from '@/hooks/use-project-name'

export function OverviewPage() {
  const links = useLinks()
  const project = links.project
  const name = useProjectName()
  const overview = useApi('overview', { project, days: 60 })
  const sessions = useApi('sessions', { project, limit: 8 })
  const decisions = useApi('decisions', { project })
  return (
    <>
      <PageHeader title={name || 'Mọi dự án'} description="Hoạt động của Claude, Codex và agy trên máy này" />
      <Loaded query={overview}>
        {({ summary, activity, days }) => (
          <>
            <Stats>
              <Stat label="Phiên chat" value={count(summary.sessions)} to={links.to('/sessions')} />
              <Stat label="Phiên agent gọi agent" value={count(summary.children)} />
              <Stat label="Yêu cầu của bạn" value={count(summary.requests)} />
              <Stat label="File agent đã sửa" value={count(summary.files)} />
              <Stat label="Quyết định" value={count(summary.decisions)} to={links.to('/decisions')} />
              <Stat label="Tin và lệnh" value={count(summary.messages)} />
            </Stats>
            <Section title={`${days} ngày gần đây`}>
              <ActivityChart rows={activity} days={days} />
            </Section>
          </>
        )}
      </Loaded>
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Section title="Phiên gần đây" action={<TextLink to={links.to('/sessions')}>Xem tất cả</TextLink>}>
          <Loaded query={sessions}>{({ items }) => (items.length > 0 ? <SessionList sessions={items} /> : <Nothing title="Chưa có phiên nào" />)}</Loaded>
        </Section>
        <Section title="Quyết định gần đây" action={<TextLink to={links.to('/decisions')}>Xem tất cả</TextLink>}>
          <Loaded query={decisions}>
            {(items) =>
              items.length > 0 ? <DecisionList decisions={items.slice(0, 5)} /> : <Nothing title="Chưa có quyết định nào" hint="Agent ghi lại khi bạn chốt một lựa chọn." />
            }
          </Loaded>
        </Section>
      </div>
    </>
  )
}
