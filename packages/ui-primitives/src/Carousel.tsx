import { useCallback, useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from 'react'
import { cn } from './cn'

const ARROW =
  'vezu-focus flex h-11 w-11 cursor-pointer items-center justify-center rounded-full bg-surface text-teal-deep transition hover:bg-teal-deep hover:text-white'

function ArrowIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn('h-5.5 w-5.5 shrink-0', className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <path d="M3 12h18m-7-7 7 7-7 7" />
    </svg>
  )
}

/** Відстань між початками сусідніх карток. */
function cardStep(rail: HTMLElement) {
  const [first, second] = rail.children as HTMLCollectionOf<HTMLElement>
  return second ? second.offsetLeft - first.offsetLeft : rail.clientWidth
}

type Props<T> = {
  items: T[]
  renderItem: (item: T, index: number) => ReactNode
  /** Назва списку для екранних дикторів. */
  label: string
  /** Місце кнопок у сітці батьківського блоку. */
  controlsClassName: string
  listClassName: string
}

/**
 * Горизонтальна стрічка карток: 1, 2 або 3 в ряд, гортання пальцем, кнопками та стрілками клавіатури.
 * Повертає фрагмент: кнопки й список розставляє сітка батьківського блоку.
 */
export default function Carousel<T extends { id: number }>({ items, renderItem, label, controlsClassName, listClassName }: Props<T>) {
  const railRef = useRef<HTMLUListElement>(null)
  const [view, setView] = useState({ first: 0, visible: items.length })

  const update = useCallback(() => {
    const rail = railRef.current
    if (!rail) return
    const step = cardStep(rail)
    if (step <= 0) return
    const card = (rail.children[0] as HTMLElement).offsetWidth
    const visible = Math.max(1, Math.round((rail.clientWidth + step - card) / step))
    const first = Math.min(Math.round(rail.scrollLeft / step), Math.max(0, items.length - visible))
    setView((prev) => (prev.first === first && prev.visible === visible ? prev : { first, visible }))
  }, [items.length])

  useEffect(() => {
    const rail = railRef.current
    if (!rail) return
    update()
    const observer = new ResizeObserver(update)
    observer.observe(rail)
    return () => observer.disconnect()
  }, [update])

  // Гортає на одну картку; з краю переходить на інший край.
  const move = (dir: 1 | -1) => {
    const rail = railRef.current
    if (!rail) return
    const step = cardStep(rail)
    const last = rail.scrollWidth - rail.clientWidth
    const target = (Math.round(rail.scrollLeft / step) + dir) * step
    const left = target < -2 ? last : target > last + 2 ? 0 : target
    const smooth = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    rail.scrollTo({ left, behavior: smooth ? 'smooth' : 'auto' })
  }

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return
    e.preventDefault()
    move(e.key === 'ArrowRight' ? 1 : -1)
  }

  const scrollable = items.length > view.visible
  const last = Math.min(items.length, view.first + view.visible)

  return (
    <>
      {scrollable && (
        <div className={cn('flex items-center gap-3 justify-self-center', controlsClassName)}>
          <button type="button" className={ARROW} aria-label="Попередній відгук" onClick={() => move(-1)}>
            <ArrowIcon className="rotate-180" />
          </button>
          <output className="text-[15px] font-medium tabular-nums text-[#214347]">
            {view.first + 1}
            {view.visible > 1 && `–${last}`} / {items.length}
          </output>
          <button type="button" className={ARROW} aria-label="Наступний відгук" onClick={() => move(1)}>
            <ArrowIcon />
          </button>
        </div>
      )}
      <ul
        ref={railRef}
        className={cn(
          'vezu-focus relative grid snap-x snap-mandatory auto-cols-[100%] grid-flow-col gap-4 overflow-x-auto overscroll-x-contain rounded-[18px] [scrollbar-width:none] min-[651px]:auto-cols-[calc((100%-16px)/2)] min-[961px]:auto-cols-[calc((100%-32px)/3)] [&::-webkit-scrollbar]:hidden',
          listClassName,
        )}
        aria-label={label}
        tabIndex={scrollable ? 0 : undefined}
        onScroll={update}
        onKeyDown={scrollable ? onKeyDown : undefined}
      >
        {items.map((item, i) => (
          <li key={item.id} className="min-w-0 snap-start">
            {renderItem(item, i)}
          </li>
        ))}
      </ul>
    </>
  )
}
