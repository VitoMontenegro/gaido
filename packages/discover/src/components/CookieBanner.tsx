import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'
import { legalPath } from '@gaido/ui-primitives/legalPaths'
import { useCookieConsent } from '../hooks/useCookieConsent'

/** Після такої прокрутки кнопка «Знайти» на телефоні вже вище за банер. */
const SEARCH_PASSED_PX = 160

export default function CookieBanner() {
  const { visible, accept, submitting } = useCookieConsent()
  const home = useLocation().pathname === '/'
  const [searchPassed, setSearchPassed] = useState(false)

  useEffect(() => {
    if (!home || !visible) return
    const onScroll = () => setSearchPassed(window.scrollY > SEARCH_PASSED_PX)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [home, visible])

  if (!visible) return null

  return (
    <>
    <div id="cookie-banner" className={cn('pointer-events-none fixed bottom-2 left-0 z-[100] w-full sm:bottom-6', home && !searchPassed && 'max-sm:hidden')}>
      <div className="container-site">
        <div
          className="pointer-events-auto flex items-center gap-2.5 rounded-[5px] bg-white p-2.5 sm:w-[555px] sm:p-[14px]"
          style={{ boxShadow: '0 4px 17px rgba(16, 24, 40, 0.08)' }}
        >
          <div className="text-[12px] leading-4 text-ink">
            Залишаючись на сайті, ви приймаєте{' '}
            <Link
              to={legalPath('site-rules')}
              target="_blank"
              rel="noopener noreferrer"
              className="underline hover:no-underline"
            >
              умови використання файлів cookie
            </Link>{' '}
            та{' '}
            <Link
              to={legalPath('privacy')}
              target="_blank"
              rel="noopener noreferrer"
              className="underline hover:no-underline"
            >
              політику обробки персональних даних
            </Link>
            .
          </div>
          <button
            type="button"
            id="accept-cookies"
            onClick={() => void accept()}
            disabled={submitting}
            className="flex h-11 w-[96px] shrink-0 items-center justify-center rounded-[25px] bg-teal-deep text-[12px] font-medium text-white transition hover:bg-[#006963] disabled:opacity-60 sm:w-[111px] lg:text-sm"
          >
            Зрозуміло
          </button>
        </div>
      </div>
    </div>
    <div className="h-28 shrink-0" aria-hidden />
    </>
  )
}
