import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { BannerPage, HomeImage } from '@gaido/api-client/api/types/home'
import { createPortal } from 'react-dom'

const DOCUMENT = '<!doctype html><html lang="uk"><head></head><body></body></html>'

/**
 * Власне вікно потрібної ширини: верстка головної залежить від ширини вікна, а не контейнера.
 * Ширше за доступне місце — зменшується цілком, як знімок. inert не дає посиланням вивести з редактора.
 */
export default function PreviewFrame({ width, height, title, children, banner }: {
  width: number
  height: number
  title: string
  children: ReactNode
  banner?: { page: BannerPage; image: HomeImage }
}) {
  const boxRef = useRef<HTMLDivElement>(null)
  const [available, setAvailable] = useState(width)
  const [body, setBody] = useState<HTMLElement | null>(null)

  useEffect(() => {
    const box = boxRef.current
    if (!box) return
    const observer = new ResizeObserver(([entry]) => setAvailable(entry.contentRect.width))
    observer.observe(box)
    return () => observer.disconnect()
  }, [])

  const scale = Math.min(1, available / width)

  return (
    <div ref={boxRef} className="w-full">
      <div className="mx-auto overflow-hidden rounded-2xl border border-frame" style={{ width: width * scale, height: height * scale }}>
        <iframe
          title={title}
          srcDoc={banner ? undefined : DOCUMENT}
          src={banner ? `/${banner.page}/` : undefined}
          data-banner-preview={banner ? JSON.stringify(banner.image) : undefined}
          inert={!!banner}
          style={{ width, height, transform: `scale(${scale})`, transformOrigin: '0 0' }}
          onLoad={(e) => {
            if (banner) return
            const doc = e.currentTarget.contentDocument
            if (!doc) return
            const page = document.documentElement
            doc.documentElement.className = page.className
            doc.documentElement.style.cssText = page.style.cssText
            doc.head.replaceChildren(...[...document.querySelectorAll('link[rel="stylesheet"], style')].map((node) => node.cloneNode(true)))
            // Смуга прокрутки Windows звузила б «телефон».
            doc.head.append(Object.assign(doc.createElement('style'), { textContent: 'html{scrollbar-width:none}' }))
            setBody(doc.body)
          }}
        />
      </div>
      {body && createPortal(<div inert>{children}</div>, body)}
    </div>
  )
}
