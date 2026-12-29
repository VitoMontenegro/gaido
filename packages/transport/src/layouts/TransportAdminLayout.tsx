import { Link, NavLink, Outlet, Navigate, useLocation } from 'react-router-dom'
import { useBootstrapAuth, useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { useLogout } from '@gaido/api-client/hooks/useLogout'
import ErrorBoundary from '@gaido/ui-primitives/ErrorBoundary'
import TransportHeader from '../components/TransportHeader'
import CookieBanner from '../components/CookieBanner'
import { userDisplayName } from '@gaido/api-client/api/auth'

function AccountNavLink({ to, children }: { to: string; children: React.ReactNode }) {
  return (
    <NavLink
      to={to}
      className={({ isActive }) =>
        `block rounded-xl px-3 py-2 text-sm transition ${isActive ? 'bg-teal-deep font-medium text-white' : 'text-ink hover:bg-tint'}`
      }
    >
      {children}
    </NavLink>
  )
}

export function TransportAdminLayout() {
  const { pathname, search } = useLocation()
  const logout = useLogout()
  const { isLoading: authLoading } = useBootstrapAuth()
  const { data: me, isLoading, isError } = useMe()
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isAdmin = useHasRole('ROLE_ADMIN')

  if (authLoading || isLoading) {
    return (
      <div className="container-site py-12">
        <div className="card text-muted">Завантаження…</div>
      </div>
    )
  }

  if (isError || !me) {
    return <Navigate to="/login" replace state={{ from: `${pathname}${search}` }} />
  }

  if (!isAdmin && !isModerator) {
    return (
      <div className="flex min-h-screen flex-col">
        <TransportHeader />
        <div className="container-site py-12">
          <div className="card space-y-2">
            <h1 className="font-display text-xl font-bold">Доступ заборонено</h1>
            <p className="text-sm text-muted">Ця сторінка доступна лише адміністраторам.</p>
            <Link to="/" className="link-accent text-sm">На головну</Link>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="admin-ui min-h-screen">
      <TransportHeader />
      <div className="container-site grid gap-6 py-8 md:grid-cols-[240px_1fr]">
        <aside className="card h-fit space-y-1 p-4">
          <Link to="/" className="mb-3 block font-display text-lg font-medium text-teal-deep transition hover:opacity-75">
            ← На головну Vezu
          </Link>
          {isModerator && <AccountNavLink to="/moderator">Модератор</AccountNavLink>}
          {isAdmin && (
            <>
              <AccountNavLink to="/admin">Аналітика</AccountNavLink>
              <AccountNavLink to="/downloads?app=web-prod-2026">Деплой</AccountNavLink>
            </>
          )}
          <p className="px-3 pt-3 text-xs text-muted-light">{userDisplayName(me)}</p>
          <button type="button" onClick={logout} className="mt-3 w-full rounded-xl px-3 py-2 text-left text-red-600 transition hover:bg-red-50">
            Вийти
          </button>
        </aside>
        <div>
          <ErrorBoundary>
            <Outlet />
          </ErrorBoundary>
        </div>
      </div>
      <CookieBanner />
    </div>
  )
}
