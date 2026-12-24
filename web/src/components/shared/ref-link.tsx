import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { useLinks } from '@/lib/links'

export function TextLink({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="inline-flex items-center font-medium text-[0.8125rem] text-link underline-offset-4 pointer-coarse:min-h-8 hover:underline">
      {children}
    </Link>
  )
}

export function RefLink({ to, children }: { to: string; children: ReactNode }) {
  return <TextLink to={useLinks().session(to)}>{children}</TextLink>
}
