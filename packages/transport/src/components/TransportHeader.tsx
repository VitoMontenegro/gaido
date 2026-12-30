import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { userDisplayName } from '@gaido/api-client/api/auth'
import { getAccessToken } from '@gaido/api-client/api/http'
import { useMe, useHasRole } from '@gaido/api-client/hooks/useAuth'
import { MobileMenuButton, MobileMenuPanel } from '@gaido/ui-primitives/MobileMenu'
import { cn } from '@gaido/ui-primitives/cn'
import { useSectionHeader } from '@gaido/ui-primitives/useSectionHeader'
import { SectionTopNav, sectionLinksExcept } from '@gaido/ui-primitives/SectionTopNav'
import UserAvatar from '@gaido/ui-primitives/UserAvatar'
import AccountExitButton from '@gaido/ui-primitives/AccountExitButton'
import BrandLogo from './BrandLogo'

const VEZU_NAV = [
  { to: '/search', label: 'Пошук' },
  { to: '/cities', label: 'Напрямки' },
  { to: '/carriers', label: 'Перевізники' },
  { to: '/reviews', label: 'Відгуки' },
] as const

function accountHref(roles: string[]): string {
  if (roles.includes('ROLE_ADMIN')) return '/admin'
  if (roles.includes('ROLE_MODERATOR')) return '/moderator'
  if (roles.includes('ROLE_CARRIER')) return '/account/rides'
  return '/account/bookings'
}

function addRideTarget(me?: { roles: string[] } | null): { to: string; state?: { from?: string; next?: string } } {
  if (!me) return { to: '/login', state: { from: '/account/rides/new' } }
  if (me.roles.includes('ROLE_CARRIER')) return { to: '/account/rides/new' }
  return { to: '/account/carrier', state: { next: '/account/rides/new' } }
}

function navActive(pathname: string, to: string): boolean {
  if (to === '/search') return pathname === '/search' || pathname.startsWith('/routes/')
  return pathname === to || pathname.startsWith(`${to}/`)
}

export default function TransportHeader() {
  const { data: me, isLoading } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isStaff = isAdmin || isModerator
  const authPending = isLoading && !!getAccessToken()
  const cabinetHref = me ? accountHref(me.roles) : '/login'
  const profileName = me ? userDisplayName(me) : ''
  const location = useLocation()
  const ride = addRideTarget(me)
  const [menuOpen, setMenuOpen] = useState(false)
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const homeOverlay = location.pathname === '/'
  const { mobile, showSections, solidHeader } = useSectionHeader(homeOverlay, 851)

  useEffect(() => {
    setMenuOpen(false)
  }, [location.pathname])

  useEffect(() => {
    if (!menuOpen) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      setMenuOpen(false)
      menuButtonRef.current?.focus()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [menuOpen])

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
              : 'border-b border-transparent bg-transparent',
        )}
      >
        <div className="container-site">
          {showSections && (
            // Від'ємний відступ: посилання мають 44px для натискання, а рядок меню лишається на місці.
            <SectionTopNav lightBackground={mobile} current="transport" className="relative z-10 -mb-1.5 hidden h-11 sm:flex md:-mb-3" linkClassName="inline-flex min-h-11 min-w-11 items-center justify-center" />
          )}
          <div className="flex h-14 items-center gap-3 md:h-18 min-[961px]:gap-6">
            <BrandLogo compactOnMobile className="min-h-11" homeTo="/" variant={solidHeader ? 'default' : 'inverse'} />
            <nav className="ml-auto hidden items-center min-[851px]:flex min-[961px]:gap-1" aria-label="Головна навігація">
              {VEZU_NAV.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  className={cn(
                    'inline-flex min-h-11 items-center whitespace-nowrap rounded-xl px-2 py-2 text-sm transition min-[961px]:px-3',
                    navActive(location.pathname, item.to)
                      ? solidHeader
                        ? 'bg-teal-deep text-white'
                        : 'bg-white/15 text-white'
                      : solidHeader
                        ? 'text-ink hover:bg-tint'
                        : 'text-white/90 hover:bg-white/10',
                  )}
                >
                  {item.label}
                </Link>
              ))}
            </nav>
            <div className="ml-auto flex h-11 items-center justify-end gap-1.5 whitespace-nowrap md:gap-2 min-[851px]:ml-0">
              {!isStaff && (
                <Link
                  to={ride.to}
                  state={ride.state}
                  className={cn(
                    'hidden min-h-11 px-3 py-2 text-sm sm:inline-flex',
                    solidHeader ? 'btn-secondary' : 'btn-ghost text-white hover:bg-white/10',
                  )}
                >
                  Додати рейс
                </Link>
              )}
              {authPending ? (
                <div
                  className={cn(
                    'h-9 w-9 animate-pulse rounded-full sm:w-24 sm:rounded-xl',
                    solidHeader ? 'bg-sand-100/80' : 'bg-white/15',
                  )}
                  aria-hidden
                />
              ) : me ? (
                <>
                  <Link
                    to={cabinetHref}
                    className={cn(
                      'inline-flex shrink-0 sm:hidden',
                      !solidHeader && 'rounded-full ring-1 ring-white/30',
                    )}
                    aria-label={isStaff ? 'Панель адміністратора' : 'Особистий кабінет'}
                  >
                    <UserAvatar avatar={me.avatar_url} name={profileName} className="h-9 w-9" />
                  </Link>
                  <Link
                    to={cabinetHref}
                    className={cn('hidden min-h-11 py-2 sm:inline-flex', solidHeader ? 'btn-secondary' : 'btn-ghost text-white hover:bg-white/10')}
                  >
                    {isStaff ? 'Адмін' : 'Кабінет'}
                  </Link>
                </>
              ) : (
                <Link
                  to="/login"
                  className={cn(
                    'min-h-11 px-2.5 py-1.5 text-sm md:py-2',
                    solidHeader ? 'btn-ghost' : 'btn-ghost text-white hover:bg-white/10',
                  )}
                >
                  Вхід
                </Link>
              )}
              <MobileMenuButton ref={menuButtonRef} open={menuOpen} onToggle={() => setMenuOpen((v) => !v)} className="min-[851px]:hidden" />
            </div>
          </div>
        </div>
      </header>
      {(!homeOverlay || mobile) && (
        <div className={cn('site-header-spacer h-14 shrink-0 md:h-18', homeOverlay && 'sm:h-[94px] md:h-26')} aria-hidden />
      )}
      {menuOpen && (
        <div className="fixed inset-0 z-40 min-[851px]:hidden" role="presentation">
          <button type="button" className="absolute inset-0 bg-ink/25 backdrop-blur-[2px]" aria-label="Закрити меню" onClick={() => setMenuOpen(false)} />
          <MobileMenuPanel sections={showSections ? 'sm' : undefined}>
            <ul className="space-y-1">
              {VEZU_NAV.map((item) => (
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
              {!isStaff && (
                <li>
                  <Link to={ride.to} state={ride.state} className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-tint">
                    Додати рейс
                  </Link>
                </li>
              )}
            </ul>
            <div className={cn('mt-4 flex flex-wrap gap-4 border-t border-divider pt-4', showSections && 'sm:hidden')}>
              {sectionLinksExcept('transport').map((item) => (
                <a key={item.id} href={item.href()} className="py-2 font-medium text-ink">
                  {item.label}
                </a>
              ))}
            </div>
            <div className="mt-4 space-y-1 border-t border-divider pt-4">
              {authPending ? (
                <div className="h-11 animate-pulse rounded-xl bg-sand-100/80" aria-hidden />
              ) : me ? (
                <>
                  <Link
                    to={cabinetHref}
                    className="flex min-h-11 items-center gap-3 rounded-xl px-3 text-base font-medium text-ink transition hover:bg-tint"
                  >
                    <UserAvatar avatar={me.avatar_url} name={profileName} className="h-8 w-8 shrink-0" />
                    <span>{isStaff ? 'Адмін' : 'Особистий кабінет'}</span>
                  </Link>
                  <p className="px-3 text-xs text-muted-light">{profileName}</p>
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
