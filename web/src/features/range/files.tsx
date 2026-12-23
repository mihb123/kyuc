import { ChevronRightIcon } from 'lucide-react'
import { memo } from 'react'
import { Lines, Section } from '@/components/shared/page'
import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Diff } from '@/features/range/diff'
import type { RangeFile } from '@/lib/api-types'
import { count } from '@/lib/format'

export const lines = (text: string): number => Number(text) || 0

const currentPath = (path: string): string =>
  path
    .replace(/\{(.*?) => (.*?)\}/, '$2')
    .replace(/^.* => /, '')
    .replaceAll('//', '/')

const FileRow = memo(function FileRow({ file, most, project, range }: { file: RangeFile; most: number; project: string; range: string }) {
  const added = lines(file.added)
  const deleted = lines(file.deleted)
  return (
    <li>
      <Collapsible>
        <CollapsibleTrigger className="grid w-full cursor-pointer grid-cols-[1rem_minmax(0,1fr)_auto] items-center gap-3 rounded-lg px-2 py-2 text-left outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring md:grid-cols-[1rem_minmax(0,1fr)_7rem_8rem] [&>svg]:size-4 [&>svg]:transition-transform data-panel-open:[&>svg]:rotate-90">
          <ChevronRightIcon />
          <code className="break-all text-sm">{file.path}</code>
          <span className="text-right text-sm">{file.added === '-' ? 'Nhị phân' : <Lines added={count(added)} deleted={count(deleted)} />}</span>
          <span aria-hidden className="flex h-2 overflow-hidden rounded-full bg-muted max-md:hidden">
            <span className="bg-success" style={{ width: `${(added / most) * 100}%` }} />
            <span className="bg-destructive" style={{ width: `${(deleted / most) * 100}%` }} />
          </span>
        </CollapsibleTrigger>
        <CollapsiblePanel>
          <div className="py-2">
            <Diff project={project} range={range} path={currentPath(file.path)} />
          </div>
        </CollapsiblePanel>
      </Collapsible>
    </li>
  )
})

export function Files({ files, project, range }: { files: RangeFile[]; project: string; range: string }) {
  const most = Math.max(1, ...files.map((f) => lines(f.added) + lines(f.deleted)))
  return (
    <Section title={`File đã đổi (${count(files.length)})`} description="Bấm vào file để xem diff">
      <ul className="flex flex-col">
        {files.map((file) => (
          <FileRow key={file.path} file={file} most={most} project={project} range={range} />
        ))}
      </ul>
    </Section>
  )
}
