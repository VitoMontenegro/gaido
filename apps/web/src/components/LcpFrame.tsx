import { HOME_HERO_FALLBACK as SERVIS_FALLBACK } from '@gaido/discover/lib/homeHeroImage'
import { HOME_HERO_FALLBACK as SVIT_FALLBACK } from '@gaido/guides/lib/homeHeroImage'
import { HOME_HERO_SOURCES as VEZU_HERO_SOURCES } from '@gaido/transport/lib/homeHeroImage'
import type { HomeImage } from '@gaido/api-client/api/types/home'
import type { HeroSource } from '@gaido/ui-primitives/heroImage'
import { BANNER_DESKTOP_MEDIA, BANNER_PHONE_MEDIA, homeImageSources, type HomePhotoSource } from '@gaido/ui-primitives/homeImage'

/** Банери з різними кадрами для телефона й компʼютера, тому preload адаптивний. */
const RESPONSIVE_HERO: Record<string, readonly HeroSource[] | undefined> = {
  '/vezu': VEZU_HERO_SOURCES,
}

function homePreload(photo: HomePhotoSource, media?: string) {
  const type = photo.avif ? 'image/avif' : undefined
  return <link key={media ?? 'all'} rel="preload" as="image" type={type} media={media} href={photo.avif || photo.src} fetchPriority="high" />
}

/** homeHero — фото банера головної з GET /home: редактор може його замінити, тому адреса не вшита в код. */
export function LcpPreload({ pathname, homeHero }: { pathname: string; homeHero?: HomeImage | null }) {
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
  const fallback = pathname === '/svit' ? SVIT_FALLBACK : pathname === '/servis' ? SERVIS_FALLBACK : null
  const image = homeHero ?? fallback
  const hero = image && homeImageSources(image)
  if (!hero) return null
  if (!hero.phone) return homePreload(hero.desktop)
  return [homePreload(hero.phone, BANNER_PHONE_MEDIA), homePreload(hero.desktop, BANNER_DESKTOP_MEDIA)]
}
