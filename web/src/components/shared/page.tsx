import { type ReactNode, useEffect } from 'react'
import { Link } from 'react-router'
import { cn } from '@/lib/utils'

interface HeaderProps {
  title: string
  heading?: ReactNode
  description?: ReactNode
  children?: ReactNode
}

export function PageHeader({ title, heading, description, children }: HeaderProps) {
  useEffect(() => {
    document.title = `${title} · kyuc`
  }, [title])
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
      <div className="flex min-w-0 max-w-full flex-col gap-1.5">
        <h1 className="text-pretty font-semibold text-[1.375rem] leading-snug tracking-tight wrap-anywhere sm:text-2xl sm:leading-snug">{heading ?? title}</h1>
        {description && <div className="text-muted-foreground text-sm wrap-anywhere">{description}</div>}
      </div>
      {children}
    </div>
  )
}

interface PanelProps {
  title: string
  count?: string
  description?: string
  action?: ReactNode
  flush?: boolean
  className?: string
  children: ReactNode
}

export function Panel({ title, count, description, action, flush = false, className, children }: PanelProps) {
  return (
    <section className={cn('min-w-0 overflow-clip rounded-xl border bg-card', className)}>
      <header className="flex min-h-11 flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 pt-3 pb-1">
        <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
          <h2 className="font-medium text-sm">{title}</h2>
          {count && <span className="text-muted-foreground text-xs tabular-nums">{count}</span>}
          {description && <p className="w-full text-muted-foreground text-xs">{description}</p>}
        </div>
        {action}
      </header>
      <div className={cn('min-w-0', flush ? 'p-1.5' : 'p-4')}>{children}</div>
    </section>
  )
}

export function DayRule({ label, count }: { label: string; count?: string }) {
  return (
    <div className="flex h-8 items-center gap-2 rounded-lg bg-muted px-3 text-muted-foreground text-xs">
      <h2 className="font-medium text-foreground">{label}</h2>
      {count && <span className="tabular-nums">{count}</span>}
    </div>
  )
}

export function Stats({ children }: { children: ReactNode }) {
  return <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border *:last:odd:col-span-2 sm:flex sm:flex-wrap">{children}</dl>
}

export function Stat({ label, value, to }: { label: string; value: ReactNode; to?: string }) {
  return (
    <div className="relative flex min-w-0 grow basis-36 flex-col gap-1 bg-card px-4 py-3 has-[a:hover]:bg-accent">
      <dt className="text-[0.8125rem] text-muted-foreground">
        {to ? (
          <Link to={to} className="outline-none after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-ring focus-visible:after:ring-inset">
            {label}
          </Link>
        ) : (
          label
        )}
      </dt>
      <dd className="font-semibold text-xl tabular-nums tracking-tight">{value}</dd>
    </div>
  )
}

export function Lines({ added, deleted }: { added: ReactNode; deleted: ReactNode }) {
  return (
    <span className="whitespace-nowrap text-xs tabular-nums">
      <span className="text-success-foreground">+{added}</span> <span className="text-destructive-foreground">−{deleted}</span>
    </span>
  )
}
