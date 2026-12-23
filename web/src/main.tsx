import '@/index.css'
import { CSPProvider } from '@base-ui/react/csp-provider'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { App } from '@/app/app'
import { TooltipProvider } from '@/components/ui/tooltip'
import { startTheme } from '@/lib/theme'

const client = new QueryClient({ defaultOptions: { queries: { staleTime: 15_000, retry: false } } })
const root = document.getElementById('root')
if (!root) throw new Error('Thiếu phần tử #root trong index.html')

startTheme()
createRoot(root).render(
  <StrictMode>
    <CSPProvider disableStyleElements>
      <QueryClientProvider client={client}>
        <BrowserRouter>
          <TooltipProvider delay={150}>
            <App />
          </TooltipProvider>
        </BrowserRouter>
      </QueryClientProvider>
    </CSPProvider>
  </StrictMode>,
)
