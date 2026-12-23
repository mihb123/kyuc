import { GavelIcon, GitCommitHorizontalIcon, LayoutDashboardIcon, type LucideIcon, MessagesSquareIcon, SearchIcon } from 'lucide-react'

export interface Page {
  path: string
  label: string
  icon: LucideIcon
  also?: string
}

export const PAGES: Page[] = [
  { path: '/', label: 'Tổng quan', icon: LayoutDashboardIcon },
  { path: '/sessions', label: 'Phiên chat', icon: MessagesSquareIcon, also: '/session' },
  { path: '/commits', label: 'Commit', icon: GitCommitHorizontalIcon, also: '/range' },
  { path: '/decisions', label: 'Quyết định', icon: GavelIcon },
  { path: '/search', label: 'Tìm kiếm', icon: SearchIcon },
]

const DETAIL: Record<string, string> = { '/range': '/commits', '/session': '/sessions' }

export const listPath = (path: string): string => DETAIL[path] ?? path
