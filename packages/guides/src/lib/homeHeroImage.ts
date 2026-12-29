import { staticAssetUrl } from '@gaido/site-urls/staticAsset'
import { heroSrcSet, type HeroSource } from '@gaido/ui-primitives/heroImage'

const DESKTOP_WIDTHS = [960, 1280] as const
const MOBILE_WIDTHS = [480, 770] as const

/** Фон банера: одні й ті самі джерела для <picture> і для preload у серверному HTML. */
export const HOME_HERO_SOURCES: readonly HeroSource[] = [
  {
    media: '(max-width: 1023px)',
    sizes: '100vw',
    avif: heroSrcSet('svit-hero-mobile', 'avif', MOBILE_WIDTHS),
    webp: heroSrcSet('svit-hero-mobile', 'webp', MOBILE_WIDTHS),
  },
  {
    media: '(min-width: 1023.02px)',
    sizes: '(min-width: 1280px) 100vw, 1280px',
    avif: heroSrcSet('svit-hero-desktop', 'avif', DESKTOP_WIDTHS),
    webp: heroSrcSet('svit-hero-desktop', 'webp', DESKTOP_WIDTHS),
  },
]

export const HOME_HERO_FALLBACK = staticAssetUrl('/images/home/svit-hero-desktop-1280.webp')
