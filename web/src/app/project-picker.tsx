import { FolderGit2Icon } from 'lucide-react'
import { useMemo } from 'react'
import { useNavigate } from 'react-router'
import { listPath } from '@/app/nav'
import { Combobox, ComboboxEmpty, ComboboxInput, ComboboxItem, ComboboxList, ComboboxPopup } from '@/components/ui/combobox'
import { useApi } from '@/hooks/use-api'
import { t } from '@/lib/i18n'
import { url, useLinks, usePath } from '@/lib/links'

interface Option {
  value: string
  label: string
  hint: string
}

const ALL: Option = { value: '', label: t.allProjects, hint: '' }

export function ProjectPicker({ onPick }: { onPick: () => void }) {
  const { project } = useLinks()
  const path = usePath()
  const navigate = useNavigate()
  const { data } = useApi('projects')
  const options = useMemo(
    () => [ALL, ...(data ?? []).toSorted((a, b) => b.last_at - a.last_at).map((p) => ({ value: p.uid, label: p.name, hint: p.paths[0] ?? '' }))],
    [data],
  )
  const current = options.find((o) => o.value === project) ?? { value: project, label: data ? project : '…', hint: '' }
  return (
    <Combobox
      items={options}
      value={current}
      isItemEqualToValue={(a: Option, b: Option) => a.value === b.value}
      onValueChange={(next: Option | null) => {
        void navigate(url(listPath(path), { p: next?.value }))
        onPick()
      }}
    >
      <ComboboxInput aria-label={t.shell.project} placeholder={t.shell.pickProject} startAddon={<FolderGit2Icon />} className="w-full" />
      <ComboboxPopup>
        <ComboboxEmpty>{t.shell.noProject}</ComboboxEmpty>
        <ComboboxList>
          {(option: Option) => (
            <ComboboxItem key={option.value} value={option}>
              <span className="flex min-w-0 flex-col">
                <span className="truncate">{option.label}</span>
                {option.hint && <span className="truncate text-muted-foreground text-xs">{option.hint}</span>}
              </span>
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxPopup>
    </Combobox>
  )
}
