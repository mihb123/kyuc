import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react'
import { SegmentedControl, SegmentedControlItem } from '@/components/ui/segmented-control'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { setTheme, THEMES, type Theme, useTheme } from '@/lib/theme'

const LOOK = {
  system: { label: 'Theo máy', icon: MonitorIcon },
  light: { label: 'Sáng', icon: SunIcon },
  dark: { label: 'Tối', icon: MoonIcon },
} satisfies Record<Theme, { label: string; icon: typeof SunIcon }>

export function ThemePicker({ compact }: { compact: boolean }) {
  const theme = useTheme()
  if (compact) {
    const { label, icon: Icon } = LOOK[theme]
    const next = THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length] ?? 'system'
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton tooltip={`Giao diện: ${label}`} aria-label={`Giao diện: ${label}. Bấm để đổi`} onClick={() => setTheme(next)}>
            <Icon />
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }
  return (
    <SegmentedControl render={<fieldset aria-label="Giao diện" />} size="sm" className="w-full min-w-0 bg-sidebar-accent">
      {THEMES.map((name) => {
        const { label, icon: Icon } = LOOK[name]
        return (
          <SegmentedControlItem key={name} className="flex-1 text-muted-foreground hover:text-foreground" aria-pressed={theme === name} data-pressed={theme === name ? '' : undefined} onClick={() => setTheme(name)}>
            <Icon />
            {label}
          </SegmentedControlItem>
        )
      })}
    </SegmentedControl>
  )
}
