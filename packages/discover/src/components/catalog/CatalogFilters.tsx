import type { ReactNode } from 'react'
import { CheckIcon, MapIcon, XMarkIcon } from '@heroicons/react/24/outline'
import type { BusinessSort } from '@gaido/api-client/api/types/businesses'
import type { ServiceCategory, ServiceCategoryGroup } from '@gaido/api-client/api/types/discover'
import { cn } from '@gaido/ui-primitives/cn'
import type { CatalogState } from '../../lib/catalogUrl'
import { FOCUS_RING } from './focusRing'

const SORTS: Array<[BusinessSort, string]> = [
  ['recommended', 'Рекомендовані'],
  ['new', 'Нові'],
  ['nearest', 'Поруч зі мною'],
]

const withCount = (name: string, count?: number) => (count === undefined ? name : `${name} (${count})`)

type Props = {
  state: CatalogState
  categories: ServiceCategory[]
  groups: ServiceCategoryGroup[]
  placeName: string
  onChange: (patch: Partial<CatalogState>) => void
  onSort: (sort: BusinessSort) => void
  onOpenMap: () => void
}

function Toggle({ pressed, onClick, children }: { pressed: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(
        'inline-flex min-h-12 items-center gap-1.5 rounded-xl border px-4 text-base transition',
        pressed ? 'border-teal-deep bg-teal-deep text-white' : 'border-border bg-surface text-ink hover:bg-tint',
        FOCUS_RING,
      )}
    >
      {pressed && <CheckIcon className="h-4 w-4" aria-hidden />}
      {children}
    </button>
  )
}

function Chip({ label, onRemove }: { label: string; onRemove: () => void }) {
  return (
    <button
      type="button"
      onClick={onRemove}
      aria-label={`Прибрати: ${label}`}
      className={cn('inline-flex min-h-11 max-w-full items-center gap-1.5 rounded-xl bg-brand-50 px-3 text-sm text-ink transition hover:bg-brand-100', FOCUS_RING)}
    >
      <span className="truncate">{label}</span>
      <XMarkIcon className="h-4 w-4 shrink-0" aria-hidden />
    </button>
  )
}

export default function CatalogFilters({ state, categories, groups, placeName, onChange, onSort, onOpenMap }: Props) {
  // Групи з кількох категорій — окремий пункт над своїми категоріями.
  const sections = groups.filter((g) => g.path === `/${g.slug}`)
  const grouped = new Set(sections.flatMap((g) => g.categories.map((c) => c.slug)))
  const rest = categories.filter((c) => !grouped.has(c.slug))
  const known = categories.some((c) => c.slug === state.category) || sections.some((g) => g.slug === state.category)
  return (
    <div className="space-y-3">
      <div className="grid gap-3 md:grid-cols-2 xl:flex xl:items-end">
        <label className="block space-y-1.5 xl:w-72">
          <span className="block text-sm font-medium text-ink">Категорія</span>
          <select className="input" value={known ? state.category : ''} onChange={(e) => onChange({ category: e.target.value })}>
            <option value="">Усі категорії</option>
            {rest.map((c) => (
              <option key={c.slug} value={c.slug}>{withCount(c.name, c.count)}</option>
            ))}
            {sections.map((g) => (
              <optgroup key={g.slug} label={g.name}>
                <option value={g.slug}>{withCount(`${g.name}: усі`, g.count)}</option>
                {g.categories.map((c) => (
                  <option key={c.slug} value={c.slug}>{withCount(c.name, c.count)}</option>
                ))}
              </optgroup>
            ))}
          </select>
        </label>
        <label className="block space-y-1.5 xl:w-60">
          <span className="block text-sm font-medium text-ink">Сортування</span>
          <select className="input" value={state.sort} onChange={(e) => onSort(e.target.value as BusinessSort)}>
            {SORTS.map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </select>
        </label>
        <div className="flex flex-wrap gap-3 md:col-span-2 xl:flex-1">
          <Toggle pressed={state.verified} onClick={() => onChange({ verified: !state.verified })}>Перевірені</Toggle>
          <Toggle pressed={state.online} onClick={() => onChange({ online: !state.online })}>Онлайн</Toggle>
          <Toggle pressed={state.jobs} onClick={() => onChange({ jobs: !state.jobs })}>Є вакансії</Toggle>
          <button type="button" className={cn('btn-secondary min-h-12 gap-2 px-4 max-sm:w-full sm:ml-auto', FOCUS_RING)} onClick={onOpenMap}>
            <MapIcon className="h-5 w-5" aria-hidden />
            Мапа на весь екран
          </button>
        </div>
      </div>
      {(state.city || state.country || state.q) && (
        <div className="flex flex-wrap gap-2">
          {(state.city || state.country) && <Chip label={placeName} onRemove={() => onChange({ city: '', country: '' })} />}
          {state.q && <Chip label={`«${state.q}»`} onRemove={() => onChange({ q: '' })} />}
        </div>
      )}
    </div>
  )
}
