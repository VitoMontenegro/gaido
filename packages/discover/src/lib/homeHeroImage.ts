import { staticAssetUrl } from '@gaido/site-urls/staticAsset'
import { heroSrcSet, type HeroSource } from '@gaido/ui-primitives/heroImage'

const DESKTOP_WIDTHS = [2160, 2880, 3840] as const
const MOBILE_WIDTHS = [480, 780] as const

/** Фон банера /servis/: одні й ті самі джерела для <picture> і для preload у серверному HTML. */
export const HOME_HERO_SOURCES: readonly HeroSource[] = [
  {
    media: '(max-width: 850px)',
    sizes: '100vw',
    avif: heroSrcSet('servis-hero-mobile', 'avif', MOBILE_WIDTHS),
    webp: heroSrcSet('servis-hero-mobile', 'webp', MOBILE_WIDTHS),
  },
  {
    media: '(min-width: 850.02px)',
    // Банер заввишки 502px, тож до 1948px кадр ширший за екран: 502 × 3.88.
    sizes: '(min-width: 1948px) 100vw, 1947px',
    avif: heroSrcSet('servis-hero-desktop', 'avif', DESKTOP_WIDTHS),
    webp: heroSrcSet('servis-hero-desktop', 'webp', DESKTOP_WIDTHS),
  },
]

export const HOME_HERO_FALLBACK = staticAssetUrl('/images/home/servis-hero-desktop-2160.webp')
