function resolveApiBase(): string {
  if (typeof process !== 'undefined' && process.env) {
    // Server-side Next → Go (docker host / loopback). Browser uses relative URLs.
    if (typeof window === 'undefined') {
      const internal = process.env.API_INTERNAL_URL
      if (internal) return internal.replace(/\/$/, '')
    }
    const pub = process.env.NEXT_PUBLIC_API_URL ?? process.env.VITE_API_URL
    if (pub !== undefined) return pub.replace(/\/$/, '')
  }
  return ''
}

let API_BASE = resolveApiBase()

/** Re-read after env is available (tests / hot reload). */
export function resetApiBaseForTests() {
  API_BASE = resolveApiBase()
}

export type ApiError = {
  error: { code: string; message: string; request_id: string; details?: unknown }
}

export class ApiClientError extends Error {
  code: string
  requestId?: string
  details?: unknown

  constructor(code: string, message: string, requestId?: string, details?: unknown) {
    super(message)
    this.details = details
    this.name = 'ApiClientError'
    this.code = code
    this.requestId = requestId
  }
}

const API_ERROR_MESSAGES: Record<string, string> = {
  CARRIER_PROFILE_REQUIRED: 'Спочатку заповніть профіль перевізника',
  INVALID_CREDENTIALS: 'Невірний логін або пароль',
  FORBIDDEN: 'Недостатньо прав для цієї дії',
  NOT_FOUND: 'Запитаний ресурс не знайдено',
  VALIDATION: 'Перевірте правильність введених даних',
  VALIDATION_ERROR: 'Перевірте правильність введених даних',
  CONFLICT: 'Такий запис уже існує',
  SLUG_TAKEN: 'Ця адреса профілю вже зайнята',
  EMAIL_ALREADY_EXISTS: 'Користувач з таким email вже існує',
  LOGIN_ALREADY_EXISTS: 'Такий логін уже зайнятий',
  REVIEW_ALREADY_EXISTS: 'Ви вже залишили відгук на цю екскурсію',
  DISPUTE_ALREADY_EXISTS: 'Ви вже оскаржили цей відгук',
  RATE_LIMITED: 'Забагато спроб. Спробуйте пізніше',
  CITY_NOT_FOUND: 'Місто не знайдено на карті. Перевірте правопис назви.',
  MAIL_NOT_CONFIGURED: 'Поштовий сервер не налаштовано. Спробуйте пізніше',
  MAIL_SEND_FAILED: 'Не вдалося надіслати лист. Спробуйте пізніше',
  INVALID_TOKEN: 'Посилання недійсне або прострочене',
  INVALID_CURRENT_PASSWORD: 'Поточний пароль невірний',
  NO_PASSWORD: 'Встановіть пароль через лист «Забули пароль»',
  LAST_IDENTITY: 'Не можна вимкнути останній спосіб входу',
  SESSION_UNAVAILABLE: 'Не вдалося оновити сесію. Перевірте зʼєднання й спробуйте ще раз',
  OAUTH_UNAVAILABLE: 'Цей спосіб входу зараз недоступний',
}

export type ApiErrorHints = Partial<Record<string, string>>

const VALIDATION_MESSAGE_UA: Record<string, string> = {
  'email is required': 'Вкажіть email',
  'invalid email format': 'Невірний формат email',
  'login is required': 'Вкажіть логін',
  'login must be 3-32 latin letters, digits, _, . or -':
    'Логін: лише латиниця, цифри та символи _ . - (від 3 до 32 символів)',
  'password must be at least 8 characters': 'Пароль — мінімум 8 символів',
  'new password must differ': 'Новий пароль має відрізнятися від поточного',
  'current password is required': 'Вкажіть поточний пароль',
  'invalid JSON body': 'Невірний формат запиту',
  'first_name is required': 'Вкажіть імʼя',
  'last_name is required': 'Вкажіть прізвище',
  'privacy policy must be accepted': 'Потрібна згода з політикою конфіденційності',
  'site rules must be accepted': 'Потрібна згода з правилами сайту',
  'placement rules must be accepted': 'Потрібна згода з правилами розміщення',
  'unknown role': 'Невідома роль. Поверніться до вибору ролі й спробуйте ще раз',
  'upload failed': 'Не вдалося завантажити файл',
  'unsupported image format': 'Формат зображення не підтримується',
  'file too large': 'Файл занадто великий',
  'about must be at most 1000 characters': 'Про себе — максимум 1000 символів',
}

export function formatApiError(error: unknown, hints?: string | ApiErrorHints): string {
  if (error instanceof ApiClientError) {
    if (typeof hints === 'string' && error.code === 'UNAUTHORIZED') return hints
    if (hints && typeof hints === 'object' && hints[error.code]) return hints[error.code]!
    if (error.code === 'VALIDATION_ERROR' && error.message && error.message !== 'Validation failed') {
      return VALIDATION_MESSAGE_UA[error.message] ?? error.message
    }
    if (API_ERROR_MESSAGES[error.code]) return API_ERROR_MESSAGES[error.code]!
    return error.message
  }
  if (error instanceof Error && error.message) return error.message
  return 'Сталася помилка. Спробуйте ще раз.'
}

export type PublishMissingItem = { code: string; step: string; required: boolean; message: string }

/** Список незаповнених обовʼязкових пунктів із відповіді 422 PUBLISH_REQUIREMENTS. */
export function getPublishMissing(error: unknown): PublishMissingItem[] {
  if (!(error instanceof ApiClientError) || error.code !== 'PUBLISH_REQUIREMENTS') return []
  const missing = (error.details as { missing?: PublishMissingItem[] } | undefined)?.missing
  return Array.isArray(missing) ? missing : []
}

export function getApiErrorCode(error: unknown): string | undefined {
  return error instanceof ApiClientError ? error.code : undefined
}

let accessToken: string | null = null
/** none — сервер прямо сказав, що сесії немає; unavailable — тимчасовий збій, cookie могла вціліти. */
type RefreshResult = 'ok' | 'none' | 'unavailable'
let refreshPromise: Promise<RefreshResult> | null = null
/** Паузи перед повторами після 429, 5xx чи обриву мережі. */
const REFRESH_RETRY_MS = [1000, 3000]

export const ACT_AS_GUIDE_HEADER = 'X-Act-As-Guide-Id'
const ACT_AS_GUIDE_STORAGE_KEY = 'gaido.actAsGuideId'

function readSessionStorage(key: string): string | null {
  try {
    if (typeof sessionStorage === 'undefined') return null
    return sessionStorage.getItem(key)
  } catch {
    return null
  }
}

function writeSessionStorage(key: string, value: string | null) {
  try {
    if (typeof sessionStorage === 'undefined') return
    if (value == null || value === '') sessionStorage.removeItem(key)
    else sessionStorage.setItem(key, value)
  } catch {
    // private mode / disabled storage
  }
}

export function getActAsGuideId(): string | null {
  return readSessionStorage(ACT_AS_GUIDE_STORAGE_KEY)
}

export function setActAsGuideId(id: number | string | null) {
  if (id == null || id === '') {
    writeSessionStorage(ACT_AS_GUIDE_STORAGE_KEY, null)
    return
  }
  writeSessionStorage(ACT_AS_GUIDE_STORAGE_KEY, String(id))
}

export function clearActAsGuideId() {
  setActAsGuideId(null)
}

function applyActAsGuideHeader(headers: Headers) {
  const id = getActAsGuideId()
  if (id) headers.set(ACT_AS_GUIDE_HEADER, id)
}

export function setAccessToken(token: string | null) {
  accessToken = token
}

export function getAccessToken() {
  return accessToken
}

export function requireAccessToken() {
  if (!accessToken) {
    throw new ApiClientError('UNAUTHORIZED', 'Authentication required')
  }
}

function canRetryRefresh(path: string) {
  return (
    !!accessToken &&
    !path.includes('/auth/refresh') &&
    !path.includes('/auth/login') &&
    !path.includes('/auth/register') &&
    !path.includes('/auth/forgot-password') &&
    !path.includes('/auth/reset-password')
  )
}

/** @deprecated use getAccessToken — token is kept in memory only */
export function loadAccessToken() {
  return accessToken
}

export function getApiBase() {
  return API_BASE
}

async function parseApiError(res: Response): Promise<ApiClientError> {
  const err = (await res.json().catch(() => null)) as ApiError | null
  const code = err?.error?.code ?? 'UNKNOWN'
  const message = err?.error?.message ?? res.statusText
  return new ApiClientError(code, message, err?.error?.request_id, err?.error?.details)
}

async function requestRefresh(): Promise<RefreshResult> {
  try {
    const res = await fetch(`${API_BASE}/api/v1/auth/refresh`, {
      method: 'POST',
      credentials: 'include',
    })
    if (res.status === 401 || res.status === 403) {
      setAccessToken(null)
      return 'none'
    }
    const data = (await res.json().catch(() => null)) as { access_token?: string; authenticated?: boolean } | null
    if (!res.ok || !data) return 'unavailable'
    setAccessToken(data.access_token || null)
    return data.access_token ? 'ok' : 'none'
  } catch {
    return 'unavailable'
  }
}

function refreshSession(): Promise<RefreshResult> {
  refreshPromise ??= (async () => {
    try {
      let result = await requestRefresh()
      for (const delay of REFRESH_RETRY_MS) {
        if (result !== 'unavailable') break
        await new Promise((resolve) => setTimeout(resolve, delay))
        result = await requestRefresh()
      }
      return result
    } finally {
      refreshPromise = null
    }
  })()
  return refreshPromise
}

export async function refreshAccessToken(): Promise<boolean> {
  return (await refreshSession()) === 'ok'
}

/** Після 401: true — повторити запит із новим токеном. Тимчасовий збій — не вихід, тож помилка інша. */
async function refreshAfter401(): Promise<boolean> {
  const result = await refreshSession()
  if (result === 'unavailable') throw new ApiClientError('SESSION_UNAVAILABLE', 'Session refresh is unavailable')
  return result === 'ok'
}

/** Restore session from HttpOnly refresh cookie on page load. */
export async function bootstrapAuth(): Promise<boolean> {
  return refreshAccessToken()
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  if (!headers.has('Content-Type') && !(init.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
  }
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
  applyActAsGuideHeader(headers)

  const doFetch = () =>
    fetch(`${API_BASE}${path}`, {
      ...init,
      headers,
      credentials: 'include',
    })

  let res = await doFetch()

  if (res.status === 401 && canRetryRefresh(path)) {
    const refreshed = await refreshAfter401()
    if (refreshed) {
      if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
      else headers.delete('Authorization')
      res = await doFetch()
    }
  }

  if (!res.ok) throw await parseApiError(res)
  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export async function apiBlob(path: string): Promise<{ blob: Blob; contentType: string }> {
  const headers = new Headers()
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
  applyActAsGuideHeader(headers)

  const doFetch = () =>
    fetch(`${API_BASE}${path}`, {
      headers,
      credentials: 'include',
    })

  let res = await doFetch()

  if (res.status === 401 && canRetryRefresh(path)) {
    const refreshed = await refreshAfter401()
    if (refreshed) {
      if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
      else headers.delete('Authorization')
      res = await doFetch()
    }
  }

  if (!res.ok) throw await parseApiError(res)
  return {
    blob: await res.blob(),
    contentType: res.headers.get('Content-Type') ?? 'application/octet-stream',
  }
}

/** Повний URL зображення: зовнішній URL, шлях або public_key з медіа-сховища */
export function resolveMediaUrl(url: string): string {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  if (url.startsWith('/')) return versionStaticPath(url)
  const base = API_BASE.replace(/\/$/, '')
  return `${base}/api/v1/media/public/${url}`
}

function versionStaticPath(path: string): string {
  if (!path.startsWith('/images/') && !path.startsWith('/fonts/')) return path
  if (/[?&]v=/.test(path)) return path
  let buildId = 'dev'
  const fromEnv = typeof process !== 'undefined' ? process.env?.NEXT_PUBLIC_BUILD_ID || process.env?.VITE_BUILD_ID : ''
  if (fromEnv) buildId = fromEnv
  if (!buildId || buildId === 'dev') return path
  const sep = path.includes('?') ? '&' : '?'
  return `${path}${sep}v=${buildId}`
}
