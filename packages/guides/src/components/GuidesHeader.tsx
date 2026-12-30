import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { userDisplayName } from '@gaido/api-client/api/auth'
import { guideApi } from '@gaido/api-client/api/client'
import { getAccessToken } from '@gaido/api-client/api/http'
import { useMe, useHasRole } from '@gaido/api-client/hooks/useAuth'
import BrandLogo from './BrandLogo'
import UserAvatar from './UserAvatar'
import { MobileMenuButton, MobileMenuPanel } from '@gaido/ui-primitives/MobileMenu'
import { cn } from '@gaido/ui-primitives/cn'
import { useSectionHeader } from '@gaido/ui-primitives/useSectionHeader'
import { SectionTopNav, sectionLinksExcept } from '@gaido/ui-primitives/SectionTopNav'
import { BellIcon as BellOutline } from '@heroicons/react/24/outline'
import { useFavorites, useSyncGuestFavorites } from '@gaido/api-client/hooks/useFavorites'
import NotificationBell from './NotificationBell'
import AccountExitButton from './AccountExitButton'

const GUIDES_NAV = [
  { to: '/search', label: 'Пошук' },
  { to: '/tours', label: 'Тури' },
  { to: '/countries', label: 'Країни' },
  { to: '/guides', label: 'Гіди' },
  { to: '/reviews', label: 'Відгуки' },
  { to: '/journal', label: 'Журнал' },
  { to: '/forums', label: 'Форум' },
] as const

const GUIDES_FORUM_NAV = { to: '/forums/gidam', label: 'Форум гідів' } as const

function navActive(pathname: string, to: string): boolean {
  if (to === '/') {
    return pathname === '/' || pathname === '/guides' || pathname.startsWith('/guides/') || pathname.startsWith('/guide/')
  }
  if (to === '/forums') {
    if (pathname === GUIDES_FORUM_NAV.to || pathname.startsWith(`${GUIDES_FORUM_NAV.to}/`)) return false
    return pathname === '/forums' || pathname.startsWith('/forums/')
  }
  return pathname === to || pathname.startsWith(`${to}/`)
}

export default function GuidesHeader() {
  const { data: me, isLoading } = useMe()
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  useSyncGuestFavorites()
  const { count } = useFavorites()
  const authPending = isLoading && !!getAccessToken()
  const isGuide = useHasRole('ROLE_GUIDE')
  const isAdmin = useHasRole('ROLE_ADMIN')
  const navItems = isGuide || isAdmin ? [...GUIDES_NAV, GUIDES_FORUM_NAV] : GUIDES_NAV
  const accountHref = isGuide ? '/account/guide' : '/account'
  const { data: guideDashboard } = useQuery({
    queryKey: ['guide-dashboard'],
    queryFn: () => guideApi.dashboard(),
    enabled: !!me && isGuide,
    staleTime: 5 * 60 * 1000,
  })
  const profileName = me ? (isGuide && guideDashboard?.display_name) || userDisplayName(me) : ''
  const profileAvatar = (isGuide ? guideDashboard?.avatar_url : undefined) || me?.avatar_url
  const homeOverlay = location.pathname === '/'
  const { mobile, showSections, solidHeader } = useSectionHeader(homeOverlay, 1024)

  useEffect(() => {
    setMenuOpen(false)
  }, [location.pathname])

  useEffect(() => {
    document.body.style.overflow = menuOpen ? 'hidden' : ''
    return () => {
      document.body.style.overflow = ''
    }
  }, [menuOpen])

  return (
    <>
      <header
        className={cn(
          'site-header fixed inset-x-0 top-0 z-50 transition-[background-color,border-color,box-shadow,backdrop-filter] duration-300',
          mobile
            ? 'border-b border-divider/80 bg-surface shadow-sm'
            : solidHeader
              ? 'border-b border-divider/80 bg-page/95 shadow-sm backdrop-blur-md'
              : 'site-header--overlay border-b border-transparent bg-transparent banner-nav',
        )}
      >
        <div className="container-site">
          {showSections && <SectionTopNav lightBackground={mobile} current="guides" className="relative z-10 -mb-1.5 hidden h-11 sm:flex md:-mb-3" />}
          <div className="flex h-14 min-w-0 items-center gap-2 md:h-18 md:gap-6">
            <BrandLogo compactOnMobile className="min-w-0" homeTo="/" variant={solidHeader ? 'default' : 'inverse'} />
            <nav className="ml-auto hidden items-center gap-1 lg:flex" aria-label="Головна навігація">
              {navItems.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  className={cn(
                    'whitespace-nowrap rounded-xl px-2 py-2 text-sm transition xl:px-3',
                    navActive(location.pathname, item.to)
                      ? solidHeader
                        ? 'bg-teal-deep text-white'
                        : 'bg-white/15 text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75),0_2px_12px_rgba(15,26,40,0.5)]'
                      : solidHeader
                        ? 'text-ink hover:bg-tint hover:text-ink'
                        : 'text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75),0_2px_12px_rgba(15,26,40,0.5)] hover:bg-white/20',
                  )}
                >
                  {item.label}
                </Link>
              ))}
            </nav>
            <div className="ml-auto flex h-9 shrink-0 items-center justify-end gap-1.5 md:gap-2 lg:ml-0">
              {me ? (
                <NotificationBell solidHeader={solidHeader} />
              ) : (
                <Link
                  to="/login"
                  className={cn(
                    'relative inline-flex h-9 w-9 items-center justify-center rounded-xl transition',
                    solidHeader
                      ? 'text-ink hover:bg-tint'
                      : 'text-white drop-shadow-[0_1px_3px_rgba(15,26,40,0.65)] hover:bg-white/20',
                  )}
                  aria-label="Сповіщення"
                >
                  <BellOutline className="h-5 w-5" />
                </Link>
              )}
              {authPending ? (
                <div
                  className={cn(
                    'h-9 w-full max-w-45 animate-pulse rounded-xl',
                    solidHeader ? 'bg-sand-100/80' : 'bg-white/15',
                  )}
                  aria-hidden
                />
              ) : me ? (
                <>
                  <Link
                    to={accountHref}
                    className={cn(
                      'inline-flex shrink-0 sm:hidden',
                      !solidHeader && 'ring-1 ring-white/30 rounded-full',
                    )}
                    aria-label="Особистий кабінет"
                  >
                    <UserAvatar avatar={profileAvatar} name={profileName} className="h-9 w-9" />
                  </Link>
                  <span className={cn('hidden text-sm xl:inline', solidHeader ? 'text-muted' : 'text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75)]')}>
                    {userDisplayName(me)}
                  </span>
                  <Link
                    to={accountHref}
                    className={cn('hidden py-2 sm:inline-flex', solidHeader ? 'btn-secondary' : 'btn-ghost text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75)] hover:bg-white/10')}
                  >
                    Кабінет
                  </Link>
                </>
              ) : (
                <Link
                  to="/login"
                  className={cn(
                    'px-2.5 py-1.5 text-sm md:py-2',
                    solidHeader ? 'btn-ghost' : 'btn-ghost text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75),0_2px_12px_rgba(15,26,40,0.5)] hover:bg-white/10',
                  )}
                >
                  Вхід
                </Link>
              )}
              <MobileMenuButton open={menuOpen} onToggle={() => setMenuOpen((v) => !v)} className="lg:hidden" />
            </div>
          </div>
        </div>
      </header>
      {(!homeOverlay || mobile) && (
        <div className={cn('site-header-spacer h-14 shrink-0 md:h-18', homeOverlay && 'sm:h-[94px] md:h-26')} aria-hidden />
      )}
      {menuOpen && (
        <div className="fixed inset-0 z-40 lg:hidden" role="presentation">
          <button type="button" className="absolute inset-0 bg-ink/25 backdrop-blur-[2px]" aria-label="Закрити меню" onClick={() => setMenuOpen(false)} />
          <MobileMenuPanel sections={showSections ? 'sm' : undefined}>
            <ul className="space-y-1">
              {navItems.map((item) => (
                <li key={item.to}>
                  <Link
                    to={item.to}
                    className={cn(
                      'flex min-h-11 items-center rounded-xl px-3 text-base font-medium transition',
                      navActive(location.pathname, item.to) ? 'text-teal-deep' : 'text-ink hover:bg-tint',
                    )}
                  >
                    {item.label}
                  </Link>
                </li>
              ))}
              <li>
                <Link to="/favorites" className={cn('flex min-h-11 items-center rounded-xl px-3 text-base font-medium transition', navActive(location.pathname, '/favorites') ? 'text-teal-deep' : 'text-ink hover:bg-tint')}>
                  Обране{count > 0 ? ` (${count})` : ''}
                </Link>
              </li>
            </ul>
            {homeOverlay && (
              <div className="mt-4 flex flex-wrap gap-4 border-t border-divider pt-4 sm:hidden">
                {sectionLinksExcept('guides').map((item) => (
                  <a key={item.id} href={item.href()} className="py-2 font-medium text-ink">{item.label}</a>
                ))}
              </div>
            )}
            <div className="mt-4 space-y-1 border-t border-divider pt-4">
              {authPending ? (
                <div className="h-11 animate-pulse rounded-xl bg-sand-100/80" aria-hidden />
              ) : me ? (
                <>
                  <Link
                    to={accountHref}
                    className="flex min-h-11 items-center gap-3 rounded-xl px-3 text-base font-medium text-ink transition hover:bg-tint"
                  >
                    <UserAvatar avatar={profileAvatar} name={profileName} className="h-8 w-8 shrink-0" />
                    <span>Особистий кабінет</span>
                  </Link>
                  <p className="px-3 text-xs text-muted-light">{userDisplayName(me)}</p>
                  <AccountExitButton onExit={() => setMenuOpen(false)} />
                </>
              ) : (
                <Link to="/login" className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-tint">
                  Вхід
                </Link>
              )}
            </div>
          </MobileMenuPanel>
        </div>
      )}
    </>
  )
}
