import { useEffect, useRef, useState } from 'react'

const SITE_KEY = process.env.NEXT_PUBLIC_TURNSTILE_SITE_KEY?.trim() ?? ''
const SCRIPT_SRC = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'

/** false — ключ не заданий: віджета немає, форма працює без токена. */
export const turnstileEnabled = SITE_KEY !== ''

type TurnstileApi = {
  render: (container: HTMLElement, options: Record<string, unknown>) => string
  remove: (widgetId: string) => void
}

declare global {
  interface Window {
    turnstile?: TurnstileApi
  }
}

let script: Promise<TurnstileApi> | null = null

function loadTurnstile(): Promise<TurnstileApi> {
  if (window.turnstile) return Promise.resolve(window.turnstile)
  script ??= new Promise<TurnstileApi>((resolve, reject) => {
    const el = document.createElement('script')
    el.src = SCRIPT_SRC
    el.async = true
    const fail = () => {
      script = null
      el.remove()
      reject(new Error('turnstile unavailable'))
    }
    el.onload = () => (window.turnstile ? resolve(window.turnstile) : fail())
    el.onerror = fail
    document.head.appendChild(el)
  })
  return script
}

type Props = {
  /** Порожній рядок — токена немає (ще не пройдено, прострочений або помилка). */
  onToken: (token: string) => void
  /** Токен одноразовий: після кожної відправки змініть значення, щоб отримати новий. */
  resetKey?: number
}

export default function TurnstileWidget({ onToken, resetKey = 0 }: Props) {
  const containerRef = useRef<HTMLDivElement>(null)
  const onTokenRef = useRef(onToken)
  const [failed, setFailed] = useState(false)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    onTokenRef.current = onToken
  }, [onToken])

  useEffect(() => {
    if (!turnstileEnabled) return
    let widgetId: string | undefined
    let cancelled = false
    setFailed(false)
    onTokenRef.current('')
    loadTurnstile()
      .then((api) => {
        if (cancelled || !containerRef.current) return
        widgetId = api.render(containerRef.current, {
          sitekey: SITE_KEY,
          language: 'uk',
          size: 'flexible',
          callback: (token: string) => onTokenRef.current(token),
          'expired-callback': () => onTokenRef.current(''),
          'error-callback': () => onTokenRef.current(''),
        })
      })
      .catch(() => {
        if (!cancelled) setFailed(true)
      })
    return () => {
      cancelled = true
      if (widgetId) window.turnstile?.remove(widgetId)
    }
  }, [resetKey, attempt])

  if (!turnstileEnabled) return null

  return (
    <div>
      <div ref={containerRef} className="max-w-sm empty:hidden" />
      {failed && (
        <p className="text-sm text-red-700" role="alert">
          Не вдалося завантажити перевірку «я не робот».{' '}
          <button type="button" className="link-accent text-sm" onClick={() => setAttempt((n) => n + 1)}>
            Спробувати ще раз
          </button>
        </p>
      )}
    </div>
  )
}
