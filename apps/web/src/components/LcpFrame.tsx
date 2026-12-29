import { HOME_HERO_SOURCES as SERVIS_HERO_SOURCES } from '@gaido/discover/lib/homeHeroImage'
import { HOME_HERO_SOURCES as SVIT_HERO_SOURCES } from '@gaido/guides/lib/homeHeroImage'
import { HOME_HERO_SOURCES as VEZU_HERO_SOURCES } from '@gaido/transport/lib/homeHeroImage'
import type { HomeImage } from '@gaido/api-client/api/types/home'
import type { HeroSource } from '@gaido/ui-primitives/heroImage'
import { HOME_DESKTOP_MEDIA, HOME_PHONE_MEDIA, homeImageSources, type HomePhotoSource } from '@gaido/ui-primitives/homeImage'

/** Банери з різними кадрами для телефона й компʼютера, тому preload адаптивний. */
const RESPONSIVE_HERO: Record<string, readonly HeroSource[] | undefined> = {
  '/servis': SERVIS_HERO_SOURCES,
  '/svit': SVIT_HERO_SOURCES,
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
  const hero = homeHero && homeImageSources(homeHero)
  if (!hero) return null
  if (!hero.phone) return homePreload(hero.desktop)
  return [homePreload(hero.phone, HOME_PHONE_MEDIA), homePreload(hero.desktop, HOME_DESKTOP_MEDIA)]
}
