import { SearchIcon } from 'lucide-react'
import { useState } from 'react'
import { useSearchParams } from 'react-router'
import { AGENTS, agentName } from '@/components/shared/agent'
import { Choice } from '@/components/shared/choice'
import { PageHeader } from '@/components/shared/page'
import { Pager, saveSize, savedSize } from '@/components/shared/pager'
import { Loaded, Nothing } from '@/components/shared/state'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { SessionDays } from '@/features/sessions/session-list'
import { useApi } from '@/hooks/use-api'
import { useDebounced } from '@/hooks/use-debounced'
import { useProjectName } from '@/hooks/use-project-name'
import { counted } from '@/lib/format'
import { t } from '@/lib/i18n'
import { useLinks, useParamSetter } from '@/lib/links'

const agents = [{ value: '', label: t.all }, ...AGENTS.map((a) => ({ value: a as string, label: agentName(a) }))]

export function SessionsPage() {
  const { project } = useLinks()
  const name = useProjectName()
  const [params] = useSearchParams()
  const set = useParamSetter()
  const [size, setSize] = useState(() => savedSize('sessions'))
  const agent = params.get('agent') ?? ''
  const title = params.get('title') ?? ''
  const page = Math.max(1, Number(params.get('page')) || 1)
  const [text, setText] = useState(title)
  useDebounced(text.trim(), title, (next) => set({ title: next, page: undefined }))
  const query = useApi('sessions', { project, agent, title, page, limit: size }, { keep: true })
  const filtered = agent !== '' || title !== ''
  const reset = () => {
    setText('')
    set({ agent: undefined, title: undefined, page: undefined })
  }
  return (
    <>
      <PageHeader title={t.sessions} description={[query.data && counted(t.sessionCount, query.data.total), project ? name : t.anyProject].filter(Boolean).join(', ')} />
      <div className="flex flex-wrap items-center gap-3">
        <Choice label={t.session.byAgent} items={agents} value={agent} onChange={(next) => set({ agent: next, page: undefined })} />
        <InputGroup className="w-full sm:ml-auto sm:w-72">
          <InputGroupAddon>
            <SearchIcon />
          </InputGroupAddon>
          <InputGroupInput type="search" aria-label={t.session.byTitle} placeholder={t.session.byTitle} value={text} onChange={(e) => setText(e.target.value)} />
        </InputGroup>
      </div>
      <Loaded query={query}>
        {({ items, total }) =>
          items.length === 0 ? (
            <Nothing title={t.session.none} hint={filtered ? t.session.noneHint : undefined}>
              {filtered && (
                <Button variant="outline" onClick={reset}>
                  {t.session.clear}
                </Button>
              )}
            </Nothing>
          ) : (
            <>
              <SessionDays sessions={items} />
              <Pager
                page={page}
                size={size}
                total={total}
                onPage={(next) => set({ page: next }, false)}
                onSize={(next) => {
                  setSize(next)
                  saveSize('sessions', next)
                  set({ page: undefined })
                }}
              />
            </>
          )
        }
      </Loaded>
    </>
  )
}
