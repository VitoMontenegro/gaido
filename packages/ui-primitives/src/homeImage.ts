import type { HomeImage, HomePhoto } from '@gaido/api-client/api/types/home'
import { getPublicEnv } from '@gaido/site-urls/env'
import { staticAssetUrl } from '@gaido/site-urls/staticAsset'

/** Ширини, на яких показується окреме фото для телефона. Межа збігається з md у Tailwind. */
export const HOME_PHONE_MEDIA = '(max-width: 767.98px)'
export const HOME_DESKTOP_MEDIA = '(min-width: 768px)'

/** avif — порожньо, якщо стисненої копії немає. position — значення object-position. */
export type HomePhotoSource = { src: string; avif: string; position: string }

/** AVIF лежить лише поруч із файлами, у назві яких є ширина: portal-hero-584.webp. */
const HAS_AVIF = /^(\/images\/home\/[\w-]+-\d+)\.webp$/

/**
 * Адреса фото для браузера. Не resolveMediaUrl: на сервері той підставляє внутрішню адресу API,
 * а preload у серверному HTML має збігатися з тим, що завантажить сторінка.
 */
export function homePhotoSrc(url: string): string {
  if (!url || /^https?:\/\//.test(url)) return url
  if (url.startsWith('/')) return staticAssetUrl(url)
  return `${(getPublicEnv('VITE_API_URL') ?? '').replace(/\/$/, '')}/api/v1/media/public/${url}`
}

function photoSource(photo: HomePhoto): HomePhotoSource {
  const avif = HAS_AVIF.exec(photo.url)?.[1]
  return {
    src: homePhotoSrc(photo.url),
    avif: avif ? staticAssetUrl(`${avif}.avif`) : '',
    position: `${photo.focus_x}% ${photo.focus_y}%`,
  }
}

/** phone: null — на телефоні те саме фото. null замість обʼєкта — фото немає. */
export function homeImageSources(image: HomeImage): { desktop: HomePhotoSource; phone: HomePhotoSource | null } | null {
  const main = image.desktop.url ? image.desktop : image.mobile
  if (!main.url) return null
  const separate = image.mobile.url && image.mobile !== main
  return { desktop: photoSource(main), phone: separate ? photoSource(image.mobile) : null }
}

/** Межа відповідає розташуванню тексту в банері. Для плиток лишається 768 px. */
export const BANNER_PHONE_MEDIA = '(width < 1024px)'
export const BANNER_DESKTOP_MEDIA = '(min-width: 1024px)'
