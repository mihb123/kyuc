import { useInfiniteQuery } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { Agent } from '@/components/shared/agent'
import { PageHeader } from '@/components/shared/page'
import { RefLink } from '@/components/shared/ref-link'
import { Failed, Loading, Nothing } from '@/components/shared/state'
import { Toggle } from '@/components/shared/toggle'
import { Button } from '@/components/ui/button'
import { group, TextMessage, ToolGroup } from '@/features/sessions/messages'
import { AsideFold, SessionAside } from '@/features/sessions/session-aside'
import { useMediaQuery } from '@/hooks/use-media-query'
import { call } from '@/lib/api'
import type { Message } from '@/lib/api-types'
import { counted, span } from '@/lib/format'
import { t } from '@/lib/i18n'
import { read, write } from '@/lib/storage'

const PAGE = 150
const TOOLS = 'kyuc:tools'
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
    getNextPageParam: (last, _pages, at): Span | undefined => (at.to < last.Session.Messages ? { from: at.to + 1, to: at.to + PAGE } : undefined),
    getPreviousPageParam: (_first, _pages, at): Span | undefined => (at.from > 1 ? { from: Math.max(1, at.from - PAGE), to: at.from - 1 } : undefined),
    enabled: ref !== '',
  })
}

function useActive(asks: Message[]): number {
  const [active, setActive] = useState(0)
  useEffect(() => {
    const update = () => {
      let current = asks[0]?.N ?? 0
      for (const m of asks) {
        const top = document.getElementById(`n${m.N}`)?.getBoundingClientRect().top
        if (top !== undefined && top < 160) current = m.N
      }
      setActive(current)
    }
    update()
    window.addEventListener('scroll', update, { passive: true })
    return () => window.removeEventListener('scroll', update)
  }, [asks])
  return active
}

const reveal = (n: number) => document.getElementById(`n${n}`)?.scrollIntoView({ block: 'start' })

function Chat({ uid, focus }: { uid: string; focus: number }) {
  const query = useChat(uid, focus)
  const wide = useMediaQuery('xl')
  const [tools, setTools] = useState(() => read(TOOLS) !== 'hidden')
  const messages = useMemo(() => (query.data?.pages ?? []).flatMap((p) => p.Messages), [query.data])
  const blocks = useMemo(() => group(messages, tools), [messages, tools])
  const asks = useMemo(() => messages.filter((m) => m.Role === 'user' || m.Role === 'agent'), [messages])
  const active = useActive(asks)
  const [, setParams] = useSearchParams()
  const loaded = useMemo(() => new Set(messages.map((m) => m.N)), [messages])
  const jump = useCallback(
    (n: number) => {
      if (loaded.has(n) && document.getElementById(`n${n}`)) reveal(n)
      else setParams((old) => new URLSearchParams([...[...old].filter(([key]) => key !== 'n'), ['n', String(n)]]))
    },
    [loaded, setParams],
  )
  const ready = query.isSuccess
  useEffect(() => {
    if (ready && focus > 0) reveal(focus)
  }, [ready, focus])

  const head = query.data?.pages[0]
  if (query.isError && !head) return <Failed error={query.error} retry={() => void query.refetch()} />
  if (!head) return <Loading />
  const s = head.Session
  const aside = <SessionAside view={head} asks={asks} active={active} jump={jump} />
  const empty = asks.length === 0 && head.Children.length === 0 && !head.Files?.length && !head.Decisions?.length
  return (
    <>
      <PageHeader
        title={s.Title || s.UID}
        description={
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1 tabular-nums">
            <Agent name={s.Agent} />
            <span>{s.Project}</span>
            <span>{span(s.StartedAt, s.UpdatedAt)}</span>
            <span>{counted(t.messageCount, s.Messages)}</span>
            {s.Model && <span className="font-mono text-xs">{s.Model}</span>}
            {s.Branch && <span className="font-mono text-xs">{s.Branch}</span>}
            {head.Parent && <RefLink to={head.Parent}>{t.callerSession}</RefLink>}
          </span>
        }
      >
        <Toggle
          label={t.session.showTools}
          checked={tools}
          onChange={(next) => {
            setTools(next)
            write(TOOLS, next ? 'shown' : 'hidden')
          }}
        />
      </PageHeader>
      <div className="grid min-w-0 grid-cols-1 items-start gap-6 border-t pt-6 xl:grid-cols-[minmax(0,1fr)_17rem] xl:gap-12">
        {!wide && !empty && <AsideFold>{aside}</AsideFold>}
        <div className="flex min-w-0 max-w-[50rem] flex-col gap-4">
          {query.isError && <Failed error={query.error} retry={() => void query.refetch()} />}
          {query.hasPreviousPage && (
            <Button variant="outline" className="self-center" loading={query.isFetchingPreviousPage} onClick={() => void query.fetchPreviousPage()}>
              {t.session.older}
            </Button>
          )}
          {blocks.map((block) =>
            block.kind === 'text' ? (
              <TextMessage key={block.message.ID} message={block.message} agent={s.Agent} day={block.day} lead={block.lead} focused={block.message.N === focus} />
            ) : (
              <ToolGroup key={`tools-${block.first}`} messages={block.messages} focus={focus} />
            ),
          )}
          {query.hasNextPage && (
            <Button variant="outline" className="self-center" loading={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
              {t.session.newer}
            </Button>
          )}
        </div>
        {wide && !empty && <aside className="sticky top-16 max-h-[calc(100dvh-5rem)] overflow-y-auto border-l pl-4">{aside}</aside>}
      </div>
    </>
  )
}

export function SessionPage() {
  const [params] = useSearchParams()
  const ref = params.get('ref') ?? ''
  const focus = Number(params.get('n')) || 0
  if (!ref) return <Nothing title={t.session.notPicked} hint={t.session.notPickedHint} />
  return <Chat key={`${ref}#${focus}`} uid={ref} focus={focus} />
}
