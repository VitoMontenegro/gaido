import type { ContactChannel } from '../../hooks/useRevealContacts'
import type { BusinessCategoryRef } from './businesses'

export type ClassifiedStatus = 'pending' | 'published' | 'rejected' | 'archived'

export type ClassifiedRubric = 'seek' | 'give' | 'sell'

export const CLASSIFIED_RUBRIC_LABELS: Record<ClassifiedRubric, string> = {
  seek: 'Шукаю',
  give: 'Дарую',
  sell: 'Продам',
}

export const CLASSIFIED_STATUS_LABELS: Record<ClassifiedStatus, string> = {
  pending: 'На модерації',
  published: 'Опубліковано',
  rejected: 'Відхилено',
  archived: 'В архіві',
}

/** Оголошення у відкритих відповідях. Контактів тут немає: їх видає /contacts/reveal. */
export type Classified = {
  id: number
  slug: string
  rubric: ClassifiedRubric
  category: BusinessCategoryRef
  title: string
  description: string
  /** Ціна та валюта є лише в рубриці sell. */
  price: number | null
  currency: string | null
  /** Відсутній, якщо місто видалене. */
  city_id?: number
  city_name: string
  city_slug: string
  /** Ключі медіа; виводити через resolveMediaUrl. */
  photos: string[]
  status: ClassifiedStatus
  /** null до першої публікації. */
  published_at: string | null
  expires_at: string | null
  author: { name: string }
  recommendations_count: number
  is_recommended: boolean
  is_own: boolean
  contact_channels: ContactChannel[]
}

/** Оголошення в кабінеті автора. */
export type OwnClassified = Classified & {
  contact_text: string
  contact_url: string
  /** false — відвідувачі його не бачать. */
  is_visible: boolean
  /** Для автора заповнена лише в статусі rejected; модератор бачить і попередню. */
  reject_reason: string
  created_at: string
}

/** Оголошення для модератора. */
export type ModeratedClassified = OwnClassified & {
  user_id: number
  author_login: string
  /** Версія тексту: її надсилають під час публікації. */
  revision: number
  updated_at: string
}

export type ClassifiedCategory = BusinessCategoryRef

export type ClassifiedQuery = {
  rubric?: ClassifiedRubric
  category?: string
  city?: string
  q?: string
}

/** Тіло POST і PUT: PUT замінює форму цілком, токен потрібен лише для POST. */
export type ClassifiedSubmit = {
  rubric: ClassifiedRubric | ''
  category: string
  title: string
  description: string
  price: number | null
  currency: string
  city_id: number | null
  contact_text: string
  contact_url: string
  photos: string[]
  turnstile_token?: string
}

export type ClassifiedRecommendation = {
  is_recommended: boolean
  recommendations_count: number
}
