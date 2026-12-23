import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useLinks } from '@/lib/links'

export function TextLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="font-medium text-foreground underline decoration-muted-foreground/50 underline-offset-4 hover:decoration-foreground">
      {children}
    </Link>
  )
}

export function RefLink({ to, children }: { to: string; children: ReactNode }) {
  return <TextLink to={useLinks().session(to)}>{children}</TextLink>
}
