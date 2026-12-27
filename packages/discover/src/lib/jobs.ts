import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import { LANG_LABELS } from '@gaido/api-client/api/types/discover'
import { WORK_FORMAT_LABELS, type Job, type JobSubmit, type JobWorkFormat, type OwnJob } from '@gaido/api-client/api/types/jobs'

export const JOB_TITLE_MAX = 150
export const JOB_TEXT_MAX = 5000
export const JOB_LINE_MAX = 255
export const JOB_LANGUAGE_MAX = 50
export const JOB_URL_MAX = 500

/** Адреса сторінки вакансії. Шукаємо за id після останнього дефіса, slug — лише для людей. */
export function jobPath(job: Pick<Job, 'id' | 'slug'>): string {
  return `/vakansii/${jobRef(job)}`
}

export function jobRef(job: Pick<Job, 'id' | 'slug'>): string {
  return job.slug ? `${job.slug}-${job.id}` : String(job.id)
}

export function jobIdFromRef(ref: string): number {
  const match = /(?:^|-)([1-9]\d{0,14})$/.exec(ref)
  return match ? Number(match[1]) : 0
}

export type JobListState = { category: string; city: string }

export function readJobListState(params: URLSearchParams): JobListState {
  return { category: params.get('category')?.trim() ?? '', city: params.get('city')?.trim() ?? '' }
}

export function jobListHref({ category, city }: Partial<JobListState>): string {
  const params = new URLSearchParams()
  if (category) params.set('category', category)
  if (city) params.set('city', city)
  const search = params.toString()
  return `/vakansii${search ? `?${search}` : ''}`
}

export function jobDate(iso: string): string {
  return new Date(iso).toLocaleDateString('uk-UA', { day: 'numeric', month: 'long', year: 'numeric' })
}

export function languageLabel(language: string): string {
  return LANG_LABELS[language] ?? language
}

/** «Берлін · Гібридно»; для віддаленої роботи міста може не бути, зате може бути країна кандидатів. */
export function jobPlace(job: Pick<Job, 'city_name' | 'work_format' | 'country_name'>): string {
  const candidates = job.work_format === 'remote' && job.country_name ? `кандидати з країни: ${job.country_name}` : ''
  return [job.city_name, WORK_FORMAT_LABELS[job.work_format], candidates].filter(Boolean).join(' · ')
}

export type JobFormValues = Omit<JobSubmit, 'term_days'> & {
  /** null — не змінювати термін (лише під час редагування). */
  term_days: number | null
}

export function newJobValues(defaults: { category?: string; city_id?: number | null } = {}): JobFormValues {
  return {
    title: '',
    category: defaults.category ?? '',
    work_format: 'office',
    city_id: defaults.city_id ?? null,
    country_id: null,
    description: '',
    requirements: '',
    conditions: '',
    schedule_text: '',
    salary_text: '',
    language: '',
    contact_text: '',
    contact_url: '',
    term_days: 30,
  }
}

/** PUT замінює форму цілком, тому вона починається з усього, що вже збережено. */
export function jobFormValues(job: OwnJob): JobFormValues {
  return {
    title: job.title,
    category: job.category?.slug ?? '',
    work_format: job.work_format in WORK_FORMAT_LABELS ? job.work_format : ('office' as JobWorkFormat),
    city_id: job.city_id ?? null,
    country_id: job.country_id ?? null,
    description: job.description,
    requirements: job.requirements,
    conditions: job.conditions,
    schedule_text: job.schedule_text,
    salary_text: job.salary_text,
    language: languageLabel(job.language),
    contact_text: job.contact_text,
    contact_url: job.contact_url,
    term_days: null,
  }
}

export function jobSubmitBody({ term_days, ...values }: JobFormValues): JobSubmit {
  const body = { ...values, country_id: values.work_format === 'remote' ? values.country_id : null }
  return term_days === null ? body : { ...body, term_days }
}

/** Порядок полів у формі: за ним фокус переходить на першу помилку. */
export const JOB_FIELDS = [
  'title',
  'category',
  'work_format',
  'city_id',
  'country_id',
  'description',
  'requirements',
  'conditions',
  'schedule_text',
  'salary_text',
  'language',
  'contact_text',
  'contact_url',
  'term_days',
] as const

export type JobField = (typeof JOB_FIELDS)[number]
export type JobFieldErrors = Partial<Record<JobField, string>>

export function jobFieldErrors(error: unknown): JobFieldErrors {
  if (!(error instanceof ApiClientError) || error.code !== 'VALIDATION_ERROR') return {}
  const fields = (error.details as { fields?: Array<{ field: string; message: string }> } | undefined)?.fields
  const out: JobFieldErrors = {}
  for (const { field, message } of Array.isArray(fields) ? fields : []) {
    if ((JOB_FIELDS as readonly string[]).includes(field)) out[field as JobField] ??= message
  }
  return out
}

export function firstJobErrorField(errors: JobFieldErrors): JobField | undefined {
  return JOB_FIELDS.find((field) => errors[field])
}

const JOB_ERRORS: Record<string, string> = {
  PROVIDER_REQUIRED: 'Спочатку додайте свій бізнес у каталог.',
  PROVIDER_BLOCKED: 'Профіль заблоковано, тому вакансії не можна змінювати. Зверніться до підтримки.',
  ROLE_REVOKED: 'Доступ до розміщення скасовано адміністратором. Зверніться до підтримки.',
  RATE_LIMITED: 'Забагато спроб. Зачекайте кілька хвилин і спробуйте ще раз.',
  NOT_FOUND: 'Вакансію не знайдено: можливо, її вже видалено.',
  UNAUTHORIZED: 'Сесія завершилась. Увійдіть ще раз у новій вкладці й повторіть дію.',
}

export function jobErrorMessage(error: unknown): string {
  if (Object.keys(jobFieldErrors(error)).length > 0) return 'Перевірте позначені поля.'
  if (error instanceof ApiClientError) return formatApiError(error, JOB_ERRORS)
  return 'Не вдалося виконати дію. Перевірте зʼєднання з інтернетом і спробуйте ще раз.'
}
