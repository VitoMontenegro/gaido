/**
 * Куди повернути гостя після входу. Вхід паролем бере адресу зі стану маршруту,
 * а Google, Facebook і лист підтвердження ведуть на головну розділу, тому намір живе в localStorage.
 */
const KEY = 'gaido.vezu.return-to'
const TTL_MS = 60 * 60 * 1000

export function rememberReturn(path: string) {
  try {
    window.localStorage.setItem(KEY, JSON.stringify({ path, at: Date.now() }))
  } catch {
    // сховище вимкнене — повернення просто не буде
  }
}

export function pendingReturn(): string | null {
  try {
    const saved = JSON.parse(window.localStorage.getItem(KEY) ?? 'null') as { path?: unknown; at?: number } | null
    const path = saved?.path
    if (typeof path !== 'string' || !path.startsWith('/') || path.startsWith('//') || path.startsWith('/\\')) return null
    return Date.now() - Number(saved?.at) < TTL_MS ? path : null
  } catch {
    return null
  }
}

export function forgetReturn() {
  try {
    window.localStorage.removeItem(KEY)
  } catch {
    // сховище вимкнене
  }
}
