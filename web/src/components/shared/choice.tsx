import { SegmentedControl, SegmentedControlItem } from '@/components/ui/segmented-control'

export interface ChoiceItem {
  value: string
  label: string
  count?: number
}

export function Choice({ label, items, value, onChange }: { label: string; items: ChoiceItem[]; value: string; onChange: (value: string) => void }) {
  return (
    <SegmentedControl render={<fieldset aria-label={label} />} className="min-w-0 max-w-full justify-start overflow-x-auto">
      {items.map((item) => (
        <SegmentedControlItem
          key={item.value}
          className="text-muted-foreground hover:text-foreground pointer-coarse:h-10"
          aria-pressed={item.value === value}
          data-pressed={item.value === value ? '' : undefined}
          onClick={() => onChange(item.value)}
        >
          {item.label}
          {item.count !== undefined && <span className="font-mono text-xs">{item.count}</span>}
        </SegmentedControlItem>
      ))}
    </SegmentedControl>
  )
}
