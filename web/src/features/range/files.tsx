import { ChevronRightIcon } from 'lucide-react'
import { memo } from 'react'
import { Lines } from '@/components/shared/page'
import { Nothing } from '@/components/shared/state'
import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Diff } from '@/features/range/diff'
import type { RangeFile } from '@/lib/api-types'
import { count } from '@/lib/format'
import { t } from '@/lib/i18n'

export const lines = (text: string): number => Number(text) || 0

const currentPath = (path: string): string =>
  path
    .replace(/\{(.*?) => (.*?)\}/, '$2')
    .replace(/^.* => /, '')
    .replaceAll('//', '/')

function PathName({ path }: { path: string }) {
  const cut = path.includes('=>') ? -1 : path.lastIndexOf('/')
  return (
    <span className="min-w-0 font-mono text-[0.8125rem] wrap-anywhere">
      <span className="font-medium">{path.slice(cut + 1)}</span>
      {cut > 0 && <span className="text-muted-foreground"> {path.slice(0, cut)}</span>}
    </span>
  )
}

interface RowProps {
  file: RangeFile
  most: number
  open: boolean
  project: string
  range: string
}

const FileRow = memo(function FileRow({ file, most, open, project, range }: RowProps) {
  const added = lines(file.added)
  const deleted = lines(file.deleted)
  const width = (part: number) => `${(part / Math.sqrt(most * Math.max(1, added + deleted))) * 100}%`
  return (
    <li>
      <Collapsible defaultOpen={open}>
        <CollapsibleTrigger className="grid min-h-10 w-full cursor-pointer grid-cols-[1rem_minmax(0,1fr)_auto] items-center gap-3 px-4 py-2 text-left outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset md:grid-cols-[1rem_minmax(0,1fr)_7rem_7rem] [&>svg]:size-4 [&>svg]:text-muted-foreground [&>svg]:transition-transform data-panel-open:[&>svg]:rotate-90">
          <ChevronRightIcon />
          <PathName path={file.path} />
          <span className="text-right text-sm">{file.added === '-' ? t.range.binary : <Lines added={count(added)} deleted={count(deleted)} />}</span>
          <span aria-hidden className="flex h-1 gap-px *:rounded-full max-md:hidden">
            <span className="bg-success" style={{ width: width(added) }} />
            <span className="bg-destructive" style={{ width: width(deleted) }} />
          </span>
        </CollapsibleTrigger>
        <CollapsiblePanel>
          <div className="border-t">
            <Diff project={project} range={range} path={currentPath(file.path)} />
          </div>
        </CollapsiblePanel>
      </Collapsible>
    </li>
  )
})

const OPEN_UP_TO = 3

export function Files({ files, project, range }: { files: RangeFile[]; project: string; range: string }) {
  const most = Math.max(1, ...files.map((f) => lines(f.added) + lines(f.deleted)))
  if (files.length === 0) return <Nothing title={t.range.noFiles} />
  return (
    <ul className="flex flex-col divide-y overflow-hidden rounded-xl border bg-card">
      {files.map((file) => (
        <FileRow key={file.path} file={file} most={most} open={files.length <= OPEN_UP_TO} project={project} range={range} />
      ))}
    </ul>
  )
}
