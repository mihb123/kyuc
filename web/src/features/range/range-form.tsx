import { type FormEvent, useState } from 'react'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
    <form onSubmit={submit} className="flex w-full items-center gap-2 sm:w-auto">
      <Input className="min-w-0 flex-1 sm:w-36 sm:flex-none" aria-label="Từ commit, tag hoặc nhánh" placeholder="Từ, ví dụ v0.1.0" required value={start} onChange={(e) => setStart(e.target.value)} />
      <Input className="min-w-0 flex-1 sm:w-36 sm:flex-none" aria-label="Đến commit, tag hoặc nhánh" placeholder="Đến, ví dụ HEAD" value={end} onChange={(e) => setEnd(e.target.value)} />
      <Button type="submit" variant="outline">
        Xem
      </Button>
    </form>
  )
}
