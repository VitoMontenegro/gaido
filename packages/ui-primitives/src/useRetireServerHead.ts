import { useEffect } from 'react'

/**
 * Адреса, для якої сервер віддав HTML. Беремо з даних навігації, а не з location: модуль може
 * завантажитися ліниво, вже після переходу всередині SPA.
 */
function readServedPath() {
  if (typeof window === 'undefined') return ''
  const entry = performance.getEntriesByType?.('navigation')[0]
  try {
    return entry ? new URL(entry.name).pathname : window.location.pathname
  } catch {
    return window.location.pathname
  }
}

const servedPath = readServedPath()

/**
 * Серверні теги (data-rh із SeoHead) лишаються в документі й після переходів усередині SPA,
 * а Helmet на React 19 лише додає свої поруч: canonical і опис першої сторінки «прилипали».
 * Вузли належать React, тому не видаляємо їх, а знімаємо атрибут, що надає їм значення.
 */
export function useRetireServerHead(hasUrl: boolean, hasDescription: boolean, hasImage: boolean) {
  useEffect(() => {
    const retire = (selector: string, attribute: string) =>
      document.querySelectorAll(`${selector}[data-rh]`).forEach((node) => node.removeAttribute(attribute))
    // Після переходу старий noindex не має лишатися. На самій сторінці його не чіпаємо:
    // закриту від індексації сторінку (зокрема весь staging) знає лише сервер.
    const moved = window.location.pathname !== servedPath
    retire(moved ? 'meta[name="robots"]' : 'meta[name="robots"]:not([content*="noindex"])', 'name')
    retire('meta[property="og:title"]', 'property')
    retire('meta[name="twitter:title"]', 'name')
    if (hasUrl) {
      retire('link[rel="canonical"]', 'rel')
      retire('link[rel="alternate"][hreflang]', 'rel')
      retire('meta[property="og:url"]', 'property')
    }
    if (hasDescription) {
      retire('meta[name="description"]', 'name')
      retire('meta[property="og:description"]', 'property')
      retire('meta[name="twitter:description"]', 'name')
    }
    if (hasImage) {
      retire('meta[property="og:image"]', 'property')
      retire('meta[name="twitter:image"]', 'name')
    }
  })
}
