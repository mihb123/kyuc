import { memo } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'

const components: Components = {
  a: ({ href, children }) => (
    <a href={href} target="_blank" rel="noopener noreferrer" className="underline underline-offset-4">
      {children}
    </a>
  ),
  img: ({ alt, src }) => <span className="text-muted-foreground">[ảnh: {alt || String(src ?? '')}]</span>,
  h1: ({ children }) => <h3 className="font-semibold text-lg">{children}</h3>,
  h2: ({ children }) => <h3 className="font-semibold text-base">{children}</h3>,
  h3: ({ children }) => <h4 className="font-semibold">{children}</h4>,
  ul: ({ children }) => <ul className="flex list-disc flex-col gap-1 pl-5">{children}</ul>,
  ol: ({ children, start }) => (
    <ol start={start} className="flex list-decimal flex-col gap-1 pl-5">
      {children}
    </ol>
  ),
  blockquote: ({ children }) => <blockquote className="border-l-2 pl-3 text-muted-foreground">{children}</blockquote>,
  pre: ({ children }) => <pre className="max-h-[60dvh] overflow-auto rounded-lg border bg-muted p-3 text-xs [&_code]:bg-transparent [&_code]:p-0">{children}</pre>,
  code: ({ children }) => <code className="rounded bg-muted px-1 py-0.5 text-[0.9em]">{children}</code>,
  table: ({ children }) => (
    <div className="overflow-x-auto">
      <table className="border-collapse text-sm">{children}</table>
    </div>
  ),
  th: ({ children }) => <th className="border px-2.5 py-1.5 text-left font-medium">{children}</th>,
  td: ({ children }) => <td className="border px-2.5 py-1.5 align-top">{children}</td>,
}

const plugins = [remarkGfm]

export const Markdown = memo(function Markdown({ text }: { text: string }) {
  return (
    <div className="flex min-w-0 max-w-[80ch] flex-col gap-3 break-words leading-relaxed">
      <ReactMarkdown remarkPlugins={plugins} components={components}>
        {text}
      </ReactMarkdown>
    </div>
  )
})
