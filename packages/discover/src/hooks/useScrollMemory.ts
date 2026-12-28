import { useEffect, useLayoutEffect, useRef } from 'react'
import { useLocation, useNavigationType } from 'react-router-dom'

type Saved = { y: number; pages: number }

const storageKey = (key: string) => `gaido.servis.scroll.${key}`

function read(key: string): Saved | null {
  try {
    const saved = JSON.parse(sessionStorage.getItem(storageKey(key)) ?? 'null') as Saved | null
    return saved && Number.isFinite(saved.y) && Number.isFinite(saved.pages) ? saved : null
  } catch {
    return null
  }
}

function write(key: string, saved: Saved) {
  try {
    sessionStorage.setItem(storageKey(key), JSON.stringify(saved))
  } catch {
    // сховище вимкнене — сторінка відкриється згори
  }
}

type Options = {
  /** Вміст на місці, можна прокручувати. */
  ready: boolean
  /** Скільки порцій списку завантажено. */
  pages?: number
  /** Довантажує наступну порцію; undefined — більше нічого немає. */
  loadMore?: () => void
}

/**
 * «Назад» повертає на те саме місце: ScrollToTop вимикає відновлення прокрутки в браузері.
 * Якщо кеш списку вже зник, спершу довантажуємо стільки ж порцій.
 */
export function useScrollMemory({ ready, pages = 1, loadMore }: Options) {
  const { key } = useLocation()
  const navigationType = useNavigationType()
  const target = useRef<Saved | null>(null)
  const pagesRef = useRef(pages)
  pagesRef.current = pages

  useLayoutEffect(() => {
    target.current = navigationType === 'POP' ? read(key) : null
    let y = window.scrollY
    const onScroll = () => {
      y = window.scrollY
    }
    const save = () => {
      // Поки місце не відновлено, поточна прокрутка нічого не означає.
      if (!target.current) write(key, { y, pages: pagesRef.current })
    }
    window.addEventListener('scroll', onScroll, { passive: true })
    window.addEventListener('pagehide', save)
    return () => {
      window.removeEventListener('scroll', onScroll)
      window.removeEventListener('pagehide', save)
      save()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- тип переходу важливий лише разом із новим key
  }, [key])

  const canLoadMore = Boolean(loadMore)
  useEffect(() => {
    const saved = target.current
    if (!saved || !ready) return
    if (pages < saved.pages && loadMore) {
      loadMore()
      return
    }
    requestAnimationFrame(() => {
      if (target.current !== saved) return
      target.current = null
      window.scrollTo({ top: saved.y, behavior: 'instant' })
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps -- loadMore щоразу нова функція
  }, [key, ready, pages, canLoadMore])
}
