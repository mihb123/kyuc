import { ChevronRightIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, Outlet, useNavigationType, useSearchParams } from 'react-router'
import { LangPicker } from '@/app/lang-picker'
import { PAGES } from '@/app/nav'
import { Account } from '@/app/account'
import { Palette } from '@/app/palette'
import { ProjectPicker } from '@/app/project-picker'
import { ThemePicker } from '@/app/theme-picker'
import { agentFill, agentName } from '@/components/shared/agent'
import {
  Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupLabel, SidebarHeader, SidebarInset, SidebarMenu, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarTrigger, useSidebar,
} from '@/components/ui/sidebar'
import { useApi } from '@/hooks/use-api'
import { useProjectName } from '@/hooks/use-project-name'
import { t } from '@/lib/i18n'
import { useLinks, usePath } from '@/lib/links'
import { read, write } from '@/lib/storage'
import { cn } from '@/lib/utils'

const KEY = 'kyuc:sidebar'

function Navigation({ close }: { close: () => void }) {
  const links = useLinks()
  const path = usePath()
  return (
    <SidebarMenu className="gap-0.5">
      {PAGES.map((item) => {
        const active = path === item.path || path === item.also
        return (
          <SidebarMenuItem key={item.path}>
            <SidebarMenuButton
              isActive={active}
              tooltip={item.label}
              className="h-7.5 text-[0.8125rem] font-medium pointer-coarse:h-10 pointer-coarse:text-sm data-[active=true]:[&>svg]:text-link"
              render={<Link to={links.to(item.path)} aria-current={active ? 'page' : undefined} onClick={close} />}
            >
              <item.icon />
              <span>{item.label}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        )
      })}
    </SidebarMenu>
  )
}

function Recent({ close }: { close: () => void }) {
  const links = useLinks()
  const [params] = useSearchParams()
  const { data } = useApi('sessions', { project: links.project, limit: 10 })
  const open = params.get('ref')
  if (!data?.items.length) return null
  return (
    <SidebarGroup className="group-data-[collapsible=icon]:hidden">
      <SidebarGroupLabel className="h-7 text-muted-foreground">{t.recentSessions}</SidebarGroupLabel>
      <SidebarMenu className="gap-px">
        {data.items.map((s) => (
          <SidebarMenuItem key={s.UID}>
            <SidebarMenuButton size="sm" isActive={open === s.UID} className="gap-2.5 text-[0.8125rem] pointer-coarse:h-10 data-[active=true]:font-normal" render={<Link to={links.session(s.UID)} title={s.Title || s.UID} onClick={close} />}>
              <span aria-hidden title={agentName(s.Agent)} className={cn('mx-1 size-1.5 shrink-0 rounded-full', agentFill(s.Agent))} />
              <span>{s.Title || s.UID}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        ))}
      </SidebarMenu>
    </SidebarGroup>
  )
}

function Side() {
  const { state, isMobile, setOpenMobile } = useSidebar()
  const links = useLinks()
  const compact = state === 'collapsed' && !isMobile
  const close = () => setOpenMobile(false)
  return (
    <Sidebar collapsible="icon">
      <SidebarHeader className="gap-2 pb-1">
        <Link to={links.to('/')} onClick={close} className="flex h-9 items-center gap-2 rounded-lg px-1.5 outline-none focus-visible:ring-2 focus-visible:ring-ring">
          <img src="/icon.svg" alt="" className="size-5 shrink-0" />
          <span className="font-semibold text-[0.9375rem] text-sidebar-accent-foreground leading-none tracking-tight group-data-[collapsible=icon]:hidden">kyuc</span>
        </Link>
        {!compact && <ProjectPicker onPick={close} />}
      </SidebarHeader>
      <SidebarContent className="gap-0">
        <SidebarGroup>
          <Navigation close={close} />
        </SidebarGroup>
        <Recent close={close} />
      </SidebarContent>
      <SidebarFooter>
        <Account compact={compact} close={close} />
        <LangPicker compact={compact} />
        <ThemePicker compact={compact} />
      </SidebarFooter>
    </Sidebar>
  )
}

function Crumbs() {
  const links = useLinks()
  const path = usePath()
  const name = useProjectName()
  const page = PAGES.find((p) => p.path === path || p.also === path)
  return (
    <nav aria-label={t.shell.location} className="flex min-w-0 items-center gap-1 text-[0.8125rem] max-sm:text-sm">
      <Link to={links.to('/')} className="truncate py-2 text-muted-foreground hover:text-foreground">
        {name || (links.project ? '…' : t.allProjects)}
      </Link>
      {page && page.path !== '/' && (
        <>
          <ChevronRightIcon aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
          <Link to={links.to(page.path)} aria-current={page.path === path ? 'page' : undefined} className="shrink-0 py-2 font-medium hover:underline">
            {page.label}
          </Link>
        </>
      )}
    </nav>
  )
}

function useScrollTop() {
  const path = usePath()
  const [params] = useSearchParams()
  const type = useNavigationType()
  const place = [path, ...['p', 'ref', 'from', 'to', 'page', 'q'].map((key) => params.get(key))].join('|')
  const anchored = params.has('n')
  useEffect(() => {
    if (place && type !== 'POP' && !anchored) window.scrollTo(0, 0)
  }, [place, type, anchored])
}

export function Shell() {
  const [open, setOpen] = useState(() => read(KEY) !== 'closed')
  useScrollTop()
  const change = (next: boolean) => {
    setOpen(next)
    write(KEY, next ? 'open' : 'closed')
  }
  return (
    <SidebarProvider open={open} onOpenChange={change}>
      <Side />
      <SidebarInset className="min-w-0">
        <header className="sticky top-0 z-20 flex h-14 items-center gap-2 border-b bg-background/85 px-3 backdrop-blur-md sm:h-12 sm:px-4">
          <SidebarTrigger aria-label={t.shell.toggleSidebar} className="shrink-0 pointer-coarse:size-10" />
          <Crumbs />
          <div className="ml-auto">
            <Palette />
          </div>
        </header>
        <div className="mx-auto flex w-full max-w-[1120px] flex-col gap-6 px-4 pt-6 pb-[calc(3rem+env(safe-area-inset-bottom))] sm:px-6 sm:pt-8 lg:px-8">
          <Outlet />
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}
