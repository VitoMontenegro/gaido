/**
 * Гість, якого відправили входити з форми чи зі сторінки, повертається туди після входу чи реєстрації.
 * Лист підтвердження та OAuth ведуть на головну розділу, тому намір живе в localStorage.
 */
export const BUSINESS_FORM_PATH = '/account/provider'
/** Позначка в адресі бізнесу: після входу прокрутити до форми відгуку. */
export const REVIEW_PARAM = 'vidhuk'

const KEY = 'gaido.servis.return-to'
const TTL_MS = 60 * 60 * 1000

type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

function defaultStore(): Store | null {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

/** Лише шлях усередині розділу: на чужий сайт звідси не потрапити. */
function isSectionPath(path: unknown): path is string {
  return typeof path === 'string' && path.startsWith('/') && !path.startsWith('//') && !path.startsWith('/\\')
}

export function rememberReturn(path: string, store = defaultStore(), now = Date.now()) {
  try {
    store?.setItem(KEY, JSON.stringify({ path, at: now }))
  } catch {
    // сховище вимкнене — повернення просто не буде
  }
}

export function pendingReturn(store = defaultStore(), now = Date.now()): string | null {
  try {
    const saved = JSON.parse(store?.getItem(KEY) ?? 'null') as { path?: unknown; at?: number } | null
    return saved && isSectionPath(saved.path) && now - Number(saved.at) < TTL_MS ? saved.path : null
  } catch {
    return null
  }
}

export function forgetReturn(store = defaultStore()) {
  try {
    store?.removeItem(KEY)
  } catch {
    // сховище вимкнене
  }
}
