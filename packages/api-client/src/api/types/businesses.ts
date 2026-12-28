import type { ContactChannel } from '../../hooks/useRevealContacts'

export type BusinessCategoryRef = { slug: string; name: string }

/** Елемент каталогу /servis: один рядок = один бізнес. */
export type BusinessListItem = {
  id: number
  slug: string
  name: string
  /** Обрізаний на сервері до 300 символів. */
  description: string
  /** Ключ медіа або URL; виводити через resolveMediaUrl. */
  cover_url: string
  category: BusinessCategoryRef
  city_name: string
  city_slug: string
  /** Країна показаного міста; порожня, якщо міста немає. */
  country_name: string
  country_slug: string
  is_verified: boolean
  is_online: boolean
  jobs_count: number
  distance_km: number | null
  rating_avg: number
  rating_count: number
  contact_channels: ContactChannel[]
}

export type BusinessSort = 'recommended' | 'new' | 'nearest'

export type BusinessQuery = {
  category?: string
  /** Slug групи категорій (GET /category-groups). */
  group?: string
  country?: string
  city?: string
  city_id?: number
  region_id?: number
  q?: string
  verified?: '1'
  online?: '1'
  jobs?: '1'
  sort?: BusinessSort
  lat?: number
  lng?: number
  radius_km?: number
}

export type BusinessMapPoint = {
  /** 0, якщо бізнес не вказав точку: тоді координати — центр міста. */
  point_id: number
  business_id: number
  slug: string
  name: string
  category: BusinessCategoryRef
  label: string
  city_name: string
  city_slug: string
  /** Країна показаного міста; порожня, якщо міста немає. */
  country_name: string
  country_slug: string
  is_verified: boolean
  lat: number
  lng: number
  precision: 'exact' | 'approximate' | 'city'
}

/** Тіло POST /account/provider/submit. Замінює дані цілком: порожнє поле очищає значення. */
export type BusinessSubmit = {
  name: string
  category: string
  city_id: number | null
  description: string
  phone: string
  email: string
  telegram: string
  whatsapp: string
  viber: string
  instagram: string
  facebook: string
  website: string
  formats: string[]
  photos: string[]
  turnstile_token?: string
}

export type BusinessSubmitResult = {
  id: number
  slug: string
  status: 'moderation' | 'verified'
  offering_id: number
  offering_status: string
  /** false — модератор відхилив основну послугу, у каталозі бізнесу немає. */
  is_visible: boolean
}
