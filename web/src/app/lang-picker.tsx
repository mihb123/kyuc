import { LanguagesIcon } from 'lucide-react'
import { SegmentedControl, SegmentedControlItem } from '@/components/ui/segmented-control'
import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/components/ui/sidebar'
import { LANGS, lang, setLang, t } from '@/lib/i18n'

const NAMES = { vi: 'Tiếng Việt', en: 'English' }

export function LangPicker({ compact }: { compact: boolean }) {
  if (compact) {
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton tooltip={t.shell.switchLanguage} aria-label={t.shell.switchLanguage} onClick={() => setLang(lang === 'vi' ? 'en' : 'vi')}>
            <LanguagesIcon />
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    )
  }
  return (
    <div className="flex items-center justify-between gap-2 pl-2">
      <span className="text-[0.8125rem]">{t.shell.language}</span>
      <SegmentedControl render={<fieldset aria-label={t.shell.language} />} size="sm" className="bg-sidebar-accent">
        {LANGS.map((name) => (
          <SegmentedControlItem key={name} lang={name} className="w-12 px-0 text-muted-foreground hover:text-foreground pointer-coarse:h-9 pointer-coarse:w-16" title={NAMES[name]} aria-label={NAMES[name]} aria-pressed={lang === name} data-pressed={lang === name ? '' : undefined} onClick={() => setLang(name)}>
            {name.toUpperCase()}
          </SegmentedControlItem>
        ))}
      </SegmentedControl>
    </div>
  )
}
