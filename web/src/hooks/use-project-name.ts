import { useApi } from '@/hooks/use-api'
import { useLinks } from '@/lib/links'

export function useProjectName(): string {
  const { project } = useLinks()
  const { data } = useApi('projects')
  return data?.find((p) => p.uid === project)?.name ?? ''
}
