import { Link, NavLink, Outlet, Navigate, useLocation } from 'react-router-dom'
import { useBootstrapAuth, useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { useLogout } from '@gaido/api-client/hooks/useLogout'
import { useStopImpersonation } from '@gaido/api-client/hooks/useStopImpersonation'
import { useNotifications } from '@gaido/api-client/hooks/useNotifications'
import ErrorBoundary from '@gaido/ui-primitives/ErrorBoundary'
import GuidesHeader from '../components/GuidesHeader'
import GuidesFooter from '../components/GuidesFooter'
import CookieBanner from '../components/CookieBanner'
import { useTelegramBotURL } from '../hooks/useTelegramBotURL'
import AccountNavLink from '../components/crm/AccountNavLink'
import MyProfilesNav from '../components/crm/MyProfilesNav'
import { userDisplayName } from '@gaido/api-client/api/auth'

export function GuidesPublicLayout() {
  useTelegramBotURL()

  return (
    <div className="flex min-h-screen min-w-0 flex-col">
      <GuidesHeader />
      <main className="min-w-0 flex-1">
        <ErrorBoundary>
          <Outlet />
        </ErrorBoundary>
      </main>
      <GuidesFooter />
      <CookieBanner />
    </div>
  )
}

export function GuidesAccountLayout() {
  const { pathname } = useLocation()
  const logout = useLogout()
  const stopImpersonation = useStopImpersonation()
  const { isLoading: authLoading } = useBootstrapAuth()
  const { data: me, isLoading, isError } = useMe()
  const isGuide = useHasRole('ROLE_GUIDE')
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const { unread } = useNotifications()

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

  return (
    <div className="min-h-screen">
      <GuidesHeader />
      {isGuide && pathname.startsWith('/account/guide') && (
        <>
          <nav aria-label="Навігація кабінету гіда" className="fixed inset-x-0 top-14 z-30 border-b border-divider bg-white shadow-sm md:hidden">
            <div className="grid h-12 grid-cols-5 px-1">
              {[
                { to: '/account/guide', label: 'Головна', end: true },
                { to: '/account/guide/inquiries', label: 'Заявки' },
                { to: '/account/guide/excursions', label: 'Екскурсії' },
                { to: '/account/guide/calendar', label: 'Календар' },
                { to: '/account/guide/more', label: 'Ще' },
              ].map((item) => {
                const moreActive = item.label === 'Ще' && ['/profile', '/documents', '/reviews', '/articles', '/instructions', '/billing', '/clients', '/stats'].some((path) => pathname.startsWith(`/account/guide${path}`))
                return (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    end={item.end}
                    className={({ isActive }) => `flex min-w-0 items-center justify-center border-b-2 px-1 text-center text-xs font-semibold ${isActive || moreActive ? 'border-teal text-teal-dark' : 'border-transparent text-stone-600'}`}
                  >
                    {item.label}
                  </NavLink>
                )
              })}
            </div>
          </nav>
          <div className="h-12 md:hidden" aria-hidden="true" />
        </>
      )}
      <div className="container-site grid gap-6 py-8 md:grid-cols-[240px_1fr]">
        <aside className={`${isGuide && pathname.startsWith('/account/guide') ? 'hidden md:block' : ''} card h-fit space-y-1 p-4`}>
          <Link to="/" className="mb-3 block font-display text-lg font-medium text-ink transition hover:opacity-75">
            ← На головну
          </Link>
          <p className="section-title-sm mb-4">Кабінет</p>
          {isGuide ? (
            <>
              <AccountNavLink
                to="/account/guide"
                exceptPrefixes={[
                  '/account/guide/profile',
                  '/account/guide/documents',
                  '/account/guide/excursions',
                  '/account/guide/reviews',
                  '/account/guide/articles',
                  '/account/guide/instructions',
                  '/account/guide/billing',
                ]}
              >
                Кабінет{unread > 0 ? ` (${unread})` : ''}
              </AccountNavLink>
              <AccountNavLink to="/account/guide/profile" alsoPrefixes={['/account/guide/documents']}>
                Профіль
              </AccountNavLink>
              <MyProfilesNav />
              <AccountNavLink to="/account/guide/reviews">Відгуки</AccountNavLink>
              <AccountNavLink to="/account/guide/articles">Статті</AccountNavLink>
              <AccountNavLink to="/account/guide/instructions">Інструкції</AccountNavLink>
            </>
          ) : (
            <>
              <AccountNavLink to="/account/inquiries">Заявки гідам</AccountNavLink>
              <AccountNavLink to="/account/settings">Налаштування</AccountNavLink>
            </>
          )}
          {(isAdmin || isModerator) && (
            <>

              {isModerator && <AccountNavLink to="/moderator">Модератор</AccountNavLink>}
              {isAdmin && (
                <>
                  <AccountNavLink to="/admin">Аналітика</AccountNavLink>
                  <AccountNavLink to="/downloads?app=web-prod-2026">Деплой</AccountNavLink>
                </>
              )}
            </>
          )}
          <p className="px-3 pt-3 text-xs text-muted-light">{userDisplayName(me)}</p>
          <button
            type="button"
            onClick={me.impersonation?.active ? stopImpersonation : logout}
            className="mt-3 w-full rounded-xl px-3 py-2 text-left text-red-600 transition hover:bg-red-50"
          >
            {me.impersonation?.active ? 'Повернутися в адмінку' : 'Вийти'}
          </button>
          {!isGuide && (
              <AccountNavLink to="/account/guide/profile">Стати гідом</AccountNavLink>
          )}
        </aside>
        <div className="min-w-0">
          {isGuide && pathname.startsWith('/account/guide') && (
            <div className="mb-4 md:hidden">
              <MyProfilesNav />
            </div>
          )}
          <Outlet />
        </div>
      </div>

    </div>
  )
}

export function GuidesAdminLayout() {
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
      <div className="min-h-screen">
        <GuidesHeader />
        <div className="container-site py-12">
          <div className="card space-y-2">
            <h1 className="font-display text-xl font-bold">Доступ заборонено</h1>
            <p className="text-sm text-muted">Ця сторінка доступна лише адміністраторам.</p>
            <Link to="/" className="link-accent text-sm">
              На головну
            </Link>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="admin-ui min-h-screen">
      <GuidesHeader />
      <div className="container-site grid gap-6 py-8 md:grid-cols-[240px_1fr]">
        <aside className="card h-fit space-y-1 p-4">
          <Link to="/" className="mb-3 block font-display text-lg font-medium text-ink transition hover:opacity-75">
            ← На головну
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
    </div>
  )
}
