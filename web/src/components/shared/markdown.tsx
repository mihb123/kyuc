import { memo } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

const components: Components = {
  a: ({ href, children }) => (
    <a href={href} target="_blank" rel="noopener noreferrer" className="text-link underline decoration-link/40 underline-offset-4 hover:decoration-link">
      {children}
    </a>
  ),
  img: ({ alt, src }) => <span className="text-muted-foreground">{t.image(alt || String(src ?? ''))}</span>,
  h1: ({ children }) => <h3 className="font-semibold text-lg leading-snug">{children}</h3>,
  h2: ({ children }) => <h3 className="font-semibold text-base">{children}</h3>,
  h3: ({ children }) => <h4 className="font-semibold">{children}</h4>,
  ul: ({ children }) => <ul className="flex list-disc flex-col gap-1 pl-5">{children}</ul>,
  ol: ({ children, start }) => (
    <ol start={start} className="flex list-decimal flex-col gap-1 pl-5">
      {children}
    </ol>
  ),
  blockquote: ({ children }) => <blockquote className="border-l-2 pl-3 text-muted-foreground">{children}</blockquote>,
  pre: ({ children }) => <pre className="max-h-[60dvh] overflow-auto rounded-lg border bg-card p-3 text-[0.8125rem] leading-relaxed [&_code]:bg-transparent [&_code]:p-0 [&_code]:text-[1em]">{children}</pre>,
  code: ({ children }) => <code className="rounded-sm bg-muted box-decoration-clone px-1 py-0.5 text-[0.875em]">{children}</code>,
  table: ({ children }) => (
    <div className="overflow-x-auto">
      <table className="border-collapse text-sm [overflow-wrap:normal]">{children}</table>
    </div>
  ),
  th: ({ children }) => <th className="border px-2.5 py-1.5 text-left font-medium">{children}</th>,
  td: ({ children }) => <td className="border px-2.5 py-1.5 align-top">{children}</td>,
}

const plugins = [remarkGfm]

export const Markdown = memo(function Markdown({ text, breaks = false }: { text: string; breaks?: boolean }) {
  return (
    <div className={cn('flex min-w-0 max-w-[75ch] flex-col gap-3 text-body leading-relaxed wrap-anywhere [&_:is(h3,h4,strong,th)]:text-foreground', breaks && '[&_:is(p,li)]:whitespace-pre-line')}>
      <ReactMarkdown remarkPlugins={plugins} components={components}>
        {text}
      </ReactMarkdown>
    </div>
  )
})
