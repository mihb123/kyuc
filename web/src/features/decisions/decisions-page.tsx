import { DecisionItem } from '@/components/shared/decision-item'
import { DayRule, PageHeader } from '@/components/shared/page'
import { Loaded, Nothing } from '@/components/shared/state'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import { count, groupByDay } from '@/lib/format'
import { useLinks } from '@/lib/links'

export function DecisionsPage() {
  const { project } = useLinks()
  const name = useProjectName()
  const query = useApi('decisions', { project })
  return (
    <>
      <PageHeader title="Quyết định" description={`${query.data ? `${count(query.data.length)} quyết định, ` : ''}${name || 'mọi dự án'}`} />
      <Loaded query={query}>
        {(items) =>
          items.length > 0 ? (
            <div className="overflow-hidden rounded-lg border bg-card [&>section+section]:border-t">
              {groupByDay(items, (d) => d.CreatedAt).map((group) => (
                <section key={group.key}>
                  <DayRule label={group.label} count={count(group.items.length)} />
                  <ul className="flex flex-col divide-y">
                    {group.items.map((d) => (
                      <li key={d.UID} className="px-4 py-4">
                        <DecisionItem decision={d} />
                      </li>
                    ))}
                  </ul>
                </section>
              ))}
            </div>
          ) : (
            <Nothing title="Chưa có quyết định nào" hint="Agent ghi lại khi bạn chốt một lựa chọn." />
          )
        }
      </Loaded>
    </>
  )
}
