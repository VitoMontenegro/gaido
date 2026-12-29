import { useEffect } from 'react'
import { Link, NavLink, Outlet, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { useBootstrapAuth, useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { useLogout } from '@gaido/api-client/hooks/useLogout'
import { useSyncGuestFavorites } from '@gaido/api-client/hooks/useFavorites'
import ErrorBoundary from '@gaido/ui-primitives/ErrorBoundary'
import DiscoverHeader from '../components/DiscoverHeader'
import DiscoverFooter from '../components/DiscoverFooter'
import CookieBanner from '../components/CookieBanner'
import { useTelegramBotURL } from '../hooks/useTelegramBotURL'
import { LocationProvider } from '../contexts/LocationContext'
import { userDisplayName } from '@gaido/api-client/api/auth'
import { isAuthEntry } from '@gaido/site-urls/site'
import { BUSINESS_FORM_PATH, forgetReturn, pendingReturn, rememberReturn } from '../lib/returnTo'
import { MY_CLASSIFIEDS_PATH } from '../lib/classifieds'

/** Після листа підтвердження чи OAuth людина опиняється на головній або в кабінеті — ведемо назад, куди вона йшла. */
function useReturnAfterLogin() {
  const { data: me } = useMe()
  const { pathname, search } = useLocation()
  const navigate = useNavigate()
  useEffect(() => {
    if (!me) return
    const target = pendingReturn()
    if (!target) return
    if (target === pathname + search) forgetReturn()
    else if (pathname === '/' || (pathname === '/account' && isAuthEntry(search))) navigate(target, { replace: true })
  }, [me, pathname, search, navigate])
}

function AccountNavLink({ to, children, end }: { to: string; children: React.ReactNode; end?: boolean }) {
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        `flex min-h-11 items-center rounded-xl px-3 py-2 text-sm transition ${isActive ? 'bg-teal-deep font-medium text-white' : 'text-ink hover:bg-tint'}`
      }
    >
      {children}
    </NavLink>
  )
}

export function DiscoverPublicLayout() {
  useTelegramBotURL()
  useReturnAfterLogin()
  useSyncGuestFavorites()
  return (
    <LocationProvider>
      <div className="servis-ui flex min-h-screen flex-col">
        <DiscoverHeader />
        <main className="flex-1">
          <ErrorBoundary>
            <Outlet />
          </ErrorBoundary>
        </main>
        <DiscoverFooter />
        <CookieBanner />
      </div>
    </LocationProvider>
  )
}

export function DiscoverAccountLayout() {
  const logout = useLogout()
  const { isLoading: authLoading } = useBootstrapAuth()
  const { data: me, isLoading, isError } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  // Шлях без basename розділу (/servis): саме такий розуміє перенаправлення після входу.
  const { pathname, search } = useLocation()
  useReturnAfterLogin()
  useSyncGuestFavorites()

  if (authLoading || isLoading) {
    return (
      <div className="container-site py-12">
        <div className="card text-muted">Завантаження…</div>
      </div>
    )
  }

  if (isError || !me) {
    // Форма бізнесу та «Мої оголошення» чекають на людину й після листа підтвердження.
    if (pathname === BUSINESS_FORM_PATH || pathname.startsWith(MY_CLASSIFIEDS_PATH)) rememberReturn(pathname + search)
    return <Navigate to="/login" replace state={{ from: pathname }} />
  }

  return (
    <LocationProvider>
      <div className="servis-ui min-h-screen">
        <DiscoverHeader />
        <div className="container-site grid gap-6 py-8 md:grid-cols-[240px_1fr]">
          <aside className="card h-fit space-y-1 p-4">
            <Link to="/" className="mb-1 flex min-h-11 items-center font-display text-lg font-medium text-teal-deep transition hover:opacity-75">
              ← На головну
            </Link>
            <p className="section-title-sm mb-4">Кабінет</p>
            <AccountNavLink to="/account" end>Огляд</AccountNavLink>
            <AccountNavLink to="/account/favorites">Обране</AccountNavLink>
            <AccountNavLink to="/account/settings">Налаштування</AccountNavLink>
            <AccountNavLink to="/account/provider">Мій бізнес</AccountNavLink>
            <AccountNavLink to={MY_CLASSIFIEDS_PATH}>Мої оголошення</AccountNavLink>
            {(isAdmin || isModerator) && (
              <>
                {isModerator && <AccountNavLink to="/moderator">Модератор</AccountNavLink>}
                {isAdmin && (
                  <>
                    <AccountNavLink to="/admin">Адмін</AccountNavLink>
                    <AccountNavLink to="/downloads?app=web-prod-2026">Деплой</AccountNavLink>
                  </>
                )}
              </>
            )}
            <p className="px-3 pt-3 text-xs text-muted">{userDisplayName(me)}</p>
            <button type="button" onClick={logout} className="mt-3 min-h-11 w-full rounded-xl px-3 py-2 text-left text-red-600 transition hover:bg-red-50">
              Вийти
            </button>
          </aside>
          <div className="min-w-0"><Outlet /></div>
        </div>
      </div>
    </LocationProvider>
  )
}

export function DiscoverAdminLayout() {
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
    return <Navigate to="/login" replace state={{ from: window.location.pathname }} />
  }

  if (!isAdmin && !isModerator) {
    return (
      <div className="flex min-h-screen flex-col">
        <DiscoverHeader />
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
      <DiscoverHeader />
      <div className="container-site grid gap-6 py-8 md:grid-cols-[240px_1fr]">
        <aside className="card h-fit space-y-1 p-4">
          <Link to="/" className="mb-3 block font-display text-lg font-medium text-teal-deep transition hover:opacity-75">
            ← На головну Servis
          </Link>
          {isModerator && <AccountNavLink to="/moderator">Модератор</AccountNavLink>}
          {isAdmin && (
            <>
              <AccountNavLink to="/admin">Адмін</AccountNavLink>
              <AccountNavLink to="/downloads?app=web-prod-2026">Деплой</AccountNavLink>
            </>
          )}
          <p className="px-3 pt-3 text-xs text-muted">{userDisplayName(me)}</p>
          <button type="button" onClick={logout} className="mt-3 min-h-11 w-full rounded-xl px-3 py-2 text-left text-red-600 transition hover:bg-red-50">
            Вийти
          </button>
        </aside>
        <div className="min-w-0">
          <ErrorBoundary>
            <Outlet />
          </ErrorBoundary>
        </div>
      </div>
      <CookieBanner />
    </div>
  )
}

export { LocationProvider }
