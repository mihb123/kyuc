const PREFIX = /^([a-z]+(?:\([^)]*\))?!?:)\s+(.+)$/

export function Subject({ text }: { text: string }) {
  const [, prefix, rest] = PREFIX.exec(text) ?? []
  if (!prefix) return text
  return (
    <>
      <span className="font-normal text-muted-foreground">{prefix}</span> {rest}
    </>
  )
}
