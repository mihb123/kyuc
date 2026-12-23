import { Navigate, Route, Routes } from 'react-router'
import { Shell } from '@/app/shell'
import { CommitsPage } from '@/features/commits/commits-page'
import { DecisionsPage } from '@/features/decisions/decisions-page'
import { OverviewPage } from '@/features/overview/overview-page'
import { RangePage } from '@/features/range/range-page'
import { SearchPage } from '@/features/search/search-page'
import { SessionPage } from '@/features/sessions/session-page'
import { SessionsPage } from '@/features/sessions/sessions-page'

export function App() {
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
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
