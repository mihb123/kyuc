import { useMutation, useQueryClient } from '@tanstack/react-query'
import { CloudIcon, LogOutIcon, MonitorSmartphoneIcon } from 'lucide-react'
import { Link } from 'react-router'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { useMe } from '@/hooks/use-me'
import { auth } from '@/lib/api'
import { t } from '@/lib/i18n'
import { useLinks, usePath } from '@/lib/links'

const ITEM = 'h-7.5 text-[0.8125rem] pointer-coarse:h-10 pointer-coarse:text-sm'

export function Account({ compact, close }: { compact: boolean; close: () => void }) {
  const links = useLinks()
  const path = usePath()
  const client = useQueryClient()
  const { data: me } = useMe()
  const logout = useMutation({ mutationFn: auth.logout, onSuccess: () => client.resetQueries() })
  if (!me) return null
  if (me.local) {
    if (!me.central || compact) return null
    return (
      <p className="flex items-center gap-2 px-2 text-muted-foreground text-xs" title={me.central}>
        <CloudIcon aria-hidden className="size-3.5 shrink-0" />
        <span className="truncate">{new URL(me.central).hostname}</span>
      </p>
    )
  }
  return (
    <SidebarMenu className="gap-0.5">
      <SidebarMenuItem>
        <SidebarMenuButton isActive={path === '/devices'} tooltip={t.account.devices} className={ITEM} render={<Link to={links.to('/devices')} onClick={close} />}>
          <MonitorSmartphoneIcon />
          <span>{t.account.devices}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
      <SidebarMenuItem>
        <SidebarMenuButton tooltip={t.account.logout} className={ITEM} disabled={logout.isPending} onClick={() => logout.mutate()}>
          <LogOutIcon />
          <span>{t.account.logout}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
