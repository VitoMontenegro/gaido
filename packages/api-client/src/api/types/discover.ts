import type { BusinessCategoryRef } from './businesses'
export type ServiceCategory = {
  id: number
  slug: string
  name: string
  icon?: string
  sort_order: number
  /** Кількість видимих бізнесів (лише GET /categories). */
  count?: number
}

/** Група категорій на головній /servis/ (GET /category-groups). */
export type ServiceCategoryGroup = {
  id: number
  slug: string
  name: string
  icon_key: string
  sort_order: number
  /** Адреса всередині /servis; група з однієї категорії веде на сторінку категорії. */
  path: string
  /** Кількість унікальних видимих бізнесів у групі. */
  count: number
  categories: Array<ServiceCategory & { count: number }>
}

export type DiscoverOffering = {
  id: number
  title: string
  slug: string
  description: string
  formats: string[]
  languages: string[]
  has_availability: boolean
  rating_avg: number
  rating_count: number
  category_name: string
  category_slug: string
  service_name: string
  city_name: string
  point_label: string
  point_district: string
  distance_km?: number | null
  has_verified_docs: boolean
  contacts_unlocked: boolean
  contact_channels?: string[]
  provider: {
    id: number
    display_name: string
    business_name: string
    website_slug: string
    avatar_url?: string
    response_hours: string
    status: string
    rating_avg: number
    rating_count: number
  }
}

export type DiscoverMapPoint = {
  point_id: number
  offering_id: number
  provider_id: number
  title: string
  label: string
  city_name: string
  provider_name: string
  provider_slug: string
  category_name: string
  lat: number
  lng: number
  category: string
}

export type PublicProvider = {
  id: number
  display_name: string
  business_name: string
  profession: string
  about: string
  website_slug: string
  avatar_url?: string
  rating_avg: number
  rating_count: number
  response_hours: string
  status: string
  languages: string[]
  has_verified_docs: boolean
  contacts_unlocked: boolean
  contact_channels?: string[]
  preview?: boolean
  phone?: string
  email?: string
  telegram?: string
  whatsapp?: string
  viber?: string
  instagram?: string
  facebook?: string
  website?: string
  primary_city_id?: number
  /** Ключі фото в порядку показу; перше — обкладинка. */
  photos?: string[]
  category?: BusinessCategoryRef | null
  city_id?: number | null
  city_name?: string
  city_slug?: string
  formats?: string[]
  is_verified?: boolean
  offerings: Array<{
    id: number
    title: string
    slug: string
    description: string
    formats: string[]
    languages: string[]
    rating_avg: number
    rating_count: number
  }>
  points: Array<{
    id: number
    label: string
    address_text?: string
    address_visibility?: AddressVisibility
    district?: string
    latitude: number
    longitude: number
    hours_text?: string
  }>
}

export type ProviderAccountOffering = {
  id: number
  title: string
  status: string
}

export type ProviderAccountPoint = {
  id: number
  label: string
  address_text?: string
  address_visibility?: AddressVisibility
}

export type AddressVisibility = 'exact' | 'district' | 'approximate' | 'hidden'

/** Дані, якими заповнюється форма бізнесу. */
export type ProviderBusinessData = {
  photos?: string[]
  category?: BusinessCategoryRef | null
  city_id?: number | null
  city_name?: string
  city_slug?: string
  formats?: string[]
}

export type ProviderAccount = ProviderBusinessData & {
  profile: PublicProvider | null
  /** Є дані профілю, але ще немає ролі автора (наприклад, перевізник). */
  draft?: ProviderBusinessData & { profile: PublicProvider }
  offerings?: ProviderAccountOffering[]
  points?: ProviderAccountPoint[]
  main_offering_id?: number
  is_visible?: boolean
  identity_hint?: { display_name: string; website_slug: string }
}

export type JobItem = {
  id: number
  title: string
  company: string
  description: string
  requirements: string
  schedule_text: string
  salary_text: string
  language: string
  employment_type: string
  contact_text?: string
  contact_url?: string
}

export type LookingRequestItem = {
  id: number
  title: string
  description: string
  formats: string[]
  languages: string[]
  status: string
  created_at: string
}

export type LocationState = {
  cityId?: number
  citySlug?: string
  cityName?: string
  regionId?: number
  lat?: number
  lng?: number
  radiusKm: number
}

export const RADIUS_OPTIONS = [5, 10, 20, 30, 50] as const

export const FORMAT_LABELS: Record<string, string> = {
  on_site: 'На місці',
  mobile: 'З виїздом',
  online: 'Онлайн',
}

export const RESPONSE_LABELS: Record<string, string> = {
  under_30m: 'до 30 хвилин',
  under_1h: 'до 1 години',
  few_hours: 'протягом кількох годин',
  within_24h: 'протягом 24 годин',
  '1_2_days': '1–2 днів',
}

export const LANG_LABELS: Record<string, string> = {
  uk: 'Українська',
  de: 'Deutsch',
  en: 'English',
  pl: 'Polski',
}

export type ServiceReviewStatus = 'PENDING' | 'PUBLISHED' | 'REJECTED'

/** Опублікований відгук про бізнес або його послугу. */
export type ServiceReview = {
  id: number
  /** Імʼя та ініціал прізвища. */
  author_name: string
  initials: string
  avatar_url: string
  rating: number
  body: string
  created_at: string
  provider_id: number
  service_name: string
  /** Сторінка бізнесу: /servis/provider/{service_slug}. */
  service_slug: string
  /** Порожньо, якщо відгук про бізнес загалом. */
  offering_title: string
  /** Місто бізнесу; порожньо, якщо не вказане. */
  city_name: string
  city_slug: string
}

export type ServiceReviewInput = {
  target_type: 'provider' | 'offering'
  target_id: number
  rating: number
  body: string
}

/** Власний відгук автора в будь-якому статусі. */
export type OwnServiceReview = ServiceReviewInput & {
  id: number
  provider_id: number
  service_name: string
  service_slug: string
  offering_title: string
  status: ServiceReviewStatus
  reject_reason: string
  created_at: string
  updated_at: string
}
