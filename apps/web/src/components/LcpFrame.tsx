import { HOME_HERO_SOURCES } from '@gaido/transport/lib/homeHeroImage'
import { staticAssetUrl } from '@gaido/site-urls/staticAsset'

type LcpKind = 'hero' | 'card'

const HERO = {
  '/svit': { src: '/images/home/hero-svit.jpg', alt: 'Куди вирушаємо — напрямки та екскурсії' },
  '/servis': { src: '/images/home/about.webp', alt: 'Послуги поруч' },
} as const

export function lcpImageForPath(pathname: string): { src: string; alt: string; kind: LcpKind } | null {
  if (pathname === '/') {
    return { src: staticAssetUrl('/images/home/guides.jpg'), alt: '', kind: 'card' }
  }
  const hero = HERO[pathname as keyof typeof HERO]
  if (!hero) return null
  return { src: staticAssetUrl(hero.src), alt: hero.alt, kind: 'hero' }
}


/** Банер /vezu/ має різні кадри для телефона й компʼютера, тому preload адаптивний. */
export function LcpPreload({ pathname }: { pathname: string }) {
  if (pathname === '/vezu') {
    return HOME_HERO_SOURCES.map((source) => (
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
