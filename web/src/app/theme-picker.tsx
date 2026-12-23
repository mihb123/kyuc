import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { setTheme, THEMES, type Theme, useTheme } from '@/lib/theme'

const LOOK = {
  system: { label: 'Giao diện theo máy', icon: MonitorIcon },
  light: { label: 'Giao diện sáng', icon: SunIcon },
  dark: { label: 'Giao diện tối', icon: MoonIcon },
} satisfies Record<Theme, { label: string; icon: typeof SunIcon }>

export function ThemePicker() {
  const theme = useTheme()
  const { label, icon: Icon } = LOOK[theme]
  const next = THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length] ?? 'system'
  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <SidebarMenuButton tooltip={label} onClick={() => setTheme(next)}>
          <Icon />
          <span>{label}</span>
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
