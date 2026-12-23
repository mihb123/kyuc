import { memo, useMemo, useState } from 'react'
import { Failed } from '@/components/shared/state'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useApi } from '@/hooks/use-api'
import { count } from '@/lib/format'
import { cn } from '@/lib/utils'

type Kind = 'add' | 'del' | 'hunk' | 'same'
interface Row {
  id: number
  kind: Kind
  old: number | undefined
  next: number | undefined
  text: string
}

const STEP = 500
const LOOK: Record<Kind, string> = { add: 'bg-success/14 [&>td:nth-child(3)]:text-success-foreground', del: 'bg-destructive/12 [&>td:nth-child(3)]:text-destructive-foreground', hunk: 'bg-muted text-muted-foreground', same: '' }

export function parseDiff(patch: string): Row[] {
  const rows: Row[] = []
  let old = 0
  let next = 0
  let body = false
  for (const line of patch.replace(/\n$/, '').split('\n')) {
    const id = rows.length
    const hunk = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/.exec(line)
    if (hunk) {
      old = Number(hunk[1])
      next = Number(hunk[2])
      body = true
      rows.push({ id, kind: 'hunk', old: undefined, next: undefined, text: line })
    } else if (line.startsWith('diff --git ')) {
      body = false
    } else if (line.startsWith('Binary files ')) {
      rows.push({ id, kind: 'hunk', old: undefined, next: undefined, text: 'File nhị phân, không có diff dạng chữ' })
    } else if (body && line.startsWith('+')) {
      rows.push({ id, kind: 'add', old: undefined, next: next++, text: line.slice(1) })
    } else if (body && line.startsWith('-')) {
      rows.push({ id, kind: 'del', old: old++, next: undefined, text: line.slice(1) })
    } else if (body && line.startsWith(' ')) {
      rows.push({ id, kind: 'same', old: old++, next: next++, text: line.slice(1) })
    }
  }
  return rows
}

const SIGN: Record<Kind, string> = { add: '+', del: '-', hunk: '', same: '' }

const DiffRow = memo(function DiffRow({ row }: { row: Row }) {
  return (
    <tr className={LOOK[row.kind]}>
      <td className="w-px select-none px-2 text-right text-muted-foreground tabular-nums">{row.old}</td>
      <td className="w-px select-none px-2 text-right text-muted-foreground tabular-nums">{row.next}</td>
      <td className="w-px select-none pl-1">{SIGN[row.kind]}</td>
      <td className={cn('whitespace-pre pr-4 pl-1', row.text === '' && 'h-5')}>{row.text}</td>
    </tr>
  )
})

export function Diff({ project, range, path }: { project: string; range: string; path: string }) {
  const query = useApi('diff', { project, range, path })
  const rows = useMemo(() => parseDiff(query.data?.patch ?? ''), [query.data])
  const [shown, setShown] = useState(STEP)
  if (query.isError) return <Failed error={query.error} retry={() => void query.refetch()} />
  if (!query.data) return <Skeleton className="h-32 w-full" />
  if (rows.length === 0) return <p className="p-3 text-muted-foreground text-sm">Chỉ đổi tên hoặc quyền file, không đổi nội dung.</p>
  return (
    <div className="flex flex-col">
      <div className="max-h-[75dvh] overflow-auto">
        <table className="w-full border-collapse font-mono text-xs leading-5">
          <tbody>
            {rows.slice(0, shown).map((row) => (
              <DiffRow key={row.id} row={row} />
            ))}
          </tbody>
        </table>
      </div>
      {rows.length > shown && (
        <Button variant="outline" className="my-3 self-center" onClick={() => setShown(shown + STEP * 4)}>
          Xem tiếp, còn {count(rows.length - shown)} dòng
        </Button>
      )}
    </div>
  )
}
