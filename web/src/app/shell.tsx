import { GavelIcon, GitCommitHorizontalIcon, LayoutDashboardIcon, type LucideIcon, MessagesSquareIcon, SearchIcon } from 'lucide-react'
import { useState } from 'react'
import { Link, Outlet } from 'react-router'
import { GlobalSearch } from '@/app/global-search'
import { ProjectPicker } from '@/app/project-picker'
import { ThemePicker } from '@/app/theme-picker'
import {
  Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarHeader, SidebarInset, SidebarMenu, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarTrigger, useSidebar,
} from '@/components/ui/sidebar'
import { useLinks, usePath } from '@/lib/links'
import { read, write } from '@/lib/storage'

const KEY = 'kyuc:sidebar'
const NAV: { path: string; label: string; icon: LucideIcon; also?: string }[] = [
  { path: '/', label: 'Tổng quan', icon: LayoutDashboardIcon },
  { path: '/commits', label: 'Commit', icon: GitCommitHorizontalIcon, also: '/range' },
  { path: '/sessions', label: 'Phiên chat', icon: MessagesSquareIcon, also: '/session' },
  { path: '/decisions', label: 'Quyết định', icon: GavelIcon },
  { path: '/search', label: 'Tìm kiếm', icon: SearchIcon },
]

function Navigation() {
  const links = useLinks()
  const path = usePath()
  const { setOpenMobile } = useSidebar()
  return (
    <SidebarMenu>
      {NAV.map((item) => (
        <SidebarMenuItem key={item.path}>
          <SidebarMenuButton
            isActive={path === item.path || path === item.also}
            tooltip={item.label}
            render={<Link to={links.to(item.path)} onClick={() => setOpenMobile(false)} />}
          >
            <item.icon />
            <span>{item.label}</span>
          </SidebarMenuButton>
        </SidebarMenuItem>
      ))}
    </SidebarMenu>
  )
}

export function Shell() {
  const [open, setOpen] = useState(() => read(KEY) !== 'closed')
  const change = (next: boolean) => {
    setOpen(next)
    write(KEY, next ? 'open' : 'closed')
  }
  return (
    <SidebarProvider open={open} onOpenChange={change}>
      <Sidebar collapsible="icon">
        <SidebarHeader>
          <div className="flex h-9 items-center gap-2 px-1">
            <img src="/icon.svg" alt="" className="size-6 shrink-0" />
            <span className="truncate font-semibold text-sidebar-accent-foreground group-data-[collapsible=icon]:hidden">kyuc</span>
          </div>
        </SidebarHeader>
        <SidebarContent>
          <SidebarGroup>
            <Navigation />
          </SidebarGroup>
        </SidebarContent>
        <SidebarFooter>
          <ThemePicker />
        </SidebarFooter>
      </Sidebar>
      <SidebarInset className="min-w-0">
        <header className="sticky top-0 z-10 flex flex-wrap items-center gap-2 border-b bg-background px-4 py-2 sm:px-6">
          <SidebarTrigger aria-label="Đóng mở thanh bên" />
          <ProjectPicker />
          <GlobalSearch />
        </header>
        <div className="mx-auto flex w-full max-w-[1340px] flex-col gap-6 px-4 pt-6 pb-[calc(3rem+env(safe-area-inset-bottom))] sm:px-6">
          <Outlet />
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}
