import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'
import { SectionTopNav, sectionLinksExcept } from '@gaido/ui-primitives/SectionTopNav'
import BrandLogo from './BrandLogo'
import { BUSINESS_FORM_PATH } from '../lib/returnTo'
import { useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'

const OWN_LINKS = [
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

export default function DiscoverHeader() {
  const { data: me } = useMe()
  const isAdmin = useHasRole('ROLE_ADMIN')
  const isModerator = useHasRole('ROLE_MODERATOR')
  const isStaff = isAdmin || isModerator
  const location = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const cabinet = me ? accountHref(me.roles) : '/account'
  const [scrolled, setScrolled] = useState(false)
  // Як у інших розділах: на головній шапка прозора, поки лежить на банері.
  const homeOverlay = location.pathname === '/'
  const solidHeader = !homeOverlay || scrolled
  const overlayButton = 'btn-ghost text-white hover:bg-white/10'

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
            <SectionTopNav current="services" className="relative z-10 -mb-1.5 h-11 md:-mb-3" linkClassName="inline-flex min-h-11 min-w-11 items-center justify-center" />
          )}
          <div className="flex h-14 items-center gap-3 md:h-18 min-[961px]:gap-6">
            <BrandLogo compactOnMobile homeTo="/" variant={solidHeader ? 'default' : 'inverse'} />
            <nav className="ml-auto hidden items-center min-[851px]:flex min-[961px]:gap-1" aria-label="Головна навігація">
              {OWN_LINKS.map((link) => {
                const active = location.pathname === link.to || location.pathname.startsWith(`${link.to}/`)
                return (
                  <Link
                    key={link.to}
                    to={link.to}
                    aria-current={active ? 'page' : undefined}
                    className={cn(
                      'inline-flex min-h-11 items-center whitespace-nowrap rounded-xl px-2 py-2 text-sm transition min-[961px]:px-3',
                      !solidHeader ? 'text-white/90 hover:bg-white/10' : active ? 'bg-teal text-white' : 'text-ink hover:bg-sand-100',
                    )}
                  >
                    {link.label}
                  </Link>
                )
              })}
            </nav>
            <div className="ml-auto flex h-11 items-center justify-end gap-1.5 whitespace-nowrap md:gap-2 min-[851px]:ml-0">
              {!isStaff && (
                <Link
                  to={BUSINESS_FORM_PATH}
                  className={cn('hidden min-h-11 px-3 py-2 text-sm sm:inline-flex', solidHeader ? 'btn-secondary' : overlayButton)}
                >
                  Додати сервіс
                </Link>
              )}
              {me ? (
                <Link to={cabinet} className={cn('hidden min-h-11 py-2 sm:inline-flex', solidHeader ? 'btn-secondary' : overlayButton)}>
                  {isStaff ? 'Адмін' : 'Кабінет'}
                </Link>
              ) : (
                <Link to="/login" className={cn('min-h-11 px-2.5 py-1.5 text-sm md:py-2', solidHeader ? 'btn-ghost' : overlayButton)}>
                  Вхід
                </Link>
              )}
              <button
                type="button"
                className={cn(
                  'inline-flex h-11 w-11 items-center justify-center rounded-xl border transition min-[851px]:hidden',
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
              {OWN_LINKS.map((link) => (
                <li key={link.to}>
                  <Link to={link.to} className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-sand-100">
                    {link.label}
                  </Link>
                </li>
              ))}
              {!isStaff && (
                <li>
                  <Link to={BUSINESS_FORM_PATH} className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-sand-100">
                    Додати сервіс
                  </Link>
                </li>
              )}
              {sectionLinksExcept('services').map((item) => (
                <li key={item.id}>
                  <a href={item.href()} className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-sand-100">
                    {item.label}
                  </a>
                </li>
              ))}
            </ul>
            <div className="mt-4 space-y-1 border-t border-divider pt-4">
              {me ? (
                <Link to={cabinet} className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-sand-100">
                  {isStaff ? 'Адмін' : 'Особистий кабінет'}
                </Link>
              ) : (
                <Link to="/login" className="flex min-h-11 items-center rounded-xl px-3 text-base font-medium text-ink transition hover:bg-sand-100">
                  Вхід
                </Link>
              )}
            </div>
          </nav>
        </div>
      )}
    </>
  )
}
