import { ChevronLeftIcon, ChevronRightIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Select, SelectGroup, SelectItem, SelectPopup, SelectTrigger, SelectValue } from '@/components/ui/select'
import { count } from '@/lib/format'
import { t } from '@/lib/i18n'
import { read, write } from '@/lib/storage'

const SIZES = [25, 50, 100]
const items = SIZES.map((n) => ({ value: n, label: t.pager.perPage(n) }))

export const savedSize = (view: string): number => SIZES.find((n) => String(n) === read(`kyuc:${view}:size`)) ?? 25
export const saveSize = (view: string, size: number): void => write(`kyuc:${view}:size`, String(size))

export interface PagerProps {
  page: number
  size: number
  total: number
  onPage: (page: number) => void
  onSize: (size: number) => void
}

export function Pager({ page, size, total, onPage, onSize }: PagerProps) {
  if (total <= 25) return null
  const pages = Math.max(1, Math.ceil(total / size))
  return (
    <nav aria-label={t.pager.label} className="flex flex-wrap items-center justify-between gap-3">
      <span className="text-muted-foreground text-sm tabular-nums">
        {t.pager.shown(count((page - 1) * size + 1), count(Math.min(total, page * size)), count(total))}
      </span>
      <div className="flex items-center gap-2">
        <Select items={items} value={size} onValueChange={(next) => next !== null && onSize(next)}>
          <SelectTrigger aria-label={t.pager.size} className="w-auto">
            <SelectValue />
          </SelectTrigger>
          <SelectPopup>
            <SelectGroup>
              {items.map((item) => (
                <SelectItem key={item.value} value={item.value}>
                  {item.label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectPopup>
        </Select>
        {pages > 1 && (
          <>
            <Button size="icon" variant="outline" aria-label={t.pager.previous} disabled={page <= 1} onClick={() => onPage(page - 1)}>
              <ChevronLeftIcon />
            </Button>
            <span className="text-sm tabular-nums">
              {page}/{pages}
            </span>
            <Button size="icon" variant="outline" aria-label={t.pager.next} disabled={page >= pages} onClick={() => onPage(page + 1)}>
              <ChevronRightIcon />
            </Button>
          </>
        )}
      </div>
    </nav>
  )
}
