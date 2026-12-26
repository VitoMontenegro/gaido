import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { ServiceCategory } from '@gaido/api-client/api/types/discover'
import { cn } from '@gaido/ui-primitives/cn'
import { plural } from '../../lib/plural'
import { FOCUS_RING } from './focusRing'

const VISIBLE_MOBILE = 8
const VISIBLE_DESKTOP = 12

type Props = {
  categories: ServiceCategory[]
  loading: boolean
  hrefFor: (slug: string) => string
}

export default function CategoryGrid({ categories, loading, hrefFor }: Props) {
  const [expanded, setExpanded] = useState(false)
  if (!loading && categories.length === 0) return null

  return (
    <section aria-labelledby="catalog-categories">
      <h2 id="catalog-categories" className="section-title-sm mb-4">Категорії</h2>
      <ul className="grid grid-cols-2 gap-2.5 md:grid-cols-3 md:gap-3 xl:grid-cols-4">
        {loading
          ? Array.from({ length: VISIBLE_MOBILE }, (_, i) => (
              <li key={i} className="h-24 animate-pulse rounded-3xl bg-sand-100 md:h-18" aria-hidden />
            ))
          : categories.map((c, i) => (
              <li
                key={c.slug}
                className={cn(!expanded && i >= VISIBLE_DESKTOP && 'hidden', !expanded && i >= VISIBLE_MOBILE && i < VISIBLE_DESKTOP && 'hidden md:block')}
              >
                <Link
                  to={hrefFor(c.slug)}
                  className={cn(
                    'flex h-full min-h-18 flex-col gap-2 rounded-3xl border border-divider bg-surface p-3.5 text-ink no-underline shadow-[0_2px_10px_rgba(0,0,0,0.04)] transition hover:-translate-y-0.5 hover:shadow-[0_12px_32px_rgba(0,0,0,0.08)] md:flex-row md:items-center md:gap-3 md:px-4',
                    FOCUS_RING,
                  )}
                >
                  <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-brand-50 text-xl" aria-hidden>
                    {c.icon || '📌'}
                  </span>
                  <span className="min-w-0 flex-1 text-sm font-medium leading-snug md:text-base">{c.name}</span>
                  {c.count !== undefined && (
                    <span className="text-sm text-muted">
                      {c.count}
                      <span className="sr-only"> {plural(c.count, 'бізнес', 'бізнеси', 'бізнесів')}</span>
                    </span>
                  )}
                </Link>
              </li>
            ))}
      </ul>
      {!loading && categories.length > VISIBLE_MOBILE && (
        <button
          type="button"
          className={cn('btn-secondary mt-4 w-full sm:w-auto', FOCUS_RING, categories.length <= VISIBLE_DESKTOP && 'md:hidden')}
          aria-expanded={expanded}
          onClick={() => setExpanded((v) => !v)}
        >
          {expanded ? 'Згорнути категорії' : `Усі категорії (${categories.length})`}
        </button>
      )}
    </section>
  )
}
