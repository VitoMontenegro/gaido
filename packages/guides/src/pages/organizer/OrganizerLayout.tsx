import { Link, NavLink, Navigate, Outlet, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { toursApi } from '@gaido/api-client/api/tours'
import { getAccessToken } from '@gaido/api-client/api/http'
import { useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import { Seo } from '../../lib/seo'

export function useOrganizerAccount() {
  const { data: me } = useMe()
  return useQuery({
    queryKey: ['organizer-account'],
    queryFn: () => toursApi.account(),
    enabled: !!me,
    staleTime: 30_000,
  })
}

const TABS = [
  { to: '/account/tours', label: 'Огляд', end: true },
  { to: '/account/tours/list', label: 'Мої тури' },
  { to: '/account/tours/inquiries', label: 'Заявки' },
  { to: '/account/tours/profile', label: 'Профіль організатора' },
  { to: '/account/tours/tariffs', label: 'Тарифи' },
] as const

function tabClass({ isActive }: { isActive: boolean }) {
  return isActive
    ? 'rounded-xl bg-teal-deep px-4 py-2 text-sm font-medium text-white'
    : 'rounded-xl border border-border bg-surface px-4 py-2 text-sm font-medium text-ink transition hover:bg-tint'
}

/** Кабінет організатора турів (за зразком кабінету гіда). Доступний гідам і не-гідам. */
export default function OrganizerLayout() {
  const { data: me, isLoading: meLoading } = useMe()
  const { pathname } = useLocation()
  const isGuide = useHasRole('ROLE_GUIDE')
  const account = useOrganizerAccount()

  if (!getAccessToken()) return <Navigate to="/register/organizer" replace state={{ from: pathname }} />
  if (meLoading || account.isLoading) return <div className="card text-sm text-stone-500">Завантаження…</div>
  if (!me) return <Navigate to="/login" replace state={{ from: pathname }} />

  const organizer = account.data?.organizer
  const unread = account.data?.unread ?? 0
  const onProfile = pathname.startsWith('/account/tours/profile') || pathname.startsWith('/account/tours/tariffs')
  if (!organizer && !onProfile && pathname !== '/account/tours') {
    return <Navigate to="/account/tours/profile" replace />
  }

  return (
    <>
      <Seo title={pageTitle('Кабінет організатора турів')} path="/account/tours" noIndex />
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h1 className="font-display text-2xl font-bold">Кабінет турів</h1>
            <p className="mt-1 text-sm text-stone-600">
              {organizer ? organizer.name : 'Заповніть профіль організатора, щоб додавати тури'}
              {organizer?.status === 'blocked' && <span className="ml-2 text-red-600">· кабінет заблоковано</span>}
            </p>
          </div>
          {isGuide && (
            <Link to="/account/guide" className="btn-secondary py-2 text-sm">
              ← Кабінет гіда
            </Link>
          )}
        </div>
        <nav className="flex flex-wrap gap-2" aria-label="Розділи кабінету турів">
          {TABS.filter((t) => organizer || t.to === '/account/tours/profile' || t.to === '/account/tours/tariffs' || t.to === '/account/tours').map((t) => (
            <NavLink key={t.to} to={t.to} end={'end' in t ? t.end : false} className={tabClass}>
              {t.label}
              {t.to === '/account/tours/inquiries' && unread > 0 && (
                <span className="ml-1.5 rounded-full bg-teal px-1.5 py-0.5 text-[11px] text-white">{unread}</span>
              )}
            </NavLink>
          ))}
        </nav>
        <Outlet />
      </div>
    </>
  )
}
