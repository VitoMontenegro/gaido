/**
 * Гість, який ішов до форми бізнесу, повертається на неї після входу чи реєстрації.
 * Лист підтвердження та OAuth ведуть на головну розділу, тому намір живе в localStorage.
 */
export const BUSINESS_FORM_PATH = '/account/provider'

const KEY = 'gaido.servis.business-form'
const TTL_MS = 60 * 60 * 1000

type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

function defaultStore(): Store | null {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

export function rememberBusinessForm(store = defaultStore(), now = Date.now()) {
  try {
    store?.setItem(KEY, String(now))
  } catch {
    // сховище вимкнене — повернення просто не буде
  }
}

export function businessFormPending(store = defaultStore(), now = Date.now()): boolean {
  try {
    const saved = Number(store?.getItem(KEY))
    return saved > 0 && now - saved < TTL_MS
  } catch {
    return false
  }
}

export function forgetBusinessForm(store = defaultStore()) {
  try {
    store?.removeItem(KEY)
  } catch {
    // сховище вимкнене
  }
}
