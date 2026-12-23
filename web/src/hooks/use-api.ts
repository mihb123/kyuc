import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { call, type Params } from '@/lib/api'
import type { Api } from '@/lib/api-types'

interface Options {
  enabled?: boolean
  keep?: boolean
}

export function useApi<K extends keyof Api>(path: K, params: Params = {}, { enabled = true, keep = false }: Options = {}) {
  return useQuery({
    queryKey: [path, params],
    queryFn: ({ signal }) => call(path, params, signal),
    placeholderData: keep ? keepPreviousData : undefined,
    enabled,
  })
}
