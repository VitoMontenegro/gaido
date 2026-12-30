import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { userDisplayName } from '@gaido/api-client/api/auth'
import { getAccessToken } from '@gaido/api-client/api/http'
import { MobileMenuButton, MobileMenuPanel } from '@gaido/ui-primitives/MobileMenu'
import { cn } from '@gaido/ui-primitives/cn'
import { useSectionHeader } from '@gaido/ui-primitives/useSectionHeader'
import { SectionTopNav, sectionLinksExcept } from '@gaido/ui-primitives/SectionTopNav'
import UserAvatar from '@gaido/ui-primitives/UserAvatar'
import AccountExitButton from '@gaido/ui-primitives/AccountExitButton'
import BrandLogo from './BrandLogo'
import { BUSINESS_FORM_PATH } from '../lib/returnTo'
import { useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { useFavorites } from '@gaido/api-client/hooks/useFavorites'
import { guidesUrl } from '@gaido/site-urls/site'

const FAVORITES_PATH = '/account/favorites'

const OWN_LINKS = [
  { to: '/', label: 'Сервіси' },
  { to: '/katalog', label: 'Пошук' },
  { to: '/vakansii', label: 'Вакансії' },
  { to: '/forum', label: 'Форум' },
]

function accountHref(roles: string[]): string {
  if (roles.includes('ROLE_ADMIN')) return '/admin'
  if (roles.includes('ROLE_MODERATOR')) return '/moderator'
  if (roles.includes('ROLE_PROVIDER')) return '/account/provider'
  return '/account'
}

/** Адреси розділу, на яких пункт «Сервіси» не активний: у них свій пункт або це не каталог. */
const NOT_SERVICES = ['/katalog', '/vakansii', '/forum', '/account', '/admin', '/moderator', '/downloads', '/login', '/register', '/forgot-password', '/reset-password', '/legal/privacy', '/legal/site-rules', '/legal/placement-rules']

function under(pathname: string, to: string): boolean {
  return pathname === to || pathname.startsWith(`${to}/`)
}

/** «page» — сама сторінка пункту, «true» — сторінка всередині нього (категорія, картка сервісу). */
function navCurrent(pathname: string, to: string): 'page' | 'true' | undefined {
  if (pathname === to) return 'page'
  const inside = to === '/' ? !NOT_SERVICES.some((path) => under(pathname, path)) : under(pathname, to)
  return inside ? 'true' : undefined
}

function HeartIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden>
      <path strokeLinecap="round" strokeLinejoin="round" d="M12 20s-7.5-4.6-7.5-10.1A4.2 4.2 0 0 1 12 7.3a4.2 4.2 0 0 1 7.5 2.6C19.5 15.4 12 20 12 20z" />
    </svg>
  )
}

function ProfileIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden>
      <circle cx="12" cy="8" r="3.7" />
      <path strokeLinecap="round" d="M5 20c.8-3.7 3.5-5.5 7-5.5s6.2 1.8 7 5.5" />
    </svg>
  )
}

function PlusIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-4 w-4 shrink-0" fill="none" stroke="currentColor" strokeWidth="2.2" aria-hidden>
      <path strokeLinecap="round" d="M12 5v14M5 12h14" />
    </svg>
  )
}

const menuLink = 'vezu-focus flex min-h-11 items-center rounded-xl px-3 text-base font-medium transition'

export default function DiscoverHeader() {
  const { data: me, isLoading } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isStaff = isAdmin || isModerator
  const authPending = isLoading && !!getAccessToken()
  const profileName = me ? userDisplayName(me) : ''
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const cabinet = me ? accountHref(me.roles) : '/account'
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const { loggedIn, count } = useFavorites()
  // Як у інших розділах: на головній шапка прозора, поки лежить на банері.
  const homeOverlay = location.pathname === '/'
  const { mobile, showSections, solidHeader } = useSectionHeader(homeOverlay, 851)
  const overlayButton = 'btn-ghost text-white hover:bg-white/10'
  const iconButton = cn(
    'vezu-focus relative inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl transition',
    solidHeader ? 'text-ink hover:bg-tint' : 'text-white hover:bg-white/10',
  )
  // У гостя немає кабінету: збережене браузером показує «Обране» розділу екскурсій.
  const favoritesLabel = count > 0 ? `Обране (${count})` : 'Обране'
  const favoritesContent = (
    <>
      <HeartIcon />
      {count > 0 && (
        <span className="absolute right-0.5 top-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-teal-deep px-1 text-[10px] font-bold leading-none text-white" aria-hidden>
          {count > 99 ? '99+' : count}
        </span>
      )}
    </>
  )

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
    // На широкому екрані меню сховане стилями: закриваємо, щоб не лишити сторінку без прокручування.
    const wide = window.matchMedia('(min-width: 851px)')
    const onWide = () => wide.matches && setMenuOpen(false)
    // Фокус пішов із меню на сторінку під ним — закриваємо, щоб він не зникав за накладкою.
    const onFocusIn = (e: FocusEvent) => {
      if (e.target instanceof Element && e.target.closest('main, footer, #cookie-banner')) setMenuOpen(false)
    }
    window.addEventListener('keydown', onKeyDown)
    document.addEventListener('focusin', onFocusIn)
    wide.addEventListener('change', onWide)
    return () => {
      window.removeEventListener('keydown', onKeyDown)
      document.removeEventListener('focusin', onFocusIn)
      wide.removeEventListener('change', onWide)
    }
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
              : 'border-b border-transparent bg-transparent banner-nav',
        )}
      >
        <div className="container-site">
          {showSections && (
            <SectionTopNav lightBackground={mobile} current="services" className="relative z-10 -mb-1.5 hidden h-11 sm:flex md:-mb-3" linkClassName="vezu-focus inline-flex min-h-11 min-w-11 items-center justify-center rounded-md" />
          )}
          <div className="flex h-14 items-center gap-3 md:h-18 min-[961px]:gap-6">
            <BrandLogo compactOnMobile className={cn('vezu-focus min-h-11 rounded-md', !solidHeader && 'hidden lg:inline-flex')} homeTo="/" />
            {!solidHeader && <BrandLogo compactOnMobile className="vezu-focus min-h-11 rounded-md lg:hidden" homeTo="/" variant="inverse" />}
            <nav className="ml-auto hidden items-center min-[851px]:flex min-[961px]:gap-1" aria-label="Головна навігація">
              {OWN_LINKS.map((link) => {
                const current = navCurrent(location.pathname, link.to)
                return (
                  <Link
                    key={link.to}
                    to={link.to}
                    aria-current={current}
                    className={cn(
                      'vezu-focus inline-flex min-h-11 items-center whitespace-nowrap rounded-xl px-2 py-2 text-sm transition min-[961px]:px-3',
                      current
                        ? solidHeader ? 'bg-teal-deep text-white' : 'bg-white/15 text-white'
                        : solidHeader ? 'text-ink hover:bg-tint' : 'text-white/90 hover:bg-white/10',
                    )}
                  >
                    {link.label}
                  </Link>
                )
              })}
            </nav>
            <div className="ml-auto flex h-11 items-center justify-end gap-1 whitespace-nowrap md:gap-2 min-[851px]:ml-0">
              {loggedIn ? (
                <Link to={FAVORITES_PATH} className={iconButton} aria-label={favoritesLabel} aria-current={navCurrent(location.pathname, FAVORITES_PATH)}>
                  {favoritesContent}
                </Link>
              ) : (
                <a href={guidesUrl('/favorites')} className={iconButton} aria-label={favoritesLabel}>
                  {favoritesContent}
                </a>
              )}
              {authPending ? (
                <div
                  className={cn(
                    'h-9 w-9 animate-pulse rounded-full sm:h-11 sm:w-11 sm:rounded-xl',
                    solidHeader ? 'bg-sand-100/80' : 'bg-white/15',
                  )}
                  aria-hidden
                />
              ) : me ? (
                <>
                  <Link
                    to={cabinet}
                    className={cn(
                      'vezu-focus inline-flex shrink-0 rounded-full sm:hidden',
                      !solidHeader && 'ring-1 ring-white/30',
                    )}
                    aria-label={isStaff ? 'Панель адміністратора' : 'Особистий кабінет'}
                  >
                    <UserAvatar avatar={me.avatar_url} name={profileName} className="h-9 w-9" />
                  </Link>
                  <Link to={cabinet} className={cn(iconButton, 'hidden sm:inline-flex')} aria-label={isStaff ? 'Панель адміністратора' : 'Особистий кабінет'}>
                    <ProfileIcon />
                  </Link>
                </>
              ) : (
                <Link to="/login" className={cn('vezu-focus min-h-11 min-w-11 px-2.5 py-1.5 text-sm md:py-2', solidHeader ? 'btn-ghost' : overlayButton)}>
                  Вхід
                </Link>
              )}
              {!isStaff && (
                <Link
                  to={BUSINESS_FORM_PATH}
                  className={cn(
                    'vezu-focus hidden min-h-11 items-center gap-1.5 rounded-xl px-3.5 text-sm font-medium transition sm:inline-flex',
                    solidHeader ? 'bg-teal-deep text-white hover:bg-[#006963]' : 'text-white hover:bg-white/15',
                  )}
                >
                  <PlusIcon />
                  Додати сервіс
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
              {OWN_LINKS.map((link) => {
                const current = navCurrent(location.pathname, link.to)
                return (
                  <li key={link.to}>
                    <Link
                      to={link.to}
                      aria-current={current}
                      className={cn(menuLink, current ? 'text-teal-deep' : 'text-ink hover:bg-tint')}
                      onClick={() => setMenuOpen(false)}
                    >
                      {link.label}
                    </Link>
                  </li>
                )
              })}
              <li>
                {loggedIn ? (
                  <Link to={FAVORITES_PATH} className={cn(menuLink, 'text-ink hover:bg-tint')} onClick={() => setMenuOpen(false)}>
                    {favoritesLabel}
                  </Link>
                ) : (
                  <a href={guidesUrl('/favorites')} className={cn(menuLink, 'text-ink hover:bg-tint')}>
                    {favoritesLabel}
                  </a>
                )}
              </li>
            </ul>
            {!isStaff && (
              <Link to={BUSINESS_FORM_PATH} className="vezu-btn vezu-btn--primary mt-3 w-full" onClick={() => setMenuOpen(false)}>
                <PlusIcon />
                Додати сервіс
              </Link>
            )}
            <div className={cn('mt-4 flex flex-wrap gap-4 border-t border-divider pt-4', showSections && 'sm:hidden')}>
              {sectionLinksExcept('services').map((item) => (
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
                    to={cabinet}
                    className="flex min-h-11 items-center gap-3 rounded-xl px-3 text-base font-medium text-ink transition hover:bg-tint"
                    onClick={() => setMenuOpen(false)}
                  >
                    <UserAvatar avatar={me.avatar_url} name={profileName} className="h-8 w-8 shrink-0" />
                    <span>{isStaff ? 'Адмін' : 'Особистий кабінет'}</span>
                  </Link>
                  <p className="px-3 text-xs text-muted-light">{profileName}</p>
                  <AccountExitButton onExit={() => setMenuOpen(false)} />
                </>
              ) : (
                <Link to="/login" className={cn(menuLink, 'text-ink hover:bg-tint')} onClick={() => setMenuOpen(false)}>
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
