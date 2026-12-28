import type { MouseEvent } from 'react'
import { useFavorites } from '@gaido/api-client/hooks/useFavorites'
import { cn } from './cn'

type FavoriteButtonProps = {
  targetType: string
  targetId: number
  variant?: 'icon' | 'button' | 'compact'
  className?: string
  /** Назва запису — додається до підпису іконки, щоб сердечка в списку відрізнялися. */
  name?: string
}

function Heart({ filled }: { filled: boolean }) {
  return (
    <svg viewBox="0 0 24 24" fill={filled ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth={1.5} className="h-4 w-4 sm:h-5 sm:w-5" aria-hidden>
      <path strokeLinecap="round" strokeLinejoin="round" d="M21 8.25c0-2.485-2.099-4.5-4.688-4.5-1.935 0-3.597 1.126-4.312 2.733-.715-1.607-2.377-2.733-4.313-2.733C5.1 3.75 3 5.765 3 8.25c0 7.22 9 12 9 12s9-4.78 9-12Z" />
    </svg>
  )
}

export default function FavoriteButton({
  targetType,
  targetId,
  variant = 'icon',
  className,
  name,
}: FavoriteButtonProps) {
  const { isFavorited, toggle, isPending } = useFavorites()
  if (!targetId) return null

  const favorited = isFavorited(targetType, targetId)
  const stop = (e: MouseEvent) => {
    e.preventDefault()
    e.stopPropagation()
  }

  const onToggle = (e: MouseEvent) => {
    stop(e)
    toggle({ target_type: targetType, target_id: targetId })
  }

  if (variant === 'button') {
    return (
      <button
        type="button"
        className={cn('btn-secondary w-full', className)}
        disabled={isPending}
        aria-pressed={favorited}
        aria-label={favorited ? 'В обраному' : 'В обране'}
        onClick={onToggle}
      >
        {favorited ? 'В обраному' : 'В обране'}
      </button>
    )
  }

  if (variant === 'compact') {
    return (
      <button
        type="button"
        className={cn('btn-secondary shrink-0 px-3 py-2.5 text-sm', className)}
        disabled={isPending}
        aria-pressed={favorited}
        aria-label={favorited ? 'В обраному' : 'В обране'}
        onClick={onToggle}
      >
        {favorited ? '♥' : '♡'}
      </button>
    )
  }

  return (
    <button
      type="button"
      className={cn(
        'inline-flex h-6 w-6 sm:h-9 sm:w-9 items-center justify-center rounded-full bg-white/90 text-ink shadow-sm backdrop-blur-sm transition hover:bg-white',
        favorited && 'text-red-500',
        className,
      )}
      disabled={isPending}
      aria-pressed={favorited}
      aria-label={`${favorited ? 'Прибрати з обраного' : 'Додати в обране'}${name ? `: ${name}` : ''}`}
      onClick={onToggle}
      onPointerDown={stop}
    >
      <Heart filled={favorited} />
    </button>
  )
}
