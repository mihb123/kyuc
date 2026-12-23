import { useMemo } from 'react'
import { useNavigate } from 'react-router'
import { Combobox, ComboboxEmpty, ComboboxInput, ComboboxItem, ComboboxList, ComboboxPopup } from '@/components/ui/combobox'
import { useApi } from '@/hooks/use-api'
import { url, useLinks, usePath } from '@/lib/links'

interface Option {
  value: string
  label: string
  hint: string
}

const ALL: Option = { value: '', label: 'Mọi dự án', hint: '' }
const DETAIL: Record<string, string> = { '/range': '/commits', '/session': '/sessions' }

export function ProjectPicker() {
  const { project } = useLinks()
  const path = usePath()
  const navigate = useNavigate()
  const { data } = useApi('projects')
  const options = useMemo(() => [ALL, ...(data ?? []).map((p) => ({ value: p.uid, label: p.name, hint: p.paths[0] ?? '' }))], [data])
  const current = options.find((o) => o.value === project) ?? ALL
  return (
    <Combobox
      items={options}
      value={current}
      isItemEqualToValue={(a: Option, b: Option) => a.value === b.value}
      onValueChange={(next: Option | null) => void navigate(url(DETAIL[path] ?? path, { p: next?.value }))}
    >
      <ComboboxInput aria-label="Dự án" placeholder="Chọn dự án" className="w-full" />
      <ComboboxPopup>
        <ComboboxEmpty>Không có dự án này.</ComboboxEmpty>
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
