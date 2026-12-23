import { DecisionList } from '@/components/shared/decision-item'
import { PageHeader, Section } from '@/components/shared/page'
import { Loaded, Nothing } from '@/components/shared/state'
import { useApi } from '@/hooks/use-api'
import { count } from '@/lib/format'
import { useLinks } from '@/lib/links'

export function DecisionsPage() {
  const { project } = useLinks()
  const query = useApi('decisions', { project })
  return (
    <>
      <PageHeader title="Quyết định" description="Đã chọn gì, vì sao, đã loại gì" />
      <Loaded query={query}>
        {(items) =>
          items.length > 0 ? (
            <Section title={`${count(items.length)} quyết định`}>
              <DecisionList decisions={items} />
            </Section>
          ) : (
            <Nothing title="Chưa có quyết định nào" hint="Agent ghi lại khi bạn chốt một lựa chọn." />
          )
        }
      </Loaded>
    </>
  )
}
