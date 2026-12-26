import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import type { City, Country } from '@gaido/api-client/api/types/catalog'

const POPULAR_COUNTRY_SLUGS = ['de', 'pl', 'czechia', 'ua', 'at', 'lt', 'lv', 'ee', 'hu', 'ro']

type Props = {
  /** Slug обраного міста; порожньо — усі міста. */
  value: string
  /** null — зняти вибір міста. */
  onChange: (city: City | null) => void
}

/** Вибір країни й міста. Сама країна каталог не фільтрує — вона лише відкриває список міст. */
export default function LocationPicker({ value, onChange }: Props) {
  const [country, setCountry] = useState('')

  const { data: countries } = useQuery({ queryKey: ['countries'], queryFn: () => catalogApi.countries() })
  const { data: city } = useQuery({
    queryKey: ['city', value],
    queryFn: () => catalogApi.city(value),
    enabled: Boolean(value),
    retry: false,
    staleTime: Infinity,
  })
  const { data: cities, isError: citiesError } = useQuery({
    queryKey: ['cities', country],
    queryFn: () => catalogApi.citiesByCountry(country),
    enabled: Boolean(country),
  })

  useEffect(() => {
    if (city?.country_slug) setCountry(city.country_slug)
  }, [city?.country_slug])

  const [popular, other] = useMemo(() => {
    const items = countries?.items ?? []
    const top = POPULAR_COUNTRY_SLUGS.map((slug) => items.find((c) => c.slug === slug)).filter((c): c is Country => Boolean(c))
    return [top, items.filter((c) => !POPULAR_COUNTRY_SLUGS.includes(c.slug))]
  }, [countries])

  const cityItems = cities?.items ?? []

  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <label className="block space-y-1.5">
        <span className="block text-sm font-medium text-ink">Країна</span>
        <select
          className="input"
          value={country}
          onChange={(e) => {
            setCountry(e.target.value)
            if (value) onChange(null)
          }}
        >
          <option value="">Усі країни</option>
          <optgroup label="Популярні">
            {popular.map((c) => (
              <option key={c.slug} value={c.slug}>{c.name}</option>
            ))}
          </optgroup>
          {other.length > 0 && (
            <optgroup label="Інші країни">
              {other.map((c) => (
                <option key={c.slug} value={c.slug}>{c.name}</option>
              ))}
            </optgroup>
          )}
        </select>
      </label>

      <label className="block space-y-1.5">
        <span className="block text-sm font-medium text-ink">Місто</span>
        <select
          className="input disabled:cursor-not-allowed disabled:bg-sand-50 disabled:text-muted"
          value={cityItems.some((c) => c.slug === value) ? value : ''}
          disabled={!country}
          onChange={(e) => onChange(cityItems.find((c) => c.slug === e.target.value) ?? null)}
        >
          <option value="">{country ? 'Усі міста' : 'Спочатку оберіть країну'}</option>
          {cityItems.map((c) => (
            <option key={c.slug} value={c.slug}>{c.name}</option>
          ))}
        </select>
        {citiesError && <span className="block text-sm text-red-700">Не вдалося завантажити міста.</span>}
      </label>
    </div>
  )
}
