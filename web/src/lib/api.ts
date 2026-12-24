import type { Api, Me, Token } from '@/lib/api-types'
import { lang, t } from '@/lib/i18n'

export type Params = Record<string, string | number | undefined>

export class SignedOut extends Error {}

export async function send<T>(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  const res = await fetch(`${path}${path.includes('?') ? '&' : '?'}lang=${lang}`, { method, signal, headers: body === undefined ? undefined : { 'Content-Type': 'application/json' }, body: body === undefined ? undefined : JSON.stringify(body) }).catch((cause: unknown) => {
    if (signal?.aborted) throw cause
    throw new Error(t.problem.offline, { cause })
  })
  const text = await res.text()
  if (res.status === 401) throw new SignedOut(problem(text, res.status))
  if (!res.ok) throw new Error(problem(text, res.status))
  return JSON.parse(text) as T
}

export const auth = {
  me: (signal?: AbortSignal) => send<Me>('GET', '/auth/me', undefined, signal),
  login: (name: string, token?: string) => send<Me>('POST', '/auth/login', { name, token, browser: true }),
  logout: () => send<unknown>('POST', '/auth/logout'),
  tokens: (signal?: AbortSignal) => send<Token[]>('GET', '/auth/tokens', undefined, signal),
  create: (name: string) => send<{ token: string }>('POST', '/auth/tokens', { name }),
  revoke: (id: string) => send<unknown>('DELETE', `/auth/tokens/${encodeURIComponent(id)}`),
}

export async function call<K extends keyof Api>(path: K, params: Params, signal?: AbortSignal): Promise<Api[K]> {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') query.set(key, String(value))
  }
  return send<Api[K]>('GET', `/api/${path}?${query}`, undefined, signal)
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
