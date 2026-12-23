import { useInfiniteQuery } from '@tanstack/react-query'
import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { Agent } from '@/components/shared/agent'
import { PageHeader, Section } from '@/components/shared/page'
import { RefLink } from '@/components/shared/ref-link'
import { Failed, Loading, Nothing } from '@/components/shared/state'
import { Toggle } from '@/components/shared/toggle'
import { Button } from '@/components/ui/button'
import { group, TextMessage, ToolGroup } from '@/features/sessions/messages'
import { SessionList } from '@/features/sessions/session-list'
import { call } from '@/lib/api'
import { count, time } from '@/lib/format'

const PAGE = 150
interface Span {
  from: number
  to: number
}

function useChat(ref: string, focus: number) {
  const first = Math.max(1, focus - 10)
  return useInfiniteQuery({
    queryKey: ['session', ref, first],
    queryFn: ({ pageParam, signal }) => call('session', { ref, from: pageParam.from, to: pageParam.to }, signal),
    initialPageParam: { from: first, to: first + PAGE - 1 } as Span,
    getNextPageParam: (last, _pages, span): Span | undefined => (span.to < last.Session.Messages ? { from: span.to + 1, to: span.to + PAGE } : undefined),
    getPreviousPageParam: (_first, _pages, span): Span | undefined => (span.from > 1 ? { from: Math.max(1, span.from - PAGE), to: span.from - 1 } : undefined),
    enabled: ref !== '',
  })
}

function Chat({ uid, focus }: { uid: string; focus: number }) {
  const query = useChat(uid, focus)
  const [tools, setTools] = useState(true)
  const blocks = useMemo(() => group((query.data?.pages ?? []).flatMap((p) => p.Messages)), [query.data])
  const ready = query.isSuccess
  useEffect(() => {
    if (ready && focus > 0) document.getElementById(`n${focus}`)?.scrollIntoView({ block: 'start' })
  }, [ready, focus])

  const head = query.data?.pages[0]
  if (query.isError && !head) return <Failed error={query.error} retry={() => void query.refetch()} />
  if (!head) return <Loading />
  const s = head.Session
  return (
    <>
      <PageHeader
        title={s.Title || s.UID}
        description={
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1 tabular-nums">
            <Agent name={s.Agent} />
            <span>{s.Project}</span>
            <span>
              {time(s.StartedAt)} đến {time(s.UpdatedAt)}
            </span>
            <span>{count(s.Messages)} tin</span>
            {s.Model && <span>{s.Model}</span>}
            {s.Branch && <span>Nhánh {s.Branch}</span>}
            {head.Parent && <RefLink to={head.Parent}>Phiên đã gọi phiên này</RefLink>}
          </span>
        }
      >
        <Toggle label="Hiện lệnh" checked={tools} onChange={setTools} />
      </PageHeader>
      {head.Children.length > 0 && (
        <Section title={`Phiên con (${count(head.Children.length)})`}>
          <SessionList sessions={head.Children} />
        </Section>
      )}
      {query.isError && <Failed error={query.error} retry={() => void query.refetch()} />}
      {query.hasPreviousPage && (
        <Button variant="outline" className="self-center" loading={query.isFetchingPreviousPage} onClick={() => void query.fetchPreviousPage()}>
          Xem tin cũ hơn
        </Button>
      )}
      <div className="flex min-w-0 flex-col gap-3">
        {blocks.map((block) =>
          block.kind === 'text' ? (
            <TextMessage key={block.message.ID} message={block.message} focused={block.message.N === focus} />
          ) : (
            tools && <ToolGroup key={`tools-${block.first}`} messages={block.messages} focus={focus} />
          ),
        )}
      </div>
      {query.hasNextPage && (
        <Button variant="outline" className="self-center" loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
          Xem tin tiếp theo
        </Button>
      )}
    </>
  )
}

export function SessionPage() {
  const [params] = useSearchParams()
  const ref = params.get('ref') ?? ''
  const focus = Number(params.get('n')) || 0
  if (!ref) return <Nothing title="Chưa chọn phiên" hint="Mở một phiên từ trang Phiên chat." />
  return <Chat key={`${ref}#${focus}`} uid={ref} focus={focus} />
}
