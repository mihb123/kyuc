import type { UseQueryResult } from '@tanstack/react-query'
import { CircleAlertIcon, InboxIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Alert, AlertAction, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

export function Nothing({ title, hint, children }: { title: string; hint?: string; children?: ReactNode }) {
  return (
    <Empty>
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <InboxIcon />
        </EmptyMedia>
        <EmptyTitle className="font-medium">{title}</EmptyTitle>
        {hint && <EmptyDescription>{hint}</EmptyDescription>}
      </EmptyHeader>
      {children && <EmptyContent>{children}</EmptyContent>}
    </Empty>
  )
}

const ROWS = ['a', 'b', 'c', 'd', 'e', 'f']

export function Loading() {
  return (
    <output aria-label={t.loading} className="flex flex-col gap-2">
      {ROWS.map((row) => (
        <Skeleton key={row} className="h-10 w-full rounded-lg" />
      ))}
    </output>
  )
}

export function Failed({ error, retry }: { error: Error; retry: () => void }) {
  return (
    <Alert variant="error">
      <CircleAlertIcon />
      <AlertTitle>{t.problem.title}</AlertTitle>
      <AlertDescription>{error.message}</AlertDescription>
      <AlertAction>
        <Button size="xs" variant="outline" onClick={retry}>
          {t.problem.retry}
        </Button>
      </AlertAction>
    </Alert>
  )
}

export function Loaded<T>({ query, loading = <Loading />, children }: { query: UseQueryResult<T, Error>; loading?: ReactNode; children: (data: T) => ReactNode }) {
  if (query.isError) return <Failed error={query.error} retry={() => void query.refetch()} />
  if (query.data === undefined) return loading
  return (
    <div aria-busy={query.isPlaceholderData} className={cn('flex min-w-0 flex-col gap-6 transition-opacity', query.isPlaceholderData && 'opacity-60')}>
      {children(query.data)}
    </div>
  )
}
