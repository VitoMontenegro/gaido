import type { ContactChannel } from '../../hooks/useRevealContacts'
import type { BusinessCategoryRef } from './businesses'

export type JobStatus = 'published' | 'closed' | 'archived'

export type JobWorkFormat = 'office' | 'remote' | 'hybrid'

export const WORK_FORMAT_LABELS: Record<JobWorkFormat, string> = {
  office: 'На місці',
  remote: 'Віддалено',
  hybrid: 'Гібридно',
}

export type JobBusiness = {
  id: number
  slug: string
  name: string
  is_verified: boolean
}

/** Вакансія у відкритих відповідях. Контактів тут немає: їх видає /contacts/reveal. */
export type Job = {
  id: number
  slug: string
  provider_id?: number
  title: string
  company: string
  category: BusinessCategoryRef | null
  city_id?: number
  /** Порожньо, якщо місто не вказане (віддалена робота). */
  city_name: string
  city_slug: string
  region_id?: number
  /** Країна кандидатів на віддалену роботу; порожньо — без обмежень. */
  country_id?: number
  country_name: string
  work_format: JobWorkFormat
  description: string
  requirements: string
  conditions: string
  schedule_text: string
  salary_text: string
  /** Вільний текст; у старих записах — код мови. */
  language: string
  employment_type: string
  status: JobStatus
  published_at: string
  expires_at: string
  business: JobBusiness
  contact_channels: ContactChannel[]
}

/** Вакансія в кабінеті власника. */
export type OwnJob = Job & {
  contact_text: string
  contact_url: string
  /** false — відвідувачі її не бачать. */
  is_visible: boolean
}

export type JobQuery = {
  category?: string
  city?: string
  city_id?: number
  region_id?: number
  /** id бізнесу, не slug. */
  provider?: number
}

/** Тіло POST і PUT кабінету. PUT замінює форму цілком; без term_days термін не змінюється. */
export type JobSubmit = {
  title: string
  category: string
  work_format: JobWorkFormat
  city_id: number | null
  /** Лише для віддаленої роботи; null — без обмежень. */
  country_id: number | null
  description: string
  requirements: string
  conditions: string
  schedule_text: string
  salary_text: string
  language: string
  contact_text: string
  contact_url: string
  term_days?: number
}
