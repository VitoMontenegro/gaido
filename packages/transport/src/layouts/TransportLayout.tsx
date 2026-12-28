import { useEffect } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import ErrorBoundary from '@gaido/ui-primitives/ErrorBoundary'
import TransportHeader from '../components/TransportHeader'
import TransportFooter from '../components/TransportFooter'
import CookieBanner from '../components/CookieBanner'
import { forgetReturn, pendingReturn } from '../lib/returnTo'

/** Після листа підтвердження чи OAuth людина опиняється на головній — ведемо назад, куди вона йшла. */
function useReturnAfterLogin() {
  const { data: me } = useMe()
  const { pathname } = useLocation()
  const navigate = useNavigate()
  useEffect(() => {
    if (!me || pathname !== '/') return
    const target = pendingReturn()
    if (!target) return
    forgetReturn()
    navigate(target, { replace: true })
  }, [me, pathname, navigate])
}

export function TransportPublicLayout() {
  useReturnAfterLogin()
  return (
    <div className="flex min-h-screen flex-col">
      <TransportHeader />
      <main className="flex-1">
        <ErrorBoundary>
          <Outlet />
        </ErrorBoundary>
      </main>
      <TransportFooter />
      <CookieBanner />
    </div>
  )
}
