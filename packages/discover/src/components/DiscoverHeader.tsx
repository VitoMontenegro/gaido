import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'
import { SectionTopNav, sectionLinksExcept } from '@gaido/ui-primitives/SectionTopNav'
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

function MenuIcon({ open }: { open: boolean }) {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      {open ? (
        <path strokeLinecap="round" d="M6 6l12 12M18 6L6 18" />
      ) : (
        <>
          <path strokeLinecap="round" d="M4 7h16" />
          <path strokeLinecap="round" d="M4 12h16" />
          <path strokeLinecap="round" d="M4 17h16" />
        </>
      )}
    </svg>
  )
}

const menuLink = 'vezu-focus flex min-h-11 items-center rounded-xl px-3 text-base font-medium transition'

export default function DiscoverHeader() {
  const { data: me } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isStaff = isAdmin || isModerator
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const cabinet = me ? accountHref(me.roles) : '/account'
  const [scrolled, setScrolled] = useState(false)
  const menuButtonRef = useRef<HTMLButtonElement>(null)
  const { loggedIn, count } = useFavorites()
  // Як у інших розділах: на головній шапка прозора, поки лежить на банері.
  const homeOverlay = location.pathname === '/'
  const solidHeader = !homeOverlay || scrolled
  const overlayButton = 'btn-ghost text-white hover:bg-white/10'
  const iconButton = cn(
    'vezu-focus relative inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl transition',
    solidHeader ? 'text-ink hover:bg-sand-100' : 'text-white hover:bg-white/10',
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
    if (!homeOverlay) return
    const onScroll = () => setScrolled(window.scrollY > 16)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [homeOverlay])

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
          solidHeader ? 'border-b border-divider/80 bg-page/95 shadow-sm backdrop-blur-md' : 'border-b border-transparent bg-transparent',
        )}
      >
        <div className="container-site">
          {!solidHeader && (
            <SectionTopNav current="services" className="relative z-10 -mb-1.5 h-11 md:-mb-3" linkClassName="vezu-focus inline-flex min-h-11 min-w-11 items-center justify-center rounded-md" />
          )}
          <div className="flex h-14 items-center gap-3 md:h-18 min-[961px]:gap-6">
            <BrandLogo compactOnMobile className="vezu-focus min-h-11 rounded-md" homeTo="/" variant={solidHeader ? 'default' : 'inverse'} />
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
                        : solidHeader ? 'text-ink hover:bg-sand-100' : 'text-white/90 hover:bg-white/10',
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
              {me ? (
                <Link to={cabinet} className={iconButton} aria-label={isStaff ? 'Панель адміністратора' : 'Особистий кабінет'}>
                  <ProfileIcon />
                </Link>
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
                    solidHeader ? 'bg-teal-deep text-white hover:bg-[#006963]' : 'bg-white text-[#006861] hover:bg-[#edfafa]',
                  )}
                >
                  <PlusIcon />
                  Додати сервіс
                </Link>
              )}
              <button
                ref={menuButtonRef}
                type="button"
                className={cn(
                  'vezu-focus inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border transition min-[851px]:hidden',
                  solidHeader ? 'border-border bg-surface text-ink hover:bg-sand-100' : 'border-white/25 bg-white/10 text-white hover:bg-white/20',
                )}
                aria-expanded={menuOpen}
                aria-controls="mobile-nav"
                aria-label={menuOpen ? 'Закрити меню' : 'Відкрити меню'}
                onClick={() => setMenuOpen((v) => !v)}
              >
                <MenuIcon open={menuOpen} />
              </button>
            </div>
          </div>
        </div>
      </header>
      {!homeOverlay && <div className="site-header-spacer h-14 shrink-0 md:h-18" aria-hidden />}
      {menuOpen && (
        <div className="fixed inset-0 z-40 min-[851px]:hidden" role="presentation">
          <button type="button" className="absolute inset-0 bg-ink/25 backdrop-blur-[2px]" aria-label="Закрити меню" onClick={() => setMenuOpen(false)} />
          <nav id="mobile-nav" className={cn('absolute inset-x-0 overflow-y-auto border-b border-divider bg-page px-5 py-4 shadow-[0_16px_40px_rgba(0,0,0,0.08)]', solidHeader ? 'top-14 max-h-[calc(100dvh-3.5rem)] md:top-18' : 'top-[94px] max-h-[calc(100dvh-94px)] md:top-[104px] md:max-h-[calc(100dvh-104px)]')} aria-label="Мобільна навігація">
            <ul className="space-y-1">
              {OWN_LINKS.map((link) => {
                const current = navCurrent(location.pathname, link.to)
                return (
                  <li key={link.to}>
                    <Link
                      to={link.to}
                      aria-current={current}
                      className={cn(menuLink, current ? 'bg-teal-deep text-white' : 'text-ink hover:bg-sand-100')}
                      onClick={() => setMenuOpen(false)}
                    >
                      {link.label}
                    </Link>
                  </li>
                )
              })}
              <li>
                {loggedIn ? (
                  <Link to={FAVORITES_PATH} className={cn(menuLink, 'text-ink hover:bg-sand-100')} onClick={() => setMenuOpen(false)}>
                    {favoritesLabel}
                  </Link>
                ) : (
                  <a href={guidesUrl('/favorites')} className={cn(menuLink, 'text-ink hover:bg-sand-100')}>
                    {favoritesLabel}
                  </a>
                )}
              </li>
              {sectionLinksExcept('services').map((item) => (
                <li key={item.id}>
                  <a href={item.href()} className={cn(menuLink, 'text-ink hover:bg-sand-100')}>
                    {item.label}
                  </a>
                </li>
              ))}
            </ul>
            <div className="mt-4 space-y-2 border-t border-divider pt-4">
              <Link to={me ? cabinet : '/login'} className={cn(menuLink, 'text-ink hover:bg-sand-100')} onClick={() => setMenuOpen(false)}>
                {me ? (isStaff ? 'Адмін' : 'Особистий кабінет') : 'Вхід'}
              </Link>
              {!isStaff && (
                <Link to={BUSINESS_FORM_PATH} className="vezu-btn vezu-btn--primary w-full" onClick={() => setMenuOpen(false)}>
                  <PlusIcon />
                  Додати сервіс
                </Link>
              )}
            </div>
          </nav>
        </div>
      )}
    </>
  )
}
