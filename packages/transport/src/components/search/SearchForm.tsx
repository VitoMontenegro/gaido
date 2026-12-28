import type { FormEvent } from 'react'
import { kyivToday, addDays } from '../../lib/tripFormat'
import { PASSENGERS_MAX, type SearchErrors, type SearchState } from '../../lib/searchParams'
import CityCombobox from './CityCombobox'

type Props = {
  value: SearchState
  errors: SearchErrors
  onChange: (patch: Partial<SearchState>) => void
  onSubmit: () => void
}

function FieldError({ id, text }: { id: string; text?: string }) {
  if (!text) return null
  return (
    <p id={id} className="mt-1 text-sm text-red-700">
      {text}
    </p>
  )
}

export default function SearchForm({ value, errors, onChange, onSubmit }: Props) {
  const submit = (e: FormEvent) => {
    e.preventDefault()
    onSubmit()
  }

  return (
    <form
      onSubmit={submit}
      noValidate
      role="search"
      aria-label="Пошук рейсів"
      className="grid gap-4 rounded-3xl bg-surface p-4 shadow-[0_6px_28px_rgba(21,61,71,0.08)] sm:p-6 md:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] lg:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)_minmax(0,11rem)_7rem_auto] lg:items-start"
    >
      <CityCombobox id="search-from" label="Звідки" value={value.from} onChange={(from) => onChange({ from })} error={errors.from_city_id} />
      <button
        type="button"
        className="vezu-focus grid h-11 w-13 place-items-center justify-self-center rounded-xl bg-[#d8f6ee] text-xl text-ink transition hover:bg-[#c5efe4] md:mt-8 md:h-13"
        aria-label="Поміняти міста місцями"
        onClick={() => onChange({ from: value.to, to: value.from })}
      >
        ⇄
      </button>
      <CityCombobox id="search-to" label="Куди" value={value.to} onChange={(to) => onChange({ to })} error={errors.to_city_id} />

      <div className="grid gap-4 min-[400px]:grid-cols-[minmax(0,1fr)_7rem] md:col-span-3 lg:contents">
        <div className="min-w-0">
          <label htmlFor="search-date" className="mb-2 block text-base font-semibold text-ink">
            Дата
          </label>
          <input
            id="search-date"
            type="date"
            className={`input vezu-focus min-h-13 min-w-0 ${errors.date ? 'border-red-600' : ''}`}
            min={addDays(kyivToday(), -1)}
            value={value.date}
            aria-invalid={Boolean(errors.date)}
            aria-describedby={errors.date ? 'search-date-error' : undefined}
            onChange={(e) => onChange({ date: e.target.value })}
          />
          <FieldError id="search-date-error" text={errors.date} />
        </div>
        <div>
          <label htmlFor="search-passengers" className="mb-2 block text-base font-semibold text-ink">
            Пасажири
          </label>
          <input
            id="search-passengers"
            type="number"
            inputMode="numeric"
            min={1}
            max={PASSENGERS_MAX}
            step={1}
            className={`input vezu-focus min-h-13 ${errors.passengers ? 'border-red-600' : ''}`}
            value={value.passengers || ''}
            aria-invalid={Boolean(errors.passengers)}
            aria-describedby={errors.passengers ? 'search-passengers-error' : undefined}
            onChange={(e) => onChange({ passengers: Number(e.target.value) })}
          />
          <FieldError id="search-passengers-error" text={errors.passengers} />
        </div>
      </div>

      <button type="submit" className="vezu-btn vezu-focus vezu-btn--primary w-full md:col-span-3 lg:col-span-1 lg:mt-8 lg:w-auto lg:px-10">
        Знайти
      </button>
    </form>
  )
}
