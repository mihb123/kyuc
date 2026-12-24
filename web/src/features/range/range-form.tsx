import { type FormEvent, useState } from 'react'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { t } from '@/lib/i18n'
import { useLinks } from '@/lib/links'

export function RangeForm({ from, to }: { from: string; to: string }) {
  const links = useLinks()
  const navigate = useNavigate()
  const [start, setStart] = useState(from)
  const [end, setEnd] = useState(to)
  const submit = (event: FormEvent) => {
    event.preventDefault()
    void navigate(links.range(start.trim(), end.trim() || 'HEAD'))
  }
  return (
    <form onSubmit={submit} aria-label={t.range.form} className="flex w-full items-center gap-2 sm:w-auto">
      <Input className="min-w-0 flex-1 font-mono sm:w-32 sm:flex-none" aria-label={t.range.from} placeholder={t.range.fromExample} required value={start} onChange={(e) => setStart(e.target.value)} />
      <Input className="min-w-0 flex-1 font-mono sm:w-32 sm:flex-none" aria-label={t.range.to} placeholder={t.range.toExample} value={end} onChange={(e) => setEnd(e.target.value)} />
      <Button type="submit" variant="outline">
        {t.range.submit}
      </Button>
    </form>
  )
}
