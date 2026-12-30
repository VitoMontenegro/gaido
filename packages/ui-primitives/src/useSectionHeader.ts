import { useEffect, useState } from 'react'

/** Верхні посилання залишаються на місці, а прозора шапка — лише над десктопним банером. */
export function useSectionHeader(home: boolean, desktopWidth: number) {
  const query = `(min-width: ${desktopWidth}px)`
  const [mobile, setMobile] = useState(() => typeof window === 'undefined' || !window.matchMedia(query).matches)
  const [scrolled, setScrolled] = useState(false)

  useEffect(() => {
    const desktop = window.matchMedia(query)
    const onResize = () => setMobile(!desktop.matches)
    onResize()
    desktop.addEventListener('change', onResize)
    return () => desktop.removeEventListener('change', onResize)
  }, [query])

  useEffect(() => {
    if (!home) return
    const onScroll = () => setScrolled(window.scrollY > 16)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [home])

  const showSections = home && !scrolled
  return { mobile, showSections, solidHeader: mobile || !showSections }
}
