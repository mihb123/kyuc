export const fold = (text: string): string =>
  text
    .normalize('NFC')
    .toLowerCase()
    .replace(/./gu, (ch) => (ch === 'đ' ? 'd' : (ch.normalize('NFD')[0] ?? ch)))

export function plain(text: string): string {
  const flat = text.includes('|--') ? text.replace(/\s*\|[\s|:-]*/g, ' · ').replace(/^ · | · $/g, '') : text
  return flat.replace(/\*\*|__|`|^#+ /g, '')
}

export function terms(query: string): string[] {
  const quoted = [...query.matchAll(/"([^"]+)"/g)].map((m) => m[1] ?? '')
  const rest = query.replace(/"[^"]*"/g, ' ').trim()
  const words = rest.split(/\s+/).filter((w) => w.length > 1)
  return [...quoted, ...(words.length > 1 ? [rest, ...words] : words)].filter(Boolean)
}

const LETTER = /[\p{L}\p{N}]/u

export interface Mark {
  at: number
  text: string
  hit: boolean
}

export function marks(text: string, query: string): Mark[] {
  const source = text.normalize('NFC')
  const accented = fold(query) !== query.normalize('NFC').toLowerCase()
  const key = accented ? (value: string) => value.normalize('NFC').toLowerCase() : fold
  const hay = key(source)
  if (hay.length !== source.length) return [{ at: 0, text: source, hit: false }]
  const hit = Array.from<boolean>({ length: source.length }).fill(false)
  for (const term of terms(query).map(key)) {
    for (let at = hay.indexOf(term); at >= 0; at = hay.indexOf(term, at + term.length)) {
      const end = at + term.length
      if (!LETTER.test(hay[at - 1] ?? ' ') && !LETTER.test(hay[end] ?? ' ')) hit.fill(true, at, end)
    }
  }
  const out: Mark[] = []
  for (let i = 0; i < source.length; i++) {
    const last = out.at(-1)
    if (last && last.hit === hit[i]) last.text += source[i]
    else out.push({ at: i, text: source[i] ?? '', hit: hit[i] ?? false })
  }
  return out
}
