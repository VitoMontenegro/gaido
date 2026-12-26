import { useEffect, useState } from 'react'
import { MagnifyingGlassIcon, MapPinIcon } from '@heroicons/react/24/outline'
import type { City } from '@gaido/api-client/api/types/catalog'
import { cn } from '@gaido/ui-primitives/cn'
import LocationPicker from '../location/LocationPicker'
import { SEARCH_MAX_LENGTH } from '../../lib/catalogUrl'
import { FOCUS_RING } from './focusRing'

type Props = {
  q: string
  city: string
  /** Місто, яке людина обирала раніше. Лише пропонуємо, самі не застосовуємо. */
  suggestedCity?: { slug: string; name: string }
  locating: boolean
  onSearch: (q: string) => void
  onCity: (city: City | null) => void
  onSuggestedCity: (slug: string) => void
  onNearMe: () => void
}

export default function CatalogSearch({ q, city, suggestedCity, locating, onSearch, onCity, onSuggestedCity, onNearMe }: Props) {
  const [text, setText] = useState(q)
  useEffect(() => setText(q), [q])

  return (
    <form
      role="search"
      className="space-y-3"
      onSubmit={(e) => {
        e.preventDefault()
        onSearch(text)
      }}
    >
      <LocationPicker value={city} onChange={onCity} />
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <label className="block min-w-0 flex-1 space-y-1.5">
          <span className="block text-sm font-medium text-ink">Що ви шукаєте?</span>
          <input
            type="search"
            name="q"
            className="input"
            placeholder="Наприклад, стоматолог"
            maxLength={SEARCH_MAX_LENGTH}
            enterKeyHint="search"
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
        </label>
        <div className="flex gap-3">
          <button type="submit" className={cn('btn-primary min-h-12 flex-1 gap-2 px-5', FOCUS_RING)}>
            <MagnifyingGlassIcon className="h-5 w-5" aria-hidden />
            Знайти
          </button>
          <button type="button" className={cn('btn-secondary min-h-12 flex-1 gap-2 whitespace-nowrap', FOCUS_RING)} disabled={locating} onClick={onNearMe}>
            <MapPinIcon className="h-5 w-5" aria-hidden />
            {locating ? 'Визначаємо…' : 'Поруч зі мною'}
          </button>
        </div>
      </div>
      {suggestedCity && !city && (
        <p className="text-sm text-muted">
          Раніше ви обирали:{' '}
          <button type="button" className={cn('link-accent rounded text-sm', FOCUS_RING)} onClick={() => onSuggestedCity(suggestedCity.slug)}>
            {suggestedCity.name}
          </button>
        </p>
      )}
    </form>
  )
}
