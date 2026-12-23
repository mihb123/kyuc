import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

export function PageHeader({ title, description, children }: { title: string; description?: ReactNode; children?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-4">
      <div className="flex min-w-0 flex-col gap-1">
        <h1 className="text-balance break-words font-heading font-semibold text-2xl">{title}</h1>
        {description && <p className="break-words text-muted-foreground text-sm">{description}</p>}
      </div>
      {children}
    </div>
  )
}

export function Section({ title, description, action, children }: { title: string; description?: string; action?: ReactNode; children: ReactNode }) {
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        {description && <CardDescription>{description}</CardDescription>}
        {action && <CardAction>{action}</CardAction>}
      </CardHeader>
      <CardContent className="min-w-0">{children}</CardContent>
    </Card>
  )
}

export function Stats({ children }: { children: ReactNode }) {
  return <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-2xl border bg-border sm:grid-cols-3 lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none">{children}</dl>
}

export function Stat({ label, value, to }: { label: string; value: ReactNode; to?: string }) {
  return (
    <div className="relative flex flex-col-reverse justify-end gap-1 bg-card px-5 py-4 has-[a:hover]:bg-muted">
      <dt className="text-muted-foreground text-sm">
        {to ? (
          <Link to={to} className="outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset">
            {label}
          </Link>
        ) : (
          label
        )}
      </dt>
      <dd className="font-semibold text-2xl tabular-nums">{value}</dd>
    </div>
  )
}

export function Lines({ added, deleted }: { added: ReactNode; deleted: ReactNode }) {
  return (
    <span className="whitespace-nowrap tabular-nums">
      <span className="text-success-foreground">+{added}</span> <span className="text-destructive-foreground">-{deleted}</span>
    </span>
  )
}
