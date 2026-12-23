import { SearchIcon } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { useLinks, usePath } from '@/lib/links'

function SearchBox({ initial }: { initial: string }) {
  const [text, setText] = useState(initial)
  const navigate = useNavigate()
  const links = useLinks()
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (text.trim()) void navigate(links.to('/search', { q: text.trim() }))
  }
  return (
    <search className="min-w-0 flex-1 basis-60 sm:ml-auto sm:max-w-sm">
      <form onSubmit={submit}>
      <InputGroup>
        <InputGroupAddon>
          <SearchIcon />
        </InputGroupAddon>
        <InputGroupInput type="search" enterKeyHint="search" aria-label="Tìm trong lịch sử" placeholder="Tìm trong lịch sử, viết có dấu" value={text} onChange={(e) => setText(e.target.value)} />
      </InputGroup>
      </form>
    </search>
  )
}

export function GlobalSearch() {
  const [params] = useSearchParams()
  const query = usePath() === '/search' ? (params.get('q') ?? '') : ''
  return <SearchBox key={query} initial={query} />
}
