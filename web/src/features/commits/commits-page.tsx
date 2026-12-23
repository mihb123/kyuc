import { memo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { Lines, PageHeader } from '@/components/shared/page'
import { Pager, saveSize, savedSize } from '@/components/shared/pager'
import { Loaded, Nothing } from '@/components/shared/state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { RangeForm } from '@/features/range/range-form'
import { useApi } from '@/hooks/use-api'
import { useStable } from '@/hooks/use-stable'
import type { Commit } from '@/lib/api-types'
import { count, time } from '@/lib/format'
import { useLinks, useParamSetter } from '@/lib/links'
import { useProjectName } from '@/hooks/use-project-name'
import { cn } from '@/lib/utils'

interface Pick {
  hash: string
  index: number
}

function parsePicks(text: string): Pick[] {
  return text
    .split(',')
    .map((part) => part.split('.'))
    .flatMap(([hash, index]) => (hash && index ? [{ hash, index: Number(index) }] : []))
    .toSorted((a, b) => b.index - a.index)
}

const writePicks = (picks: Pick[]): string => picks.map((p) => `${p.hash}.${p.index}`).join(',')

function toggle(picks: Pick[], pick: Pick): Pick[] {
  if (picks.some((p) => p.hash === pick.hash)) return picks.filter((p) => p.hash !== pick.hash)
  return [...picks.slice(-1), pick]
}

interface RowProps {
  commit: Commit
  index: number
  picked: boolean
  inside: boolean
  onPick: (hash: string, index: number) => void
}

const CommitRow = memo(function CommitRow({ commit: c, index, picked, inside, onPick }: RowProps) {
  const links = useLinks()
  return (
    <li className={cn('flex min-w-0 items-start gap-3 px-4 py-3', inside && 'bg-info/8')}>
      <Checkbox className="mt-0.5" checked={picked} onCheckedChange={() => onPick(c.hash, index)} aria-label={`Chọn commit ${c.hash}`} />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="break-words font-medium">{c.subject}</span>
          {c.refs?.split(', ').map((ref) => (
            <Badge key={ref} variant={ref.startsWith('tag: ') ? 'info' : 'secondary'}>
              {ref.replace('HEAD -> ', '')}
            </Badge>
          ))}
        </div>
        <span className="text-muted-foreground text-sm tabular-nums">
          <code>{c.hash}</code>, {time(c.at)}, {c.author}
        </span>
      </div>
      <div className="flex shrink-0 flex-col items-end gap-1 text-sm">
        <Lines added={count(c.added)} deleted={count(c.deleted)} />
        {c.parents.length > 0 && (
          <Link to={links.range(`${c.hash}^`, c.hash)} className="text-muted-foreground hover:text-foreground hover:underline">
            Chi tiết
          </Link>
        )}
      </div>
    </li>
  )
})

function Selection({ picks, clear }: { picks: Pick[]; clear: () => void }) {
  const links = useLinks()
  const [older, newer] = picks
  if (!older) return null
  return (
    <div className="sticky bottom-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border bg-popover p-3 pl-5 shadow-lg">
      <span className="text-sm">
        {newer ? (
          <>
            {count(older.index - newer.index)} commit, sau <code>{older.hash}</code> đến <code>{newer.hash}</code>
          </>
        ) : (
          <>
            Đã chọn <code>{older.hash}</code>, chọn thêm một commit nữa
          </>
        )}
      </span>
      <div className="flex gap-2">
        <Button variant="ghost" onClick={clear}>
          Bỏ chọn
        </Button>
        {newer && <Button render={<Link to={links.range(older.hash, newer.hash)} />}>Xem khoảng này</Button>}
      </div>
    </div>
  )
}

export function CommitsPage() {
  const { project } = useLinks()
  const name = useProjectName()
  const [params] = useSearchParams()
  const set = useParamSetter()
  const [size, setSize] = useState(() => savedSize('commits'))
  const page = Math.max(1, Number(params.get('page')) || 1)
  const picks = parsePicks(params.get('pick') ?? '')
  const query = useApi('commits', { project, page, limit: size }, { enabled: project !== '' })
  const pick = useStable((hash: string, index: number) => set({ pick: writePicks(toggle(picks, { hash, index })) }))
  if (!project) {
    return (
      <>
        <PageHeader title="Commit" />
        <Nothing title="Chọn một dự án" hint="Mỗi repo có danh sách commit riêng, chọn dự án ở phía trên." />
      </>
    )
  }
  const [older, newer] = picks
  return (
    <>
      <PageHeader title={`Commit của ${name}`} description="Tích 2 commit để xem mọi thứ xảy ra ở giữa">
        <RangeForm from="" to="" />
      </PageHeader>
      <Loaded query={query}>
        {({ items, total }) =>
          items.length === 0 ? (
            <Nothing title="Repo chưa có commit nào" />
          ) : (
            <>
              <ol className="flex flex-col divide-y overflow-hidden rounded-2xl border bg-card">
                {items.map((commit, i) => {
                  const index = (page - 1) * size + i
                  return (
                    <CommitRow
                      key={commit.hash}
                      commit={commit}
                      picked={picks.some((p) => p.hash === commit.hash)}
                      inside={older !== undefined && newer !== undefined && index >= newer.index && index < older.index}
                      index={index}
                      onPick={pick}
                    />
                  )
                })}
              </ol>
              <Selection picks={picks} clear={() => set({ pick: undefined })} />
              <Pager
                page={page}
                size={size}
                total={total}
                onPage={(next) => set({ page: next }, false)}
                onSize={(next) => {
                  setSize(next)
                  saveSize('commits', next)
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
