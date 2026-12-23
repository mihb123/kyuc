import { useEffect } from 'react'
import { useStable } from '@/hooks/use-stable'

export function useDebounced(value: string, committed: string, commit: (value: string) => void): void {
  const run = useStable(commit)
  useEffect(() => {
    if (value === committed) return undefined
    const id = setTimeout(() => run(value), 500)
    return () => clearTimeout(id)
  }, [value, committed, run])
}
