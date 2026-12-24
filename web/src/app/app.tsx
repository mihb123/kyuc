import { Navigate, Route, Routes } from 'react-router'
import { Shell } from '@/app/shell'
import { Failed } from '@/components/shared/state'
import { CommitsPage } from '@/features/commits/commits-page'
import { DevicesPage } from '@/features/account/devices-page'
import { LoginPage } from '@/features/account/login-page'
import { DecisionsPage } from '@/features/decisions/decisions-page'
import { OverviewPage } from '@/features/overview/overview-page'
import { RangePage } from '@/features/range/range-page'
import { SearchPage } from '@/features/search/search-page'
import { SessionPage } from '@/features/sessions/session-page'
import { SessionsPage } from '@/features/sessions/sessions-page'
import { useMe } from '@/hooks/use-me'

export function App() {
  const me = useMe()
  if (me.isError) {
    return (
      <main className="mx-auto max-w-md p-6">
        <Failed error={me.error} retry={() => void me.refetch()} />
      </main>
    )
  }
  if (!me.data) return null
  if (!me.data.signed_in) return <LoginPage me={me.data} />
  return (
    <Routes>
      <Route element={<Shell />}>
        <Route index element={<OverviewPage />} />
        <Route path="commits" element={<CommitsPage />} />
        <Route path="range" element={<RangePage />} />
        <Route path="sessions" element={<SessionsPage />} />
        <Route path="session" element={<SessionPage />} />
        <Route path="decisions" element={<DecisionsPage />} />
        <Route path="search" element={<SearchPage />} />
        {!me.data.local && <Route path="devices" element={<DevicesPage me={me.data} />} />}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
