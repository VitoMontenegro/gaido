import type { TourCountry, TourFields, TourInquiryStatus, TourOwnerState, TourRecurrence } from '@gaido/api-client/api/tours'

/** Старі адреси видів турів → актуальний slug (порожнє = увесь каталог). */
export const TOUR_CATEGORY_ALIASES: Record<string, string> = {
  'rizdvyani-novorichni': 'svyatkovi-tury',
  fototury: '',
  hiking: 'pokhody-velo-sport',
}

export function resolveTourCategorySlug(slug: string) {
  if (Object.prototype.hasOwnProperty.call(TOUR_CATEGORY_ALIASES, slug)) return TOUR_CATEGORY_ALIASES[slug]
  return slug
}

export function tourCountries(t: { countries?: TourCountry[]; country_name?: string }): string[] {
  const fromList = (t.countries ?? []).map((c) => c.name).filter(Boolean)
  if (fromList.length) return fromList
  return t.country_name ? [t.country_name] : []
}

export function countriesCountLabel(n: number) {
  return `${n} ${plural(n, 'країна', 'країни', 'країн')}`
}

export function tourCountriesLine(t: { countries?: TourCountry[]; country_name?: string }, max = 4) {
  const names = tourCountries(t)
  if (names.length === 0) return ''
  if (names.length <= max) return names.join(' · ')
  return `${names.slice(0, 3).join(' · ')} +${names.length - 3}`
}

/** Мінімальна тривалість тура: одноденні поїздки — це екскурсії. */
export const TOUR_MIN_DAYS = 2
export const TOUR_MAX_DAYS = 60
export const TOUR_MAX_PARTICIPANTS = 500
export const TOUR_CURRENCIES = ['EUR', 'UAH', 'USD', 'PLN'] as const

const CURRENCY_SYMBOL: Record<string, string> = { EUR: '€', USD: '$', UAH: 'грн', PLN: 'zł' }

export function tourPrice(price: number, currency: string) {
  if (!price || price <= 0) return 'Ціна за запитом'
  const sym = CURRENCY_SYMBOL[currency?.toUpperCase()] ?? currency
  return `від ${Number(price).toLocaleString('uk-UA')} ${sym}`
}

export function daysWord(n: number) {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return 'день'
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return 'дні'
  return 'днів'
}

export function plural(n: number, one: string, few: string, many: string) {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few
  return many
}

export function departuresCount(n: number) {
  return `${n} ${plural(n, 'заїзд', 'заїзди', 'заїздів')}`
}

export function tourDays(n: number) {
  return `${n} ${daysWord(n)}`
}

export function nightsLabel(days: number) {
  const nights = Math.max(0, days - 1)
  const mod10 = nights % 10
  const mod100 = nights % 100
  const word = mod10 === 1 && mod100 !== 11 ? 'ніч' : mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) ? 'ночі' : 'ночей'
  return `${nights} ${word}`
}

function parseISODate(s: string) {
  const [y, m, d] = s.split('-').map(Number)
  return new Date(Date.UTC(y, (m || 1) - 1, d || 1))
}

export function isoDate(d: Date) {
  return d.toISOString().slice(0, 10)
}

export function addDaysISO(s: string, n: number) {
  const d = parseISODate(s)
  d.setUTCDate(d.getUTCDate() + n)
  return isoDate(d)
}

/** Дата закінчення заїзду: початок + (тривалість − 1). Та сама формула, що на сервері. */
export function departureEnd(start: string, durationDays: number) {
  return addDaysISO(start, Math.max(1, durationDays) - 1)
}

export function formatDate(s: string, opts: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'long' }) {
  if (!s) return ''
  return parseISODate(s).toLocaleDateString('uk-UA', { timeZone: 'UTC', ...opts })
}

export function formatDateRange(start: string, end: string) {
  if (!start) return ''
  const a = parseISODate(start)
  const b = parseISODate(end || start)
  const sameYear = a.getUTCFullYear() === b.getUTCFullYear()
  const left = a.toLocaleDateString('uk-UA', { timeZone: 'UTC', day: 'numeric', month: 'long', ...(sameYear ? {} : { year: 'numeric' }) })
  const right = b.toLocaleDateString('uk-UA', { timeZone: 'UTC', day: 'numeric', month: 'long', year: 'numeric' })
  return `${left} – ${right}`
}

/** Сьогодні за київським часом (YYYY-MM-DD) — як на сервері. */
export function todayKyiv() {
  const parts = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Kyiv', year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date())
  return parts
}

export const OWNER_STATE_LABELS: Record<TourOwnerState, string> = {
  draft: 'Чернетка',
  pending: 'На погодженні',
  rejected: 'Відхилено — чернетка',
  no_dates: 'Немає майбутніх дат — приховано',
  published: 'У каталозі',
}

export const OWNER_STATE_HINTS: Record<TourOwnerState, string> = {
  draft: 'Тур бачите лише ви. Заповніть обовʼязкові поля, додайте дату заїзду та надішліть на модерацію.',
  pending: 'Тур перевіряє адміністрація. Очікуйте, з вами звʼяжуться щодо оплати та публікації.',
  rejected: 'Потрібні правки — перегляньте коментар адміністратора та надішліть повторно.',
  no_dates: 'Тур погоджено, але всі дати заїздів минули. Додайте нову дату, щоб повернути його в каталог.',
  published: 'Тур опубліковано та доступно для заявок у каталозі.',
}

export const DEPARTURE_STATUS_LABELS: Record<string, string> = {
  draft: 'Не надіслано на погодження',
  pending: 'На погодженні',
  approved: 'Погоджено',
  cancelled: 'Скасовано',
}

export const TOUR_INQUIRY_STATUS_LABELS: Record<TourInquiryStatus, string> = {
  new: 'Нова',
  discussing: 'В роботі',
  pending: 'Очікує підтвердження',
  booked: 'Підтверджена',
  done: 'Завершена',
  cancelled: 'Скасована',
}

export const TOUR_INQUIRY_STATUS_HINTS: Record<TourInquiryStatus, string> = {
  new: 'Заявку надіслано організатору. Очікуйте відповіді в чаті — зазвичай протягом 24 годин.',
  discussing: 'Організатор узяв заявку в роботу та уточнює деталі поїздки.',
  pending: 'Організатор очікує від вас підтвердження участі або передоплати.',
  booked: 'Участь підтверджено, місця на заїзд зарезервовано за вами.',
  done: 'Поїздку завершено.',
  cancelled: 'Заявку скасовано, місця повернуто у вільний доступ.',
}

export const TOUR_INQUIRY_STATUS_TONE: Record<TourInquiryStatus, string> = {
  new: 'bg-sky-50 text-sky-800 border border-sky-200',
  discussing: 'bg-amber-50 text-amber-900 border border-amber-200',
  pending: 'bg-orange-50 text-orange-900 border border-orange-200',
  booked: 'bg-emerald-50 text-emerald-800 border border-emerald-200',
  done: 'bg-stone-100 text-stone-700 border border-stone-200',
  cancelled: 'bg-red-50 text-red-700 border border-red-200',
}

export const SEAT_REASON_LABELS: Record<string, string> = {
  inquiry_confirmed: 'Підтверджено заявку',
  inquiry_released: 'Повернуто місця зі скасованої заявки',
  manual_set: 'Встановлено вручну',
  manual_full: 'Позначено заповненим',
  manual_offline: 'Запис поза сайтом',
  manual_return: 'Повернення місць поза сайтом',
}

export const WEEKDAYS = [
  { value: 1, short: 'Пн' },
  { value: 2, short: 'Вт' },
  { value: 3, short: 'Ср' },
  { value: 4, short: 'Чт' },
  { value: 5, short: 'Пт' },
  { value: 6, short: 'Сб' },
  { value: 0, short: 'Нд' },
]

const MAX_BATCH = 200

/**
 * Попередній перегляд дат повторення (сервер генерує ті самі дати і перевіряє їх ще раз).
 * Повертає null, якщо дат забагато.
 */
export function previewRecurrence(r: TourRecurrence, today = todayKyiv()): string[] | null {
  if (!r.start_date || r.start_date < today) return []
  if (r.frequency === 'once') return [r.start_date]
  if (!r.until || r.until < r.start_date) return []
  const interval = Math.min(12, Math.max(1, r.interval || 1))
  const out: string[] = []
  if (r.frequency === 'weekly') {
    const start = parseISODate(r.start_date)
    const days = new Set(r.weekdays && r.weekdays.length ? r.weekdays : [start.getUTCDay()])
    const mondayOf = (d: Date) => {
      const m = new Date(d)
      m.setUTCDate(m.getUTCDate() - ((d.getUTCDay() + 6) % 7))
      return m
    }
    const startMonday = mondayOf(start).getTime()
    for (let d = new Date(start); isoDate(d) <= r.until; d.setUTCDate(d.getUTCDate() + 1)) {
      if (!days.has(d.getUTCDay())) continue
      const weeks = Math.round((mondayOf(d).getTime() - startMonday) / (7 * 86400000))
      if (weeks % interval !== 0) continue
      out.push(isoDate(d))
      if (out.length > MAX_BATCH) return null
    }
  } else {
    const start = parseISODate(r.start_date)
    const day = start.getUTCDate()
    for (let k = 0; k < 480; k++) {
      const d = new Date(Date.UTC(start.getUTCFullYear(), start.getUTCMonth() + k * interval, day))
      if (isoDate(d) > r.until) break
      if (d.getUTCDate() !== day) continue
      out.push(isoDate(d))
      if (out.length > MAX_BATCH) return null
    }
  }
  return out.filter((d) => d >= today)
}

/** Мінімум фото локацій для публікації. */
export const TOUR_MIN_PHOTOS = 3

export type TourRequirement = { field: string; label: string; message: string; done: boolean }

/**
 * Обовʼязкові пункти картки тура для погодження і публікації.
 * Ті самі правила перевіряє сервер (tour.ValidateForSubmit); дата заїзду перевіряється окремо.
 */
export function tourRequirements(f: TourFields): TourRequirement[] {
  const c = f.content
  const described = new Set(c.program.filter((d) => d.description.trim()).map((d) => d.day))
  const missingDays: number[] = []
  for (let d = 1; d <= (f.duration_days || 0); d++) if (!described.has(d)) missingDays.push(d)
  const r = (field: string, label: string, message: string, done: boolean): TourRequirement => ({ field, label, message, done })
  return [
    r('title', 'Назва', 'Вкажіть назву тура (від 5 символів)', f.title.trim().length >= 5),
    r(
      f.multi_country ? 'country_ids' : 'country_id',
      f.multi_country ? 'Країни маршруту' : 'Країна',
      f.multi_country ? 'Додайте щонайменше 2 країни' : 'Оберіть країну',
      f.multi_country ? (f.country_ids?.length ?? 0) >= 2 : !!f.country_id,
    ),
    r('content.summary', 'Короткий опис', 'Заповніть це поле', f.content.summary.trim().length > 0),
    r('category_ids', 'Вид туру', 'Оберіть вид туру', f.category_ids.length > 0),
    r('max_participants', 'Кількість людей у групі', 'Вкажіть кількість учасників', f.max_participants >= 1),
    r('duration_days', 'Кількість днів', 'Тур — від 2 днів', f.duration_days >= TOUR_MIN_DAYS && f.duration_days <= TOUR_MAX_DAYS),
    r(
      'content.program',
      'Програма по днях',
      `Опишіть кожен день${missingDays.length ? ` (бракує: ${missingDays.join(', ')})` : ''}`,
      f.duration_days >= TOUR_MIN_DAYS && missingDays.length === 0,
    ),
    r('content.start_city', 'Старт із міста', 'Вкажіть місто старту', !!c.start_city.trim()),
    r('content.end_city', 'Закінчення в місті', 'Вкажіть місто закінчення', !!c.end_city.trim()),
    r('price', 'Ціна', 'Вкажіть ціну', f.price > 0),
    r('content.price_includes', 'Що входить у вартість', 'Додайте хоча б один пункт', c.price_includes.length > 0),
    r('content.price_excludes', 'Що оплачується додатково', 'Додайте хоча б один пункт', c.price_excludes.length > 0),
    r('content.booking_terms', 'Умови бронювання та оплати', 'Опишіть умови бронювання та оплати', c.booking_terms.trim().length >= 10),
    r(
      'content.gallery',
      `Фото локацій (мін. ${TOUR_MIN_PHOTOS})`,
      `Додайте щонайменше ${TOUR_MIN_PHOTOS} фото (зараз ${c.gallery.length})`,
      c.gallery.length >= TOUR_MIN_PHOTOS,
    ),
  ]
}

/** Тур починається і закінчується в одному місті. */
export function isSameCity(c?: { start_city?: string; end_city?: string } | null): boolean {
  const start = c?.start_city?.trim().toLocaleLowerCase('uk') ?? ''
  return !!start && start === (c?.end_city?.trim().toLocaleLowerCase('uk') ?? '')
}
