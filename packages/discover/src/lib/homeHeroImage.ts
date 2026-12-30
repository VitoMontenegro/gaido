import type { HomeImage } from '@gaido/api-client/api/types/home'

/** Резервний кадр на час недоступності API. */
export const HOME_HERO_FALLBACK: HomeImage = {
  desktop: { url: '/images/home/banner-servis-desktop.webp', focus_x: 50, focus_y: 0 },
  mobile: { url: '/images/home/banner-servis-mobile.webp', focus_x: 50, focus_y: 50 },
  alt: 'Дві жінки спілкуються за столиком у кафе на площі в Празі',
}
