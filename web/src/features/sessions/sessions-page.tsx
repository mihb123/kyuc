import { SearchIcon } from 'lucide-react'
import { memo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { AGENTS, Agent, agentName } from '@/components/shared/agent'
import { PageHeader } from '@/components/shared/page'
import { Pager, saveSize, savedSize } from '@/components/shared/pager'
import { Loaded, Nothing } from '@/components/shared/state'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Select, SelectGroup, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { SessionList } from '@/features/sessions/session-list'
import { useMediaQuery } from '@/hooks/use-media-query'
import { useApi } from '@/hooks/use-api'
import type { Session } from '@/lib/api-types'
import { count, time } from '@/lib/format'
import { useLinks, useParamSetter } from '@/lib/links'
import { useDebounced } from '@/hooks/use-debounced'

const agents = [{ value: '', label: 'Mọi agent' }, ...AGENTS.map((a) => ({ value: a as string, label: agentName(a) }))]

const SessionRow = memo(function SessionRow({ session: s }: { session: Session }) {
  const links = useLinks()
  return (
    <TableRow>
      <TableCell className="truncate leading-normal">
        <Link to={links.session(s.UID)} className="font-medium hover:underline" title={s.Title || s.UID}>
          {s.Title || s.UID}
        </Link>
      </TableCell>
      <TableCell>
        <Agent name={s.Agent} />
      </TableCell>
      <TableCell className="truncate leading-normal">{s.Project}</TableCell>
      <TableCell className="text-right tabular-nums">{count(s.Messages)}</TableCell>
      <TableCell className="text-right tabular-nums">{time(s.UpdatedAt)}</TableCell>
    </TableRow>
  )
})

function SessionTable({ sessions }: { sessions: Session[] }) {
  return (
    <Table variant="card" className="table-fixed">
      <TableHeader>
        <TableRow>
          <TableHead className="w-[42%]">Phiên</TableHead>
          <TableHead>Agent</TableHead>
          <TableHead>Dự án</TableHead>
          <TableHead className="text-right">Số tin</TableHead>
          <TableHead className="w-40 text-right">Tin cuối</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {sessions.map((s) => (
          <SessionRow key={s.UID} session={s} />
        ))}
      </TableBody>
    </Table>
  )
}

export function SessionsPage() {
  const { project } = useLinks()
  const [params] = useSearchParams()
  const set = useParamSetter()
  const wide = useMediaQuery('md')
  const [size, setSize] = useState(() => savedSize('sessions'))
  const agent = params.get('agent') ?? ''
  const title = params.get('title') ?? ''
  const page = Math.max(1, Number(params.get('page')) || 1)
  const [text, setText] = useState(title)
  useDebounced(text.trim(), title, (next) => set({ title: next, page: undefined }))
  const query = useApi('sessions', { project, agent, title, page, limit: size }, { keep: true })
  const active = Number(agent !== '') + Number(title !== '')
  return (
    <>
      <PageHeader title="Phiên chat">
        <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto">
          <InputGroup className="w-full sm:w-64">
            <InputGroupAddon>
              <SearchIcon />
            </InputGroupAddon>
            <InputGroupInput type="search" aria-label="Lọc theo tiêu đề" placeholder="Lọc theo tiêu đề" value={text} onChange={(e) => setText(e.target.value)} />
          </InputGroup>
          <Select items={agents} value={agent} onValueChange={(next) => set({ agent: next ?? '', page: undefined })}>
            <SelectTrigger aria-label="Lọc theo agent" className="w-40">
              <SelectValue />
            </SelectTrigger>
            <SelectPopup>
              <SelectGroup>
                {agents.map((a) => (
                  <SelectItem key={a.value} value={a.value}>
                    {a.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectPopup>
          </Select>
          {active > 0 && (
            <Button
              variant="ghost"
              onClick={() => {
                setText('')
                set({ agent: undefined, title: undefined, page: undefined })
              }}
            >
              Xoá lọc ({active})
            </Button>
          )}
        </div>
      </PageHeader>
      <Loaded query={query}>
        {({ items, total }) =>
          items.length === 0 ? (
            <Nothing title="Không có phiên nào" hint={active > 0 ? 'Thử bỏ bớt bộ lọc.' : undefined} />
          ) : (
            <>
              {wide ? <SessionTable sessions={items} /> : <SessionList sessions={items} />}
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
