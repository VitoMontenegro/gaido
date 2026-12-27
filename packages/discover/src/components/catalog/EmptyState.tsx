import { Link } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from './focusRing'

type Props = {
  /** Порожньо через пошук або фільтри, а не тому, що бізнесів немає. */
  filtered: boolean
  onReset?: () => void
  /** Інші розділи підставляють свій текст і дію. */
  title?: string
  action?: { to: string; label: string }
}

export default function EmptyState({
  filtered,
  onReset,
  title = filtered ? 'За цими умовами нічого не знайдено' : 'Поки що тут немає закладів — додайте перший',
  action = { to: '/account/provider', label: 'Додати бізнес' },
}: Props) {
  return (
    <div className="rounded-[28px] border border-divider bg-surface px-5 py-12 text-center">
      <p className="text-4xl" aria-hidden>{filtered ? '🔎' : '🌻'}</p>
      <p className="mx-auto mt-3 max-w-md text-lg font-medium text-ink">
        {title}
      </p>
      <div className="mt-6 flex flex-wrap justify-center gap-3">
        {onReset && (
          <button type="button" className={cn('btn-secondary px-5', FOCUS_RING)} onClick={onReset}>
            Скинути фільтри
          </button>
        )}
        <Link to={action.to} className={cn('btn-primary px-5', FOCUS_RING)}>
          {action.label}
        </Link>
      </div>
    </div>
  )
}
