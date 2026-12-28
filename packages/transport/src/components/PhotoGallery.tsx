import { useRef, useState, type KeyboardEvent, type TouchEvent } from 'react'
import { resolveMediaUrl } from '@gaido/api-client/api/http'

type Props = {
  photos: string[]
  alt: string
  /** cover — одна мініатюра з лічильником; grid — мініатюри в ряд. */
  layout?: 'cover' | 'grid'
  /** Розмір мініатюри (cover) або кожної мініатюри (grid). */
  thumbClassName?: string
}

const NAV = 'vezu-focus grid h-11 w-11 shrink-0 place-items-center rounded-full bg-white/95 text-xl text-ink'

/** Мініатюри фото транспорту зі збільшенням: хрестик, Escape, стрілки, свайп. */
export default function PhotoGallery({ photos, alt, layout = 'cover', thumbClassName }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const opener = useRef<HTMLButtonElement | null>(null)
  const touchX = useRef<number | null>(null)
  const [index, setIndex] = useState<number | null>(null)
  if (!photos.length) return null

  const many = photos.length > 1
  const open = (i: number, button: HTMLButtonElement) => {
    opener.current = button
    setIndex(i)
    dialog.current?.showModal()
  }
  const step = (by: number) => setIndex((i) => ((i ?? 0) + by + photos.length) % photos.length)

  const onKeyDown = (e: KeyboardEvent) => {
    if (!many) return
    if (e.key === 'ArrowLeft') step(-1)
    if (e.key === 'ArrowRight') step(1)
  }
  const onTouchEnd = (e: TouchEvent) => {
    const start = touchX.current
    touchX.current = null
    const delta = start === null ? 0 : e.changedTouches[0].clientX - start
    if (many && Math.abs(delta) > 40) step(delta > 0 ? -1 : 1)
  }

  const thumbs = layout === 'grid' ? photos : photos.slice(0, 1)

  return (
    <>
      <ul className={layout === 'grid' ? 'grid grid-cols-2 gap-2 sm:grid-cols-4' : 'min-w-0'}>
        {thumbs.map((photo, i) => (
          <li key={photo} className="min-w-0">
            <button
              type="button"
              className="vezu-focus relative block w-full overflow-hidden rounded-xl"
              aria-label={`Збільшити фото ${i + 1} з ${photos.length}: ${alt}`}
              onClick={(e) => open(i, e.currentTarget)}
            >
              <img
                src={resolveMediaUrl(photo)}
                alt=""
                loading="lazy"
                className={`w-full object-cover ${thumbClassName ?? (layout === 'grid' ? 'h-24' : 'h-48')}`}
              />
              {layout === 'cover' && many && (
                <span className="absolute bottom-2 right-2 rounded-full bg-black/70 px-2.5 py-1 text-xs font-medium text-white" aria-hidden="true">
                  1 / {photos.length}
                </span>
              )}
            </button>
          </li>
        ))}
      </ul>

      <dialog
        ref={dialog}
        aria-label={alt}
        className="m-auto w-[min(56rem,calc(100vw-1.5rem))] max-w-none rounded-2xl bg-ink p-3 text-white backdrop:bg-black/80"
        onClose={() => {
          setIndex(null)
          opener.current?.focus()
        }}
        onClick={(e) => {
          if (e.target === dialog.current) dialog.current?.close()
        }}
        onKeyDown={onKeyDown}
      >
        {index !== null && (
          <div
            className="space-y-3"
            onTouchStart={(e) => (touchX.current = e.touches[0].clientX)}
            onTouchEnd={onTouchEnd}
          >
            <div className="flex items-center justify-between gap-3">
              <p aria-live="polite" className="text-sm">
                Фото {index + 1} з {photos.length}
              </p>
              <button type="button" className={NAV} aria-label="Закрити" autoFocus onClick={() => dialog.current?.close()}>
                ✕
              </button>
            </div>
            <img src={resolveMediaUrl(photos[index])} alt={`${alt}, фото ${index + 1}`} className="max-h-[70vh] w-full object-contain" />
            {many && (
              <div className="flex justify-center gap-4">
                <button type="button" className={NAV} aria-label="Попереднє фото" onClick={() => step(-1)}>
                  ‹
                </button>
                <button type="button" className={NAV} aria-label="Наступне фото" onClick={() => step(1)}>
                  ›
                </button>
              </div>
            )}
          </div>
        )}
      </dialog>
    </>
  )
}
