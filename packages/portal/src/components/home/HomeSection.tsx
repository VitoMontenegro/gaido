import type { ReactNode } from 'react'
import type { HomeBackground } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'

export const HOME_FEED_TITLE = 'section-title min-w-0 text-[clamp(18px,5.4vw,28px)] [overflow-wrap:anywhere]'

/** До трьох записів ряд заповнюється повністю, без порожніх місць. */
export function homeRowColumns(count: number): string {
  return count === 1 ? 'md:grid-cols-1' : count === 2 ? 'md:grid-cols-2' : 'md:grid-cols-3'
}

type Props = {
  id?: string
  title: string
  background: HomeBackground
  action?: ReactNode
  busy?: boolean
  children: ReactNode
}

/** Смуга з записами каталогу: заголовок, посилання «Усі» й картки. */
export default function HomeSection({ id, title, background, action, busy, children }: Props) {
  return (
    <section id={id} aria-busy={busy || undefined} className={cn('home-anchor py-5 lg:py-7', HOME_BACKGROUND[background])}>
      <div className="container-site">
        <div className="mb-4 flex items-center justify-between gap-3 lg:mb-5">
          <h2 className={HOME_FEED_TITLE}>{title}</h2>
          {action}
        </div>
        {children}
      </div>
    </section>
  )
}

/** Місце під картки, поки стрічка вантажиться: висоти як у готових. */
export function HomeCardsSkeleton({ count, className }: { count: number; className: string }) {
  return (
    <div className={cn('grid gap-3 md:gap-6', homeRowColumns(count))} role="status" aria-label="Завантаження">
      {Array.from({ length: count }, (_, i) => (
        <div key={i} className={cn('card-flat animate-pulse', className)} />
      ))}
    </div>
  )
}
