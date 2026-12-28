import { useEffect, useId, useRef, useState } from 'react'
import { cn } from '@gaido/ui-primitives/cn'
import type { TransportReview } from '@gaido/api-client/api/types/transport'

const AVATAR_TONES = ['bg-[#e3f8f5] text-[#06746e]', 'bg-[#e8efff] text-[#3755a1]', 'bg-[#fff0cd] text-[#975207]']

export default function ReviewCard({ review, index, showDate }: { review: TransportReview; index: number; showDate?: boolean }) {
  const { rating, route, body } = review
  const textId = useId()
  const textRef = useRef<HTMLParagraphElement>(null)
  const [expanded, setExpanded] = useState(false)
  const [clipped, setClipped] = useState(false)

  useEffect(() => {
    const el = textRef.current
    if (!el || expanded) return
    const measure = () => setClipped(el.scrollHeight > el.clientHeight + 1)
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [body, expanded])

  return (
    <article className="flex h-full min-w-0 flex-col rounded-[18px] border border-[#173942]/7 bg-surface p-5 min-[1131px]:p-6">
      {rating != null && (
        <p className="mb-3.5 text-xl leading-none tracking-[3px]">
          <span aria-hidden className="text-[#ea9d09]">{'★'.repeat(rating)}</span>
          <span aria-hidden className="text-[#d5dcdd]">{'★'.repeat(5 - rating)}</span>
          <span className="sr-only">Оцінка: {rating} з 5</span>
        </p>
      )}
      <p
        ref={textRef}
        id={textId}
        className={cn('whitespace-pre-line text-[15px] leading-[1.55] text-[#304146] [overflow-wrap:anywhere] min-[651px]:text-base', !expanded && 'line-clamp-4')}
      >
        {body}
      </p>
      {(clipped || expanded) && (
        <button
          type="button"
          className="vezu-focus inline-flex min-h-11 min-w-11 cursor-pointer items-center self-start rounded-md text-[15px] font-medium text-teal-deep hover:underline"
          aria-expanded={expanded}
          aria-controls={textId}
          onClick={() => setExpanded((v) => !v)}
        >
          {expanded ? 'Згорнути' : 'Читати повністю'}
        </button>
      )}
      <div className="mt-auto flex items-center gap-3 pt-4">
        <span aria-hidden className={cn('flex h-9.5 w-9.5 shrink-0 items-center justify-center rounded-full font-medium min-[651px]:h-11 min-[651px]:w-11', AVATAR_TONES[index % AVATAR_TONES.length])}>
          {review.initials}
        </span>
        <div className="min-w-0 [overflow-wrap:anywhere]">
          <p className="font-medium text-ink">{review.author_name}</p>
          {showDate && (
            <p className="mt-0.5 text-sm text-[#586569]">
              <time dateTime={review.created_at}>{new Date(review.created_at).toLocaleDateString('uk-UA')}</time>
            </p>
          )}
          {route && (
            <p className="mt-0.5 text-sm text-[#586569]">
              {route.from.name} <span aria-hidden>→</span>
              <span className="sr-only"> до </span> {route.to.name}
            </p>
          )}
        </div>
      </div>
    </article>
  )
}
