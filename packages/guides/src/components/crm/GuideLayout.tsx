import { NavLink, Outlet, useLocation } from 'react-router-dom'
import { useHasRole } from '@gaido/api-client/hooks/useAuth'
import { Seo } from '../../lib/seo'
import { pageTitle } from '@gaido/site-urls/brand'

const WORK = [
  { to: '/account/guide', label: 'Сьогодні', end: true },
  { to: '/account/guide/inquiries', label: 'Заявки' },
  { to: '/account/guide/calendar', label: 'Календар' },
  { to: '/account/guide/clients', label: 'Клієнти' },
  { to: '/account/guide/stats', label: 'Статистика' },
] as const

function tabClass({ isActive }: { isActive: boolean }) {
  return isActive
    ? 'rounded-xl bg-teal-deep px-4 py-2 text-sm font-medium text-white'
    : 'rounded-xl border border-border bg-surface px-4 py-2 text-sm font-medium text-ink transition hover:bg-tint'
}

export default function GuideLayout() {
  const isGuide = useHasRole('ROLE_GUIDE')
  const { pathname } = useLocation()
  const becoming = !isGuide
  const title = becoming ? 'Стати гідом' : pathname.startsWith('/account/guide/more') ? 'Кабінет' : 'Кабінет гіда'

  return (
    <>
      <Seo title={pageTitle(title)} path="/account/guide" noIndex />
      <div className="space-y-5">
        <div>
          <h1 className="font-display text-2xl font-bold">{title}</h1>
          <p className="mt-1 text-sm text-stone-600">
            {becoming
              ? 'Заповніть профіль гіда на цьому акаунті — після цього можна додати екскурсії'
              : 'Заявки, екскурсії та ваш робочий календар'}
          </p>
        </div>
        {isGuide ? (
          <>
            <nav className="hidden flex-wrap gap-2 md:flex">
              {WORK.map((tab) => (
                <NavLink key={tab.to} to={tab.to} end={'end' in tab ? tab.end : false} className={tabClass}>
                  {tab.label}
                </NavLink>
              ))}
            </nav>
          </>
        ) : (
          <nav className="flex flex-wrap gap-2">
            <NavLink to="/account/guide/profile" className={tabClass}>
              Профіль
            </NavLink>
          </nav>
        )}
        <Outlet />
      </div>

    </>
  )
}
