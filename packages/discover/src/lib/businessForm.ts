import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import type { BusinessSubmit } from '@gaido/api-client/api/types/businesses'
import type { ProviderAccount } from '@gaido/api-client/api/types/discover'

export type BusinessFormValues = Omit<BusinessSubmit, 'turnstile_token'>

export const BUSINESS_MAX_PHOTOS = 8
export const BUSINESS_DESCRIPTION_MAX = 5000

/** Порядок полів у формі: за ним фокус переходить на першу помилку. */
export const BUSINESS_FIELDS = [
  'name',
  'category',
  'formats',
  'city_id',
  'description',
  'contacts',
  'phone',
  'telegram',
  'whatsapp',
  'viber',
  'email',
  'website',
  'instagram',
  'facebook',
  'photos',
] as const

export type BusinessField = (typeof BUSINESS_FIELDS)[number]
export type BusinessFieldErrors = Partial<Record<BusinessField, string>>

/**
 * Відправка замінює дані цілком, тому форма починається з усього, що вже збережено:
 * з профілю автора або з чернетки (рядок перевізника без ролі автора).
 */
export function businessFormValues(account: ProviderAccount): BusinessFormValues {
  const source = account.profile ? account : account.draft
  const p = account.profile ?? account.draft?.profile
  return {
    name: p?.display_name ?? account.identity_hint?.display_name ?? '',
    category: source?.category?.slug ?? '',
    city_id: source?.city_id ?? p?.primary_city_id ?? null,
    description: p?.about ?? '',
    phone: p?.phone ?? '',
    email: p?.email ?? '',
    telegram: p?.telegram ?? '',
    whatsapp: p?.whatsapp ?? '',
    viber: p?.viber ?? '',
    instagram: p?.instagram ?? '',
    facebook: p?.facebook ?? '',
    website: p?.website ?? '',
    formats: source?.formats?.length ? [...source.formats] : ['on_site'],
    photos: [...(source?.photos ?? [])],
  }
}

function isBusinessField(field: string): field is BusinessField {
  return (BUSINESS_FIELDS as readonly string[]).includes(field)
}

/** Помилки з error.details.fields; перше повідомлення поля головне. */
export function businessFieldErrors(error: unknown): BusinessFieldErrors {
  if (!(error instanceof ApiClientError) || error.code !== 'VALIDATION_ERROR') return {}
  const fields = (error.details as { fields?: Array<{ field: string; message: string }> } | undefined)?.fields
  const out: BusinessFieldErrors = {}
  for (const { field, message } of Array.isArray(fields) ? fields : []) {
    if (isBusinessField(field)) out[field] ??= message
  }
  return out
}

export function firstErrorField(errors: BusinessFieldErrors): BusinessField | undefined {
  return BUSINESS_FIELDS.find((field) => errors[field])
}

const SUBMIT_ERRORS: Record<string, string> = {
  PROVIDER_BLOCKED: 'Профіль заблоковано, тому зміни не зберігаються. Зверніться до підтримки.',
  ROLE_REVOKED: 'Доступ до розміщення скасовано адміністратором. Зверніться до підтримки.',
  RATE_LIMITED: 'Забагато спроб. Зачекайте кілька хвилин і спробуйте ще раз.',
  TURNSTILE_FAILED: 'Не вдалося підтвердити, що ви не робот. Пройдіть перевірку ще раз.',
  TURNSTILE_UNAVAILABLE: 'Перевірка тимчасово недоступна. Спробуйте трохи пізніше.',
  SLUG_TAKEN: 'Не вдалося створити адресу сторінки. Спробуйте ще раз.',
  UNAUTHORIZED: 'Сесія завершилась. Увійдіть ще раз у новій вкладці й повторіть збереження.',
}

export function submitErrorMessage(error: unknown): string {
  if (Object.keys(businessFieldErrors(error)).length > 0) return 'Перевірте позначені поля.'
  if (error instanceof ApiClientError) return formatApiError(error, SUBMIT_ERRORS)
  return 'Не вдалося зберегти. Перевірте зʼєднання з інтернетом і спробуйте ще раз.'
}
