import { useEffect, useRef, useState } from 'react'
import { useLocation } from 'react-router-dom'
import { getAccessToken } from '@gaido/api-client/api/http'
import type { HomeLink, HomePageContent } from '@gaido/api-client/api/types/home'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { useLogout } from '@gaido/api-client/hooks/useLogout'
import { cn } from '@gaido/ui-primitives/cn'
import BrandLogo from './BrandLogo'
import HomeLinkTo from './home/HomeLinkTo'
import { useHomePage } from '../hooks/useHomePage'
import { PORTAL_FALLBACK_LINKS } from '../lib/portalNav'
import { guidesUrl } from '@gaido/site-urls/site'

/** Пункт «Увійти»: для того, хто увійшов, замість нього кабінет. */
const LOGIN_ID = 'login'
const DESKTOP = '(min-width: 1024px)'

function MenuIcon({ open }: { open: boolean }) {
  return (
    <svg viewBox="0 0 24 24" className="h-6 w-6" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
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

function UserIcon({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" className={cn('h-5 w-5 shrink-0', className)} fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0" />
    </svg>
  )
}

function accountLink(roles: string[]): { url: string; label: string } {
  if (roles.includes('ROLE_ADMIN')) return { url: '/admin', label: 'Адмін' }
  if (roles.includes('ROLE_MODERATOR')) return { url: '/moderator', label: 'Модератор' }
  return { url: guidesUrl('/account'), label: 'Кабінет' }
}

function isCurrent(link: HomeLink, pathname: string) {
  return !link.url.includes('#') && link.url === pathname
}

/** preview — вміст чернетки: шапка головної очима гостя, для передперегляду в адмінці. */
export default function PortalHeader({ preview }: { preview?: HomePageContent } = {}) {
  const { data: user, isLoading } = useMe()
  const published = useHomePage()
  const me = preview ? undefined : user
  const home = preview ?? published.data
  const homePending = !preview && published.isPending
  const logout = useLogout()
  const { pathname, key } = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const [scrolled, setScrolled] = useState(false)
  const menuButtonRef = useRef<HTMLButtonElement>(null)

  const headerRef = useRef<HTMLElement>(null)
  const authPending = !preview && isLoading && !!getAccessToken()
  // Поки меню вантажиться, місце порожнє: висота шапки від нього не залежить.
  const links = home?.header.links ?? (homePending ? [] : PORTAL_FALLBACK_LINKS)
  const navLinks = links.filter((link) => link.id !== LOGIN_ID)
  const login = links.find((link) => link.id === LOGIN_ID)
  const account = me ? accountLink(me.roles) : login

  // Прозора шапка лише над темним банером. Заглушка завантаження теж темна.
  const overHero = (preview || pathname === '/') && (home ? home.blocks[0]?.type === 'hero' : homePending)
  const clear = overHero && !scrolled

  useEffect(() => {
    if (!overHero) return
    // У передперегляді гортається вікно iframe, а не сторінка адмінки.
    const view = headerRef.current?.ownerDocument.defaultView ?? window
    const onScroll = () => setScrolled(view.scrollY > 16)
    onScroll()
    view.addEventListener('scroll', onScroll, { passive: true })
    return () => view.removeEventListener('scroll', onScroll)
  }, [overHero])

  useEffect(() => {
    setMenuOpen(false)
  }, [key])

  useEffect(() => {
    if (!menuOpen) return
    const desktop = window.matchMedia(DESKTOP)
    const close = () => setMenuOpen(false)
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      close()
      menuButtonRef.current?.focus()
    }
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', onKeyDown)
    desktop.addEventListener('change', close)
    return () => {
      document.body.style.overflow = ''
      window.removeEventListener('keydown', onKeyDown)
      desktop.removeEventListener('change', close)
    }
  }, [menuOpen])

  const focus = cn('focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-deep', clear && 'lg:focus-visible:outline-white')
  const topItem = cn('inline-flex min-h-11 items-center gap-1.5 whitespace-nowrap rounded-xl px-2 text-[15px] transition-colors hover:bg-tint xl:px-3', clear && 'lg:hover:bg-white/15', focus)
  const accountItem = cn(topItem, 'font-medium text-teal-deep', clear && 'lg:text-white')
  const menuItem = 'flex min-h-11 w-full items-center rounded-xl px-3 text-left text-base font-medium text-ink transition-colors hover:bg-tint focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-teal-deep'

  return (
    <>
      <header
        ref={headerRef}
        className={cn(
          'site-header fixed inset-x-0 top-0 z-50 border-b border-divider/80 bg-surface shadow-sm transition-colors duration-300',
          clear && 'lg:border-transparent lg:bg-transparent lg:shadow-none',
        )}
      >
        <div className="container-site flex h-14 items-center gap-2 md:h-18">
          <BrandLogo compactOnMobile homeTo="/" className={cn('min-h-11 rounded-lg', focus, clear && 'lg:hidden')} />
          {clear && <BrandLogo compactOnMobile homeTo="/" variant="inverse" className={cn('hidden min-h-11 rounded-lg lg:inline-flex', focus)} />}
          <nav className="ml-auto hidden items-center lg:flex" aria-label="Головна навігація">
            {navLinks.map((link) => {
              const current = isCurrent(link, pathname)
              return (
                <HomeLinkTo key={link.id} url={link.url} aria-current={current ? 'page' : undefined} className={cn(topItem, 'text-ink', clear && 'lg:text-white')}>
                  <span className={cn('border-b-2 border-transparent py-0.5', current && 'border-current')}>{link.label}</span>
                </HomeLinkTo>
              )
            })}
          </nav>
          <div className="ml-auto flex items-center lg:ml-0">
            {authPending ? (
              <div className="h-9 w-20 animate-pulse rounded-xl bg-sand-100/80" aria-hidden />
            ) : (
              account && (
                <HomeLinkTo url={account.url} className={accountItem}>
                  {/* «Модератор» із піктограмою на 320px витискає бургер за край. */}
                  <UserIcon className={cn(me && 'max-[359px]:hidden')} />
                  {account.label}
                </HomeLinkTo>
              )
            )}
            {me && (
              <button type="button" onClick={logout} className={cn(topItem, 'hidden text-ink lg:inline-flex', clear && 'lg:text-white')}>
                Вийти
              </button>
            )}
            <button
              ref={menuButtonRef}
              type="button"
              className={cn('-mr-2 inline-flex h-11 w-11 items-center justify-center rounded-xl text-ink transition-colors hover:bg-tint lg:hidden', focus)}
              aria-expanded={menuOpen}
              aria-controls="mobile-nav"
              aria-label={menuOpen ? 'Закрити меню' : 'Відкрити меню'}
              onClick={() => setMenuOpen((v) => !v)}
            >
              <MenuIcon open={menuOpen} />
            </button>
          </div>
        </div>
      </header>
      <div className={cn('site-header-spacer h-14 shrink-0 md:h-18', overHero && 'lg:hidden')} aria-hidden />
      {menuOpen && (
        <div className="fixed inset-0 z-40 lg:hidden" role="presentation">
          <button type="button" tabIndex={-1} className="absolute inset-0 bg-ink/25 backdrop-blur-[2px]" aria-label="Закрити меню" onClick={() => setMenuOpen(false)} />
          <nav
            id="mobile-nav"
            className="absolute inset-x-0 top-14 max-h-[calc(100dvh-3.5rem)] overflow-y-auto border-b border-divider bg-surface px-5 py-4 shadow-[0_16px_40px_rgba(0,0,0,0.08)] md:top-18 md:max-h-[calc(100dvh-4.5rem)]"
            aria-label="Мобільна навігація"
          >
            <ul className="space-y-1">
              {navLinks.map((link) => {
                const current = isCurrent(link, pathname)
                return (
                  <li key={link.id}>
                    <HomeLinkTo url={link.url} aria-current={current ? 'page' : undefined} className={cn(menuItem, current && 'text-teal-deep')}>
                      {link.label}
                    </HomeLinkTo>
                  </li>
                )
              })}
            </ul>
            {me && (
              <div className="mt-4 border-t border-divider pt-4">
                <button type="button" onClick={logout} className={menuItem}>
                  Вийти
                </button>
              </div>
            )}
          </nav>
        </div>
      )}
    </>
  )
}
