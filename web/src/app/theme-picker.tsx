import { MonitorIcon, MoonIcon, SunIcon } from 'lucide-react'
import { SegmentedControl, SegmentedControlItem } from '@/components/ui/segmented-control'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { t } from '@/lib/i18n'
import { setTheme, THEMES, type Theme, useTheme } from '@/lib/theme'

const LOOK = {
  system: { label: t.shell.themes.system, icon: MonitorIcon },
  light: { label: t.shell.themes.light, icon: SunIcon },
  dark: { label: t.shell.themes.dark, icon: MoonIcon },
} satisfies Record<Theme, { label: string; icon: typeof SunIcon }>

export function ThemePicker({ compact }: { compact: boolean }) {
  const theme = useTheme()
  if (compact) {
    const { label, icon: Icon } = LOOK[theme]
    const next = THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length] ?? 'system'
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton tooltip={`${t.shell.theme}: ${label}`} aria-label={t.shell.themeNow(label)} onClick={() => setTheme(next)}>
            <Icon />
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }
  return (
    <div className="flex items-center justify-between gap-2 pl-2">
      <span className="text-[0.8125rem]">{t.shell.theme}</span>
      <SegmentedControl render={<fieldset aria-label={t.shell.theme} />} size="sm" className="bg-sidebar-accent">
        {THEMES.map((name) => {
          const { label, icon: Icon } = LOOK[name]
          return (
            <SegmentedControlItem key={name} className="w-8 px-0 text-muted-foreground hover:text-foreground pointer-coarse:h-9 pointer-coarse:w-11" title={label} aria-label={label} aria-pressed={theme === name} data-pressed={theme === name ? '' : undefined} onClick={() => setTheme(name)}>
              <Icon />
            </SegmentedControlItem>
          )
        })}
      </SegmentedControl>
    </div>
  )
}
