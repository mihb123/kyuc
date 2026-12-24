import type { Api } from '@/lib/api-types'
import { lang, t } from '@/lib/i18n'

export type Params = Record<string, string | number | undefined>

export async function call<K extends keyof Api>(path: K, params: Params, signal?: AbortSignal): Promise<Api[K]> {
  const query = new URLSearchParams({ lang })
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') query.set(key, String(value))
  }
  const res = await fetch(`/api/${path}?${query}`, { signal }).catch((cause: unknown) => {
    if (signal?.aborted) throw cause
    throw new Error(t.problem.offline, { cause })
  })
  const text = await res.text()
  if (!res.ok) throw new Error(problem(text, res.status))
  return JSON.parse(text) as Api[K]
}

function problem(text: string, status: number): string {
  try {
    const body: unknown = JSON.parse(text)
    if (typeof body === 'object' && body !== null && 'error' in body && typeof body.error === 'string') return body.error
  } catch {
    return text.trim() || t.problem.status(status)
  }
  return t.problem.status(status)
}
