import { memo, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { DayRule, Lines, PageHeader } from '@/components/shared/page'
import { Pager, saveSize, savedSize } from '@/components/shared/pager'
import { Loaded, Nothing } from '@/components/shared/state'
import { Subject } from '@/components/shared/subject'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { RangeForm } from '@/features/range/range-form'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import { useStable } from '@/hooks/use-stable'
import type { Commit } from '@/lib/api-types'
import { clock, count, groupByDay } from '@/lib/format'
import { useLinks, useParamSetter } from '@/lib/links'
import { cn } from '@/lib/utils'

interface Pick {
  hash: string
  index: number
}

interface Row {
  commit: Commit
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

function follow(picks: Pick[], items: Commit[], offset: number): Pick[] {
  for (const pick of picks) {
    const at = items.findIndex((c) => c.hash === pick.hash)
    if (at >= 0) return picks.map((p) => ({ ...p, index: p.index + offset + at - pick.index }))
  }
  return picks
}

function toggle(picks: Pick[], pick: Pick): Pick[] {
  if (picks.some((p) => p.hash === pick.hash)) return picks.filter((p) => p.hash !== pick.hash)
  return [...picks.slice(-1), pick]
}

function refNames(refs = ''): { label: string; tag: boolean }[] {
  const all = refs
    .split(', ')
    .filter(Boolean)
    .map((ref) => ref.replace('HEAD -> ', ''))
  return all
    .filter((ref) => ref !== 'HEAD' && !ref.endsWith('/HEAD') && !all.some((other) => ref === `origin/${other}`))
    .map((ref) => ({ label: ref.replace('tag: ', ''), tag: ref.startsWith('tag: ') }))
}

interface RowProps {
  commit: Commit
  index: number
  picked: boolean
  inside: boolean
  above: boolean
  below: boolean
  onPick: (hash: string, index: number) => void
}

const CommitRow = memo(function CommitRow({ commit: c, index, picked, inside, above, below, onPick }: RowProps) {
  const links = useLinks()
  return (
    <li className={cn('relative flex min-w-0 items-stretch pr-4', inside && 'bg-primary/6', !picked && 'has-[a:hover]:bg-accent')}>
      <div className="relative z-1 flex w-12 shrink-0 justify-center pt-3">
        <span aria-hidden className={cn('absolute top-0 h-5 w-px bg-input', above && 'w-0.5 bg-primary')} />
        <span aria-hidden className={cn('absolute top-5 bottom-0 w-px bg-input', below && 'w-0.5 bg-primary')} />
        <Checkbox
          className="rounded-full bg-card dark:not-data-checked:bg-card before:rounded-full after:absolute after:-inset-3 **:data-[slot=checkbox-indicator]:rounded-full"
          checked={picked}
          onCheckedChange={() => onPick(c.hash, index)}
          aria-label={`Chọn commit ${c.hash}`}
        />
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 py-2.5">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          {c.parents.length > 0 ? (
            <Link
              to={links.range(`${c.hash}^`, c.hash)}
              className="min-w-0 font-medium text-[0.9375rem] wrap-anywhere outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset"
            >
              <Subject text={c.subject} />
            </Link>
          ) : (
            <span className="min-w-0 font-medium text-[0.9375rem] wrap-anywhere">
              <Subject text={c.subject} />
            </span>
          )}
          {refNames(c.refs).map((ref) => (
            <Badge key={ref.label} variant={ref.tag ? 'info' : 'secondary'} className="max-w-full font-mono">
              <span className="truncate">{ref.label}</span>
            </Badge>
          ))}
        </div>
        <div className="flex flex-wrap items-baseline gap-x-3 text-muted-foreground text-sm">
          <code className="text-xs">{c.hash}</code>
          <span>{c.author}</span>
          <span className="tabular-nums">{count(c.files)} file</span>
          <Lines added={count(c.added)} deleted={count(c.deleted)} />
        </div>
      </div>
      <time dateTime={new Date(c.at).toISOString()} className="shrink-0 pt-3.5 pl-3 font-mono text-muted-foreground text-xs">
        {clock(c.at)}
      </time>
    </li>
  )
})

function Selection({ picks, clear }: { picks: Pick[]; clear: () => void }) {
  const links = useLinks()
  const [older, newer] = picks
  if (!older) return null
  return (
    <div className="sticky bottom-[calc(1rem+env(safe-area-inset-bottom))] z-10 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-primary/40 bg-popover p-3 pl-4 shadow-lg">
      <span className="text-sm">
        {newer ? (
          <>
            <strong className="font-medium">{count(older.index - newer.index)} commit</strong>, sau <code>{older.hash}</code> đến <code>{newer.hash}</code>
          </>
        ) : (
          <>
            Đã chọn <code>{older.hash}</code>. Chọn thêm một commit nữa.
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
  const query = useApi('commits', { project, page, limit: size }, { enabled: project !== '' })
  const picks = follow(parsePicks(params.get('pick') ?? ''), query.data?.items ?? [], (page - 1) * size)
  const pick = useStable((hash: string, index: number) => set({ pick: writePicks(toggle(picks, { hash, index })) }))
  if (!project) {
    return (
      <>
        <PageHeader title="Commit" />
        <Nothing title="Chọn một dự án" hint="Mỗi repo có danh sách commit riêng. Chọn dự án ở thanh bên hoặc bấm Ctrl K." />
      </>
    )
  }
  const [older, newer] = picks
  const within = (index: number) => older !== undefined && newer !== undefined && index >= newer.index && index <= older.index
  return (
    <>
      <PageHeader title="Commit" description={`${query.data ? `${count(query.data.total)} commit, ` : ''}${name}. Chọn 2 commit để xem mọi thứ ở giữa.`}>
        <RangeForm from="" to="" />
      </PageHeader>
      <Loaded query={query}>
        {({ items, total }) =>
          items.length === 0 ? (
            <Nothing title="Repo chưa có commit nào" />
          ) : (
            <>
              <div className="overflow-hidden rounded-lg border bg-card [&>section+section]:border-t">
                {groupByDay<Row>(
                  items.map((commit, i) => ({ commit, index: (page - 1) * size + i })),
                  (row) => row.commit.at,
                ).map((group) => (
                  <section key={`${group.key}-${group.items[0]?.index}`}>
                    <DayRule label={group.label} count={count(group.items.length)} />
                    <ol className="flex flex-col">
                      {group.items.map(({ commit, index }) => (
                        <CommitRow
                          key={commit.hash}
                          commit={commit}
                          index={index}
                          picked={picks.some((p) => p.hash === commit.hash)}
                          inside={within(index) && index < (older?.index ?? 0)}
                          above={within(index) && within(index - 1)}
                          below={within(index) && within(index + 1)}
                          onPick={pick}
                        />
                      ))}
                    </ol>
                  </section>
                ))}
              </div>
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
