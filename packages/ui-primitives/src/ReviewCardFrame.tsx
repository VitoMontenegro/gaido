import { useEffect, useId, useRef, useState, type ReactNode } from 'react'
import { cn } from './cn'

const AVATAR_TONES = ['bg-[#e3f8f5] text-[#06746e]', 'bg-[#e8efff] text-[#3755a1]', 'bg-[#fff0cd] text-[#975207]']
const AVATAR = 'h-9.5 w-9.5 shrink-0 rounded-full min-[651px]:h-11 min-[651px]:w-11'

function Avatar({ src, initials, index }: { src?: string; initials: string; index: number }) {
  const [failed, setFailed] = useState(false)
  if (src && !failed) {
    return <img src={src} alt="" loading="lazy" decoding="async" className={cn(AVATAR, 'object-cover')} onError={() => setFailed(true)} />
  }
  return (
    <span aria-hidden className={cn(AVATAR, 'flex items-center justify-center font-medium', AVATAR_TONES[index % AVATAR_TONES.length])}>
      {initials}
    </span>
  )
}

export function ReviewStars({ rating, className }: { rating: number; className?: string }) {
  return (
    <p className={cn('text-xl leading-none tracking-[3px]', className)}>
      <span aria-hidden className="text-[#ea9d09]">{'★'.repeat(rating)}</span>
      <span aria-hidden className="text-[#d5dcdd]">{'★'.repeat(5 - rating)}</span>
      <span className="sr-only">Оцінка: {rating} з 5</span>
    </p>
  )
}

type Props = {
  rating: number | null | undefined
  body: string
  initials: string
  avatarUrl?: string
  /** Порядковий номер картки: від нього залежить колір ініціалів. */
  index: number
  /** Підпис біля аватара: імʼя та подробиці. */
  children: ReactNode
}

/** Картка відгуку: оцінка, текст (простим текстом, довгий згортається) та автор. */
export default function ReviewCardFrame({ rating, body, initials, avatarUrl, index, children }: Props) {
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
      {rating != null && <ReviewStars rating={rating} className="mb-3.5" />}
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
        <Avatar key={avatarUrl} src={avatarUrl} initials={initials} index={index} />
        <div className="min-w-0 [overflow-wrap:anywhere]">{children}</div>
      </div>
    </article>
  )
}
