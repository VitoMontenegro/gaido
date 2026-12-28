import { HOME_HERO_SOURCES as SERVIS_HERO_SOURCES } from '@gaido/discover/lib/homeHeroImage'
import { HOME_HERO_SOURCES as VEZU_HERO_SOURCES } from '@gaido/transport/lib/homeHeroImage'
import { staticAssetUrl } from '@gaido/site-urls/staticAsset'
import type { HeroSource } from '@gaido/ui-primitives/heroImage'

type LcpKind = 'hero' | 'card'

const HERO = {
  '/svit': { src: '/images/home/hero-svit.jpg', alt: 'Куди вирушаємо — напрямки та екскурсії' },
} as const

export function lcpImageForPath(pathname: string): { src: string; alt: string; kind: LcpKind } | null {
  if (pathname === '/') {
    return { src: staticAssetUrl('/images/home/guides.jpg'), alt: '', kind: 'card' }
  }
  const hero = HERO[pathname as keyof typeof HERO]
  if (!hero) return null
  return { src: staticAssetUrl(hero.src), alt: hero.alt, kind: 'hero' }
}

/** Банери з різними кадрами для телефона й компʼютера, тому preload адаптивний. */
const RESPONSIVE_HERO: Record<string, readonly HeroSource[] | undefined> = {
  '/servis': SERVIS_HERO_SOURCES,
  '/vezu': VEZU_HERO_SOURCES,
}

export function LcpPreload({ pathname }: { pathname: string }) {
  const sources = RESPONSIVE_HERO[pathname]
  if (sources) {
    return sources.map((source) => (
      <link
        key={source.media}
        rel="preload"
        as="image"
        type="image/avif"
        media={source.media}
        imageSrcSet={source.avif}
        imageSizes={source.sizes}
        fetchPriority="high"
      />
    ))
  }
  const lcp = lcpImageForPath(pathname)
  return lcp ? <link rel="preload" as="image" href={lcp.src} fetchPriority="high" /> : null
}
