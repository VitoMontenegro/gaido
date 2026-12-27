import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import {
  CLASSIFIED_RUBRIC_LABELS,
  type Classified,
  type ClassifiedRubric,
  type ClassifiedSubmit,
  type OwnClassified,
} from '@gaido/api-client/api/types/classifieds'

export const CLASSIFIED_TITLE_MAX = 120
export const CLASSIFIED_TEXT_MAX = 3000
export const CLASSIFIED_MAX_PHOTOS = 5
export const CLASSIFIED_LINE_MAX = 255
export const CLASSIFIED_URL_MAX = 500
/** Той самий перелік, що й у турів. */
export const CLASSIFIED_CURRENCIES = ['EUR', 'UAH', 'USD', 'PLN'] as const

export const FORUM_PATH = '/forum'
export const FORUM_RULES_PATH = '/forum/pravyla'
export const MY_CLASSIFIEDS_PATH = '/account/ogoloshennia'
export const NEW_CLASSIFIED_PATH = '/account/ogoloshennia/nove'

export const RUBRICS: ClassifiedRubric[] = ['seek', 'give', 'sell']

export const RUBRIC_SLUGS: Record<ClassifiedRubric, string> = { seek: 'shukaiu', give: 'daruiu', sell: 'prodam' }

export function rubricFromSlug(slug: string): ClassifiedRubric | undefined {
  return RUBRICS.find((rubric) => RUBRIC_SLUGS[rubric] === slug)
}

export function rubricPath(rubric?: ClassifiedRubric): string {
  return rubric ? `${FORUM_PATH}/${RUBRIC_SLUGS[rubric]}` : FORUM_PATH
}

export function classifiedRef(item: Pick<Classified, 'id' | 'slug'>): string {
  return item.slug ? `${item.slug}-${item.id}` : String(item.id)
}

/** Шукаємо за id після останнього дефіса, slug — лише для людей. */
export function classifiedPath(item: Pick<Classified, 'id' | 'slug'>): string {
  return `${FORUM_PATH}/ogoloshennia/${classifiedRef(item)}`
}

export function classifiedIdFromRef(ref: string): number {
  const match = /(?:^|-)([1-9]\d{0,14})$/.exec(ref)
  return match ? Number(match[1]) : 0
}

export type ForumState = { rubric?: ClassifiedRubric; category: string; city: string; q: string }

export const FORUM_SEARCH_MAX = 100

export function readForumState(rubric: ClassifiedRubric | undefined, params: URLSearchParams): ForumState {
  return {
    rubric,
    category: params.get('category')?.trim() ?? '',
    city: params.get('city')?.trim() ?? '',
    q: (params.get('q') ?? '').trim().slice(0, FORUM_SEARCH_MAX),
  }
}

export function forumHref({ rubric, category, city, q }: Partial<ForumState>): string {
  const params = new URLSearchParams()
  if (category) params.set('category', category)
  if (city) params.set('city', city)
  if (q?.trim()) params.set('q', q.trim())
  const search = params.toString()
  return `${rubricPath(rubric)}${search ? `?${search}` : ''}`
}

export function classifiedDate(iso: string): string {
  return new Date(iso).toLocaleDateString('uk-UA', { day: 'numeric', month: 'long', year: 'numeric' })
}

/** «Безкоштовно» для «Дарую», сума для «Продам», порожньо для «Шукаю». */
export function priceLabel(item: Pick<Classified, 'rubric' | 'price' | 'currency'>): string {
  if (item.rubric === 'give') return 'Безкоштовно'
  if (item.rubric !== 'sell' || item.price === null || !item.currency) return ''
  return new Intl.NumberFormat('uk-UA', {
    style: 'currency',
    currency: item.currency,
    minimumFractionDigits: Number.isInteger(item.price) ? 0 : 2,
    maximumFractionDigits: 2,
  }).format(item.price)
}

export function rubricLabel(rubric: ClassifiedRubric): string {
  return CLASSIFIED_RUBRIC_LABELS[rubric]
}

export type ClassifiedFormValues = Omit<ClassifiedSubmit, 'turnstile_token' | 'price'> & {
  /** Текст поля: кома замість крапки теж годиться. */
  price: string
}

export function newClassifiedValues(rubric?: ClassifiedRubric): ClassifiedFormValues {
  return {
    rubric: rubric ?? '',
    category: '',
    title: '',
    description: '',
    price: '',
    currency: 'EUR',
    city_id: null,
    contact_text: '',
    contact_url: '',
    photos: [],
  }
}

/** PUT замінює форму цілком, тому вона починається з усього, що вже збережено. */
export function classifiedFormValues(item: OwnClassified): ClassifiedFormValues {
  return {
    rubric: item.rubric,
    category: item.category.slug,
    title: item.title,
    description: item.description,
    price: item.price === null ? '' : String(item.price),
    currency: item.currency ?? 'EUR',
    city_id: item.city_id ?? null,
    contact_text: item.contact_text,
    contact_url: item.contact_url,
    photos: [...item.photos],
  }
}

export function classifiedSubmitBody({ price, ...values }: ClassifiedFormValues): ClassifiedSubmit {
  const amount = Number(price.replace(/\s/g, '').replace(',', '.'))
  const sell = values.rubric === 'sell'
  return { ...values, price: sell && price.trim() && Number.isFinite(amount) ? amount : null, currency: sell ? values.currency : '' }
}

/** Порядок полів у формі: за ним фокус переходить на першу помилку. */
export const CLASSIFIED_FIELDS = [
  'rubric',
  'category',
  'title',
  'description',
  'price',
  'currency',
  'city_id',
  'contact_text',
  'contact_url',
  'photos',
] as const

export type ClassifiedField = (typeof CLASSIFIED_FIELDS)[number]
export type ClassifiedFieldErrors = Partial<Record<ClassifiedField, string>>

export function classifiedFieldErrors(error: unknown): ClassifiedFieldErrors {
  if (!(error instanceof ApiClientError) || error.code !== 'VALIDATION_ERROR') return {}
  const fields = (error.details as { fields?: Array<{ field: string; message: string }> } | undefined)?.fields
  const out: ClassifiedFieldErrors = {}
  for (const { field, message } of Array.isArray(fields) ? fields : []) {
    if ((CLASSIFIED_FIELDS as readonly string[]).includes(field)) out[field as ClassifiedField] ??= message
  }
  return out
}

export function firstClassifiedErrorField(errors: ClassifiedFieldErrors): ClassifiedField | undefined {
  return CLASSIFIED_FIELDS.find((field) => errors[field])
}

const CLASSIFIED_ERRORS: Record<string, string> = {
  ACCOUNT_BLOCKED: 'Акаунт заблоковано, тому цю дію виконати не можна. Зверніться до підтримки.',
  RATE_LIMITED: 'Забагато спроб. Зачекайте кілька хвилин і спробуйте ще раз.',
  TURNSTILE_FAILED: 'Не вдалося підтвердити, що ви не робот. Пройдіть перевірку ще раз.',
  TURNSTILE_UNAVAILABLE: 'Перевірка тимчасово недоступна. Спробуйте трохи пізніше.',
  CLASSIFIED_STATUS: 'Ця дія вже недоступна: статус оголошення змінився. Оновіть сторінку.',
  NOT_FOUND: 'Оголошення не знайдено: можливо, його вже видалено або знято.',
  UNAUTHORIZED: 'Сесія завершилась. Увійдіть ще раз у новій вкладці й повторіть дію.',
}

export function classifiedErrorMessage(error: unknown): string {
  if (Object.keys(classifiedFieldErrors(error)).length > 0) return 'Перевірте позначені поля.'
  if (!(error instanceof ApiClientError)) {
    return 'Не вдалося виконати дію. Перевірте зʼєднання з інтернетом і спробуйте ще раз.'
  }
  if (error.code === 'CLASSIFIED_DAILY_LIMIT') {
    const retryAt = (error.details as { retry_at?: string } | undefined)?.retry_at
    const when = retryAt ? new Date(retryAt) : null
    const next =
      when && !Number.isNaN(when.getTime())
        ? ` Нове можна буде додати ${when.toLocaleString('uk-UA', { day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' })}.`
        : ' Спробуйте пізніше.'
    return `За добу можна додати не більше 3 оголошень.${next}`
  }
  return formatApiError(error, CLASSIFIED_ERRORS)
}
