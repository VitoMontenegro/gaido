import { useEffect } from 'react'
import { Link, NavLink, Outlet, Navigate, useLocation } from 'react-router-dom'
import { useBootstrapAuth, useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { useQuery } from '@tanstack/react-query'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { carrierTypeNames } from '../lib/carrierLabels'
import { useLogout } from '@gaido/api-client/hooks/useLogout'
import TransportHeader from '../components/TransportHeader'
import TransportFooter from '../components/TransportFooter'
import CarrierBadge from '../components/CarrierBadge'
import CookieBanner from '../components/CookieBanner'
import ErrorBoundary from '@gaido/ui-primitives/ErrorBoundary'
import { forgetReturn } from '../lib/returnTo'

function AccountNavLink({ to, children, end }: { to: string; children: React.ReactNode; end?: boolean }) {
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        `block min-h-11 rounded-xl px-3 py-3 text-sm transition ${isActive ? 'bg-sand-100 font-medium text-ink' : 'text-ink hover:bg-sand-100'}`
      }
    >
      {children}
    </NavLink>
  )
}

export function TransportAccountLayout() {
  const logout = useLogout()
  const { isLoading: authLoading } = useBootstrapAuth()
  const { data: me, isLoading, isError } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isCarrier = useHasRole('ROLE_CARRIER')
  const { pathname, search, hash } = useLocation()

  const { data: carrier } = useQuery({
    queryKey: ['carrier-account'],
    queryFn: () => carrierApi.account(),
    enabled: Boolean(me) && isCarrier,
  })

  useEffect(() => {
    if (me) forgetReturn()
  }, [me])

  if (authLoading || isLoading) {
    return (
      <div className="container-site py-12">
        <div className="card text-muted">Завантаження…</div>
      </div>
    )
  }

  if (isError || !me) {
    return <Navigate to="/login" replace state={{ from: `${pathname}${search}${hash}` }} />
  }

  if (isAdmin || isModerator) {
    return <Navigate to="/admin" replace />
  }

  const profile = isCarrier ? carrier?.profile : undefined
  const photo = profile?.avatar_url || carrier?.vehicles?.find((v) => v.photo_url)?.photo_url
  const name = profile?.display_name || [me.first_name, me.last_name].filter(Boolean).join(' ')

  return (
    <div className="flex min-h-screen flex-col">
      <TransportHeader />
      <main className="flex-1">
        <ErrorBoundary>
          {isCarrier && (
            <p className="container-site pt-10 text-3xl font-black uppercase text-ink sm:text-4xl">Кабінет перевізника</p>
          )}
          <div className="container-site grid gap-8 py-10 lg:grid-cols-[220px_1fr]">
            <aside className="card h-fit space-y-1 p-3">
              <div className="flex items-center gap-3 px-3 py-2">
                {photo && <img src={resolveMediaUrl(photo)} alt="" className="h-12 w-12 shrink-0 rounded-full object-cover" />}
                <div className="min-w-0">
                  <p className="break-words text-sm font-medium text-ink">{name}</p>
                  {profile && <p className="text-xs text-muted">{carrierTypeNames[profile.carrier_type]}</p>}
                </div>
              </div>
              <CarrierBadge show={profile?.documents_complete} className="px-3" />
              {isCarrier ? (
                <>
                  <AccountNavLink to="/account/carrier" end>Мій профіль</AccountNavLink>
                  <AccountNavLink to="/account/vehicles">Мої авто</AccountNavLink>
                  <AccountNavLink to="/account/documents">Документи</AccountNavLink>
                  <AccountNavLink to="/account/rides">Мої рейси</AccountNavLink>
                  {carrier?.provider_id && (
                    <Link to={`/reviews?provider_id=${carrier.provider_id}`} className="block min-h-11 rounded-xl px-3 py-3 text-sm text-ink hover:bg-sand-100">
                      Відгуки
                    </Link>
                  )}
                  <AccountNavLink to="/account/carrier/billing">Підписка</AccountNavLink>
                  <AccountNavLink to="/account/settings">Налаштування</AccountNavLink>
                  <AccountNavLink to="/account/bookings">Мої бронювання</AccountNavLink>
                </>
              ) : (
                <>
                  <AccountNavLink to="/account/bookings">Мої бронювання</AccountNavLink>
                  <AccountNavLink to="/account/carrier">Стати перевізником</AccountNavLink>
                  <AccountNavLink to="/account/settings">Налаштування</AccountNavLink>
                </>
              )}
              <Link to="/" className="block min-h-11 rounded-xl px-3 py-3 text-sm text-ink hover:bg-sand-100">
                Пошук рейсів
              </Link>
              <button type="button" className="mt-2 min-h-11 w-full rounded-xl px-3 py-2 text-left text-sm text-muted hover:bg-sand-100" onClick={() => logout()}>
                Вийти
              </button>
            </aside>
            <div>
              <Outlet />
            </div>
          </div>
        </ErrorBoundary>
      </main>
      <TransportFooter />
      <CookieBanner />
    </div>
  )
}
