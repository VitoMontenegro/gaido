import { useId, useMemo, useState, type KeyboardEvent } from 'react'
import { useQueries, useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { discoverApi } from '@gaido/api-client/api/discover'
import type { City } from '@gaido/api-client/api/types/catalog'

const SHOWN = 50
const STALE = 300_000

type Option = City & { hint: string }

/** Міста довідника; для однакових назв — підказка з регіоном і країною. */
function useCityOptions(): { options: Option[]; isLoading: boolean } {
  const cities = useQuery({ queryKey: ['all-cities'], queryFn: () => catalogApi.cities(), staleTime: STALE })
  const countries = useQuery({ queryKey: ['countries'], queryFn: () => catalogApi.countries(), staleTime: STALE })

  const items = useMemo(() => (cities.data?.items ?? []) as Array<City & { region_id?: number }>, [cities.data])
  const duplicates = useMemo(() => {
    const count = new Map<string, number>()
    for (const c of items) count.set(c.name, (count.get(c.name) ?? 0) + 1)
    return new Set(items.filter((c) => count.get(c.name)! > 1).map((c) => c.id))
  }, [items])

  const countryById = new Map((countries.data?.items ?? []).map((c) => [c.id, c]))
  // Регіони потрібні лише для країн, де є міста з однаковими назвами.
  const slugs = [...new Set(items.filter((c) => duplicates.has(c.id) && c.region_id).map((c) => countryById.get(c.country_id!)?.slug))]
    .filter((slug): slug is string => Boolean(slug))
  const regions = useQueries({
    queries: slugs.map((slug) => ({ queryKey: ['regions', slug], queryFn: () => discoverApi.regions(slug), staleTime: STALE })),
  })
  const regionById = new Map(regions.flatMap((r) => r.data?.items ?? []).map((r) => [r.id, r.name]))

  const options = items.map((c) => ({
    ...c,
    hint: duplicates.has(c.id)
      ? [regionById.get(c.region_id ?? 0), countryById.get(c.country_id!)?.name].filter(Boolean).join(', ')
      : '',
  }))
  return { options, isLoading: cities.isPending }
}

const label = (c: Option) => (c.hint ? `${c.name} (${c.hint})` : c.name)

type Props = {
  id: string
  label: string
  value?: number
  onChange: (cityId: number | undefined) => void
  error?: string
}

/** Пошук міста за довідником: значення — ID міста, а не введений текст. */
export default function CityCombobox({ id, label: fieldLabel, value, onChange, error }: Props) {
  const listId = useId()
  const { options, isLoading } = useCityOptions()
  const [query, setQuery] = useState<string | null>(null) // null — поле не редагують
  const [active, setActive] = useState(0)
  const selected = options.find((c) => c.id === value)
  const open = query !== null

  const q = (query ?? '').trim().toLocaleLowerCase('uk-UA')
  const starts = options.filter((c) => c.name.toLocaleLowerCase('uk-UA').startsWith(q) || c.slug.startsWith(q))
  const contains = options.filter((c) => !starts.includes(c) && (c.name.toLocaleLowerCase('uk-UA').includes(q) || c.slug.includes(q)))
  const matches = [...starts, ...contains].slice(0, SHOWN)

  const choose = (city: Option) => {
    onChange(city.id)
    setQuery(null)
  }

  const close = () => {
    if (query === null) return
    // Точна назва без вибору зі списку теж рахується, порожнє поле очищає місто.
    const exact = options.filter((c) => c.name.toLocaleLowerCase('uk-UA') === q)
    if (!q) onChange(undefined)
    else if (exact.length === 1) onChange(exact[0].id)
    setQuery(null)
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (!open) {
        setQuery('')
        setActive(0)
        return
      }
      const step = e.key === 'ArrowDown' ? 1 : -1
      const next = (active + step + matches.length) % Math.max(matches.length, 1)
      setActive(next)
      document.getElementById(`${listId}-${next}`)?.scrollIntoView({ block: 'nearest' })
    } else if (e.key === 'Enter' && open) {
      e.preventDefault()
      if (matches[active]) choose(matches[active])
    } else if (e.key === 'Escape' && open) {
      e.preventDefault()
      setQuery(null)
    }
  }

  return (
    <div className="relative min-w-0">
      <label htmlFor={id} className="mb-2 block text-base font-semibold text-ink">
        {fieldLabel}
      </label>
      <input
        id={id}
        className={`input vezu-focus min-h-13 ${error ? 'border-red-600' : ''}`}
        role="combobox"
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={open && matches[active] ? `${listId}-${active}` : undefined}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? `${id}-error` : undefined}
        autoComplete="off"
        placeholder="Почніть вводити місто"
        value={query ?? (selected ? label(selected) : '')}
        onFocus={(e) => e.target.select()}
        onClick={() => {
          if (!open) {
            setQuery('')
            setActive(0)
          }
        }}
        onChange={(e) => {
          setQuery(e.target.value)
          setActive(0)
        }}
        onKeyDown={onKeyDown}
        onBlur={close}
      />
      <ul
        id={listId}
        role="listbox"
        aria-label={fieldLabel}
        hidden={!open}
        className="absolute inset-x-0 top-full z-30 mt-1 max-h-72 overflow-y-auto rounded-xl border border-border bg-surface py-1 shadow-[0_12px_40px_rgba(15,26,40,0.16)]"
      >
        {open &&
          matches.map((city, i) => (
            <li
              key={city.id}
              id={`${listId}-${i}`}
              role="option"
              aria-selected={i === active}
              className={`min-h-11 cursor-pointer px-4 py-2.5 [overflow-wrap:anywhere] ${i === active ? 'bg-[#e1f7f4]' : ''}`}
              // preventDefault — щоб поле не втратило фокус раніше за вибір.
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => choose(city)}
            >
              {city.name}
              {city.hint && <span className="ml-2 text-sm text-muted">{city.hint}</span>}
            </li>
          ))}
        {open && !matches.length && (
          <li className="px-4 py-2.5 text-sm text-muted" role="presentation">
            {isLoading ? 'Завантаження…' : 'Місто не знайдено'}
          </li>
        )}
      </ul>
      {error && (
        <p id={`${id}-error`} className="mt-1 text-sm text-red-700">
          {error}
        </p>
      )}
    </div>
  )
}
