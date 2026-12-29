import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent, type ReactNode } from 'react'
import { cn } from '@gaido/ui-primitives/cn'
import { dropIndex } from '../../lib/homeEditor'
import { useEditor } from './context'

type Props<T extends { id: string }> = {
  items: T[]
  onMove: (from: number, to: number) => void
  /** Назва елемента для кнопок і оголошень. */
  name: (item: T) => string
  label: string
  rowClassName?: string
  children: (item: T, controls: { handle: ReactNode; arrows: ReactNode }) => ReactNode
}

const EDGE = 70

/**
 * Список, який переставляють мишею чи пальцем за ручку, стрілками на ручці або кнопками.
 * Результат оголошується екранному диктору, фокус лишається на тій самій кнопці.
 */
export default function SortableList<T extends { id: string }>({ items, onMove, name, label, rowClassName, children }: Props<T>) {
  const { announce } = useEditor()
  const listRef = useRef<HTMLUListElement>(null)
  const refocus = useRef('')
  const [drag, setDrag] = useState<{ from: number; to: number } | null>(null)
  const pointer = useRef({ y: 0, frame: 0 })

  const move = (from: number, to: number, control: string) => {
    if (to < 0 || to >= items.length || from === to) return
    refocus.current = `${items[from].id}:${control}`
    announce(`«${name(items[from])}» переміщено: позиція ${to + 1} з ${items.length}`)
    onMove(from, to)
  }

  // React переставляє вузли, і пересунута кнопка губить фокус.
  useLayoutEffect(() => {
    if (!refocus.current) return
    const button = [...(listRef.current?.querySelectorAll<HTMLElement>('[data-move]') ?? [])].find((el) => el.dataset.move === refocus.current)
    refocus.current = ''
    button?.focus()
  }, [items])

  useEffect(() => () => cancelAnimationFrame(pointer.current.frame), [])

  const target = (from: number) => {
    const rows = [...(listRef.current?.children ?? [])].map((row) => row.getBoundingClientRect())
    return dropIndex(rows.map((r) => r.top + r.height / 2), from, pointer.current.y)
  }

  const stop = () => {
    cancelAnimationFrame(pointer.current.frame)
    setDrag(null)
  }

  const start = (e: PointerEvent, from: number) => {
    if (e.button !== 0) return
    e.currentTarget.setPointerCapture(e.pointerId)
    pointer.current.y = e.clientY
    setDrag({ from, to: from })
    // Біля краю екрана сторінка гортається сама, поки тримають рядок.
    const tick = () => {
      const { y } = pointer.current
      const step = y < EDGE ? y - EDGE : y > window.innerHeight - EDGE ? y - window.innerHeight + EDGE : 0
      if (step) {
        window.scrollBy(0, step / 5)
        setDrag((d) => d && { ...d, to: target(d.from) })
      }
      pointer.current.frame = requestAnimationFrame(tick)
    }
    pointer.current.frame = requestAnimationFrame(tick)
  }

  const onKeyDown = (e: KeyboardEvent, index: number) => {
    if (e.key === 'Escape' && drag) return stop()
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return
    e.preventDefault()
    move(index, index + (e.key === 'ArrowUp' ? -1 : 1), 'handle')
  }

  const arrow = (item: T, index: number, step: -1 | 1) => {
    const off = !(index + step in items)
    return (
      <button
        type="button"
        data-move={`${item.id}:${step}`}
        className={cn('nav-arrow h-10 w-10', off && 'cursor-not-allowed opacity-40')}
        aria-disabled={off}
        aria-label={`${step < 0 ? 'Вище' : 'Нижче'}: ${name(item)}`}
        onClick={() => move(index, index + step, String(step))}
      >
        <span aria-hidden>{step < 0 ? '↑' : '↓'}</span>
      </button>
    )
  }

  return (
    <ul ref={listRef} aria-label={label} className="space-y-2">
      {items.map((item, index) => (
        <li
          key={item.id}
          className={cn(
            'relative',
            rowClassName,
            drag?.from === index && 'opacity-50',
            drag && drag.to !== drag.from && drag.to === index && 'before:absolute before:inset-x-2 before:h-1 before:rounded-full before:bg-teal-deep',
            drag && (drag.to < drag.from ? 'before:-top-1.5' : 'before:-bottom-1.5'),
          )}
        >
          {children(item, {
            handle: (
              <button
                type="button"
                data-move={`${item.id}:handle`}
                className="inline-flex h-10 w-8 shrink-0 cursor-grab touch-none select-none items-center justify-center rounded-lg text-xl leading-none text-muted hover:bg-tint focus-visible:outline-2 focus-visible:outline-teal-deep active:cursor-grabbing"
                aria-label={`Перемістити «${name(item)}»: стрілки вгору та вниз`}
                title="Перетягніть або натискайте стрілки вгору та вниз"
                onPointerDown={(e) => start(e, index)}
                onPointerMove={(e) => {
                  if (!drag) return
                  pointer.current.y = e.clientY
                  const to = target(drag.from)
                  if (to !== drag.to) setDrag({ ...drag, to })
                }}
                onPointerUp={() => {
                  if (!drag) return
                  stop()
                  move(drag.from, target(drag.from), 'handle')
                }}
                onPointerCancel={stop}
                onKeyDown={(e) => onKeyDown(e, index)}
              >
                <span aria-hidden>⠿</span>
              </button>
            ),
            arrows: (
              <>
                {arrow(item, index, -1)}
                {arrow(item, index, 1)}
              </>
            ),
          })}
        </li>
      ))}
    </ul>
  )
}
