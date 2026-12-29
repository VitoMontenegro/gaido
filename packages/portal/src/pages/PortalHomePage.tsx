import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router-dom'
import ApiErrorBanner from '../components/ApiErrorBanner'
import HomeBlocks from '../components/home/HomeBlocks'
import HomeSkeleton from '../components/home/HomeSkeleton'
import { useHomeFeed, useHomePage } from '../hooks/useHomePage'
import { Seo } from '../lib/seo'
import { buildPortalHomeJsonLd, PORTAL_HOME_SEO_DESCRIPTION, PORTAL_HOME_SEO_TITLE, portalHomeSeoTitle } from '../lib/hubSeo'

/**
 * Прокручує до блока з адреси (/#about), щойно він зʼявився на сторінці. Без якоря — нагору.
 * Стрічка записів приходить пізніше й може зсунути блок, тому після неї вирівнюємо ще раз,
 * якщо відвідувач тим часом сам нікуди не рушив.
 */
function useBlockAnchor(ready: boolean, settled: boolean) {
  const { hash, key } = useLocation()
  const opened = useRef(false)
  const moved = useRef(false)

  useEffect(() => {
    if (!ready) return
    const firstOpen = !opened.current
    opened.current = true
    const calm = firstOpen || window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const behavior = calm ? 'instant' : 'smooth'
    moved.current = false
    const stay = () => {
      moved.current = true
    }
    const events = ['wheel', 'touchstart', 'keydown', 'mousedown'] as const
    events.forEach((name) => window.addEventListener(name, stay, { passive: true }))
    const stop = () => events.forEach((name) => window.removeEventListener(name, stay))

    if (!hash) {
      if (!firstOpen) window.scrollTo({ top: 0, behavior })
      return stop
    }
    const block = document.getElementById(hash.slice(1))
    if (block) {
      block.scrollIntoView({ behavior })
      // Далі Tab іде від цього блока, а не від меню.
      block.tabIndex = -1
      block.focus({ preventScroll: true })
    }
    return stop
  }, [ready, hash, key])

  useEffect(() => {
    if (!ready || !settled || !hash || moved.current) return
    document.getElementById(hash.slice(1))?.scrollIntoView({ behavior: 'instant' })
    // Лише коли приходить стрічка; перехід за якорем обробляє ефект вище.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [settled])
}

export default function PortalHomePage() {
  const { data: home, error, isPending, isFetching, refetch } = useHomePage()
  const { data: feed, isPending: feedPending } = useHomeFeed()
  const hasHero = home?.blocks.some((block) => block.type === 'hero')
  useBlockAnchor(Boolean(home), !feedPending)

  return (
    <>
      <Seo title={portalHomeSeoTitle()} description={PORTAL_HOME_SEO_DESCRIPTION} path="/" jsonLd={buildPortalHomeJsonLd(home)} />

      {home && !hasHero && <h1 className="sr-only">{PORTAL_HOME_SEO_TITLE}</h1>}

      {home ? (
        <HomeBlocks blocks={home.blocks} feed={feed} feedLoading={feedPending} />
      ) : isPending ? (
        <HomeSkeleton />
      ) : (
        <section className="container-site flex min-h-[60vh] flex-col items-start justify-center gap-5 py-14">
          <h1 className="section-title">{PORTAL_HOME_SEO_TITLE}</h1>
          <ApiErrorBanner error={error} hint="Не вдалося завантажити головну сторінку" />
          <button type="button" className="btn-primary" disabled={isFetching} onClick={() => void refetch()}>
            Спробувати ще раз
          </button>
        </section>
      )}
    </>
  )
}
