import { useQuery } from '@tanstack/react-query'
import { auth } from '@/lib/api'

export function useMe() {
  return useQuery({ queryKey: ['me'], queryFn: ({ signal }) => auth.me(signal), staleTime: 5 * 60_000 })
}
