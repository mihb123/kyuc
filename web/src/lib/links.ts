import { useMemo } from 'react'
import { useLocation, useSearchParams } from 'react-router'
import type { Params } from '@/lib/api'

export function url(path: string, params: Params): string {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') query.set(key, String(value))
  }
  const text = query.toString()
  return text ? `${path}?${text}` : path
}

export function splitRef(ref: string): { uid: string; n: number | undefined } {
  const [uid = '', n] = ref.split('#')
  return { uid, n: n ? Number(n) : undefined }
}

export interface Links {
  project: string
  to: (path: string, params?: Params) => string
  session: (ref: string, n?: number) => string
  range: (from: string, to: string) => string
}

export function useLinks(): Links {
  const [params] = useSearchParams()
  const project = params.get('p') ?? ''
  return useMemo(() => {
    const to = (path: string, extra: Params = {}) => url(path, { p: project, ...extra })
    return {
      project,
      to,
      session: (ref, n) => {
        const target = splitRef(ref)
        return to('/session', { ref: target.uid, n: n ?? target.n })
      },
      range: (from, end) => to('/range', { from, to: end }),
    }
  }, [project])
}

export function useParamSetter(): (changes: Params, replace?: boolean) => void {
  const [, setParams] = useSearchParams()
  return (changes, replace = true) =>
    setParams(
      (old) => {
        const next = new URLSearchParams(old)
        for (const [key, value] of Object.entries(changes)) {
          if (value === undefined || value === '') next.delete(key)
          else next.set(key, String(value))
        }
        return next
      },
      { replace },
    )
}

export const usePath = (): string => useLocation().pathname
