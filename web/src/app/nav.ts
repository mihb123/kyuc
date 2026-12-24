import { GavelIcon, GitCommitHorizontalIcon, LayoutDashboardIcon, type LucideIcon, MessagesSquareIcon, SearchIcon } from 'lucide-react'
import { t } from '@/lib/i18n'

export interface Page {
  path: string
  label: string
  icon: LucideIcon
  also?: string
}

export const PAGES: Page[] = [
  { path: '/', label: t.overview, icon: LayoutDashboardIcon },
  { path: '/sessions', label: t.sessions, icon: MessagesSquareIcon, also: '/session' },
  { path: '/commits', label: t.commits, icon: GitCommitHorizontalIcon, also: '/range' },
  { path: '/decisions', label: t.decisions, icon: GavelIcon },
  { path: '/search', label: t.search, icon: SearchIcon },
]

const DETAIL: Record<string, string> = { '/range': '/commits', '/session': '/sessions' }

export const listPath = (path: string): string => DETAIL[path] ?? path
