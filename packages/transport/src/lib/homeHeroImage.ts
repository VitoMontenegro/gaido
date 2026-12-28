import { staticAssetUrl } from '@gaido/site-urls/staticAsset'
import { heroSrcSet, type HeroSource } from '@gaido/ui-primitives/heroImage'

const DESKTOP_WIDTHS = [1200, 1600, 2172] as const
const MOBILE_WIDTHS = [480, 800, 1173] as const

/** Фон банера: одні й ті самі джерела для <picture> і для preload у серверному HTML. */
export const HOME_HERO_SOURCES: readonly HeroSource[] = [
  {
    media: '(max-width: 850px)',
    sizes: '100vw',
    avif: heroSrcSet('vezu-hero-mobile', 'avif', MOBILE_WIDTHS),
    webp: heroSrcSet('vezu-hero-mobile', 'webp', MOBILE_WIDTHS),
  },
  {
    media: '(min-width: 850.02px)',
    sizes: '(min-width: 1171px) 100vw, 1170px',
    avif: heroSrcSet('vezu-hero-desktop', 'avif', DESKTOP_WIDTHS),
    webp: heroSrcSet('vezu-hero-desktop', 'webp', DESKTOP_WIDTHS),
  },
]

export const HOME_HERO_FALLBACK = staticAssetUrl('/images/home/vezu-hero-desktop-1600.webp')
