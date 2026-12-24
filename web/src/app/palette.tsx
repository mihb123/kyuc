import { FolderGit2Icon, SearchIcon } from 'lucide-react'
import { type ReactNode, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router'
import { listPath, PAGES } from '@/app/nav'
import { AgentMark } from '@/components/shared/agent'
import {
  Command, CommandCollection, CommandDialog, CommandDialogPopup, CommandFooter, CommandGroup, CommandGroupLabel, CommandInput, CommandItem, CommandList, CommandPanel,
} from '@/components/ui/command'
import { Kbd } from '@/components/ui/kbd'
import { useApi } from '@/hooks/use-api'
import { useDebounced } from '@/hooks/use-debounced'
import { when } from '@/lib/format'
import { t } from '@/lib/i18n'
import { url, useLinks, usePath } from '@/lib/links'
import { fold } from '@/lib/text'

interface Entry {
  value: string
  label: string
  hint?: string
  icon: ReactNode
  to: string
}

interface Group {
  value: string
  items: Entry[]
}

function useGroups(text: string): Group[] {
  const links = useLinks()
  const path = usePath()
  const [title, setTitle] = useState('')
  useDebounced(text, title, setTitle)
  const sessions = useApi('sessions', { project: links.project, title, limit: 6 }, { keep: true })
  const projects = useApi('projects')
  return useMemo(() => {
    const has = (label: string) => fold(label).includes(fold(text))
    const found = (projects.data ?? []).filter((p) => has(p.name)).toSorted((a, b) => b.last_at - a.last_at)
    const all: Group[] = [
      { value: t.palette.history, items: text ? [{ value: 'search', label: t.palette.find(text), icon: <SearchIcon />, to: links.to('/search', { q: text }) }] : [] },
      {
        value: text ? t.sessions : t.recentSessions,
        items: (sessions.data?.items ?? []).map((s) => ({
          value: s.UID, label: s.Title || s.UID, hint: `${s.Project} ${when(s.UpdatedAt)}`, icon: <AgentMark name={s.Agent} className="size-5" />, to: links.session(s.UID),
        })),
      },
      { value: t.palette.pages, items: PAGES.filter((p) => has(p.label)).map((p) => ({ value: p.path, label: p.label, icon: <p.icon />, to: links.to(p.path) })) },
      { value: t.palette.projects, items: found.slice(0, 5).map((p) => ({ value: p.uid, label: p.name, icon: <FolderGit2Icon />, to: url(listPath(path), { p: p.uid }) })) },
    ]
    return all.filter((g) => g.items.length > 0)
  }, [text, links, path, sessions.data, projects.data])
}

function Body({ close }: { close: () => void }) {
  const [value, setValue] = useState('')
  const groups = useGroups(value.trim())
  const navigate = useNavigate()
  const open = (entry: Entry) => {
    close()
    void navigate(entry.to)
  }
  return (
    <Command items={groups} mode="none" value={value} onValueChange={(next: string, details: { reason: string }) => details.reason !== 'item-press' && setValue(next)}>
      <CommandInput aria-label={t.palette.label} placeholder={t.palette.placeholder} />
      <CommandPanel className="flex min-h-0 flex-1 flex-col">
        <CommandList>
          {(group: Group) => (
            <CommandGroup key={group.value} items={group.items}>
              <CommandGroupLabel>{group.value}</CommandGroupLabel>
              <CommandCollection>
                {(entry: Entry) => (
                  <CommandItem key={entry.value} value={entry} onClick={() => open(entry)} className="gap-2.5 [&_svg]:size-4 [&_svg]:shrink-0">
                    <span className="flex size-5 shrink-0 items-center justify-center">{entry.icon}</span>
                    <span className="min-w-0 flex-1 truncate">{entry.label}</span>
                    {entry.hint && <span className="shrink-0 text-muted-foreground text-xs max-sm:hidden">{entry.hint}</span>}
                  </CommandItem>
                )}
              </CommandCollection>
            </CommandGroup>
          )}
        </CommandList>
      </CommandPanel>
      <CommandFooter className="relative justify-start gap-4 max-sm:hidden">
        <span className="flex items-center gap-1.5">
          <Kbd>↑</Kbd>
          <Kbd>↓</Kbd> {t.palette.select}
        </span>
        <span className="flex items-center gap-1.5">
          <Kbd>Enter</Kbd> {t.palette.open}
        </span>
        <span className="flex items-center gap-1.5">
          <Kbd>Esc</Kbd> {t.palette.close}
        </span>
      </CommandFooter>
    </Command>
  )
}

export function Palette() {
  const [open, setOpen] = useState(false)
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() !== 'k' || !(event.ctrlKey || event.metaKey)) return
      event.preventDefault()
      setOpen((old) => !old)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])
  return (
    <>
      <button
        type="button"
        aria-label={t.palette.button}
        onClick={() => setOpen(true)}
        className="flex size-10 shrink-0 cursor-pointer items-center justify-center gap-2 rounded-lg border bg-card text-muted-foreground text-[0.8125rem] outline-none hover:border-input hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring sm:h-7.5 sm:w-64 sm:justify-start sm:px-2.5"
      >
        <SearchIcon className="size-4 shrink-0" />
        <span className="max-sm:hidden">{t.palette.button}</span>
        <Kbd className="ml-auto max-sm:hidden">Ctrl K</Kbd>
      </button>
      <CommandDialog open={open} onOpenChange={setOpen}>
        <CommandDialogPopup aria-label={t.palette.label} className="max-sm:overflow-hidden">
          <Body close={() => setOpen(false)} />
        </CommandDialogPopup>
      </CommandDialog>
    </>
  )
}
