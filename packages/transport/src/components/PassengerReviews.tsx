import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { transportApi } from '@gaido/api-client/api/transport'
import type { TransportReview } from '@gaido/api-client/api/types/transport'
import HomeIcon from './HomeIcon'
import ReviewCard from './ReviewCard'

const ARROW =
  'vezu-focus flex h-11 w-11 cursor-pointer items-center justify-center rounded-full bg-surface text-teal-deep transition hover:bg-teal-deep hover:text-white'

/** Відстань між початками сусідніх карток. */
function cardStep(rail: HTMLElement) {
  const [first, second] = rail.children as HTMLCollectionOf<HTMLElement>
  return second ? second.offsetLeft - first.offsetLeft : rail.clientWidth
}

function Carousel({ items }: { items: TransportReview[] }) {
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
        <div className="row-start-3 flex items-center gap-3 justify-self-center min-[651px]:col-start-2 min-[651px]:row-start-1">
          <button type="button" className={ARROW} aria-label="Попередній відгук" onClick={() => move(-1)}>
            <HomeIcon name="arrow" className="rotate-180" />
          </button>
          <output className="text-[15px] font-medium tabular-nums text-[#214347]">
            {view.first + 1}
            {view.visible > 1 && `–${last}`} / {items.length}
          </output>
          <button type="button" className={ARROW} aria-label="Наступний відгук" onClick={() => move(1)}>
            <HomeIcon name="arrow" />
          </button>
        </div>
      )}
      <ul
        ref={railRef}
        className="vezu-focus relative row-start-2 grid snap-x snap-mandatory auto-cols-[100%] grid-flow-col gap-4 overflow-x-auto overscroll-x-contain rounded-[18px] [scrollbar-width:none] min-[651px]:col-span-2 min-[651px]:auto-cols-[calc((100%-16px)/2)] min-[961px]:auto-cols-[calc((100%-32px)/3)] [&::-webkit-scrollbar]:hidden"
        aria-label="Відгуки пасажирів"
        tabIndex={scrollable ? 0 : undefined}
        onScroll={update}
        onKeyDown={scrollable ? onKeyDown : undefined}
      >
        {items.map((review, i) => (
          <li key={review.id} className="min-w-0 snap-start">
            <ReviewCard review={review} index={i} />
          </li>
        ))}
      </ul>
    </>
  )
}

/** Блок на головній: без опублікованих відгуків (і поки вони не завантажені) його немає зовсім. */
export default function PassengerReviews() {
  const { data } = useQuery({
    queryKey: ['transport-reviews', 'home'],
    queryFn: () => transportApi.reviews({ limit: 6 }),
  })
  if (!data?.items.length) return null

  return (
    <section aria-labelledby="passenger-reviews" className="grid grid-cols-[minmax(0,1fr)] items-center gap-2.5 min-[651px]:grid-cols-[minmax(0,1fr)_auto] min-[651px]:gap-3.5">
      <h2 id="passenger-reviews" className="vezu-heading min-[651px]:row-start-1">Відгуки пасажирів</h2>
      <Carousel items={data.items} />
      <Link to="/reviews" className="vezu-btn vezu-btn--outline row-start-4 min-[651px]:col-span-2 min-[651px]:row-start-3 min-[651px]:mt-1.5 min-[651px]:justify-self-center">
        Почитати всі відгуки
        <HomeIcon name="arrow" />
      </Link>
    </section>
  )
}
