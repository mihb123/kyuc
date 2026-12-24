import { DecisionItem } from '@/components/shared/decision-item'
import { DayRule, PageHeader } from '@/components/shared/page'
import { Loaded, Nothing } from '@/components/shared/state'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import { count, counted, groupByDay } from '@/lib/format'
import { t } from '@/lib/i18n'
import { useLinks } from '@/lib/links'

export function DecisionsPage() {
  const { project } = useLinks()
  const name = useProjectName()
  const query = useApi('decisions', { project })
  return (
    <>
      <PageHeader title={t.decisions} description={[query.data && counted(t.decision.count, query.data.length), project ? name : t.anyProject].filter(Boolean).join(', ')} />
      <Loaded query={query}>
        {(items) =>
          items.length > 0 ? (
            <div className="flex flex-col gap-4">
              {groupByDay(items, (d) => d.CreatedAt).map((group) => (
                <section key={group.key}>
                  <DayRule label={group.label} count={count(group.items.length)} />
                  <ul className="flex flex-col divide-y">
                    {group.items.map((d) => (
                      <li key={d.UID} className="px-3 py-4">
                        <DecisionItem decision={d} />
                      </li>
                    ))}
                  </ul>
                </section>
              ))}
            </div>
          ) : (
            <Nothing title={t.decision.none} hint={t.decision.noneHint} />
          )
        }
      </Loaded>
    </>
  )
}
