import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import GeoCityPicker from '@gaido/ui-primitives/GeoCityPicker'
import type { StopForm } from '../../lib/rideEditor'
import { addDays, formatDay } from '../../lib/tripFormat'
import { FieldError, invalid } from './fields'

const MAX_DAY = 30

function DaySelect({ value, base, label, onChange }: { value: number; base?: string; label: string; onChange: (day: number) => void }) {
  return (
    <select className="input" aria-label={label} value={value} onChange={(e) => onChange(Number(e.target.value))}>
      {Array.from({ length: MAX_DAY + 1 }, (_, day) => (
        <option key={day} value={day}>
          {base ? formatDay(addDays(base, day)) : day ? `+${day} дн.` : 'День виїзду'}
        </option>
      ))}
    </select>
  )
}

/** Заголовки таблиці зупинок для широкого екрана. */
export const StopsHeader = () => (
  <div
    aria-hidden
    className="hidden gap-3 rounded-xl bg-teal/15 px-3 py-3 text-center text-sm font-semibold xl:grid xl:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_9.5rem_7.5rem_4.5rem_4.5rem]"
  >
    <span>Місто</span><span>Місце</span><span>Дата</span><span>Час</span><span>Посадка</span><span>Висадка</span>
  </div>
)

type Props = {
  stop: StopForm
  index: number
  count: number
  /** Перша дата виїзду: від неї рахуються дні зупинок. */
  base?: string
  errors: Record<string, string>
  onChange: (patch: Partial<StopForm>) => void
  /** Без цих дій місто й порядок зупинки не змінюються. */
  onMove?: (shift: number) => void
  onRemove?: () => void
}

export default function StopRow({ stop, index, count, base, errors, onChange, onMove, onRemove }: Props) {
  const qc = useQueryClient()
  const [choosing, setChoosing] = useState(false)
  const first = index === 0
  const last = index === count - 1
  const name = `Зупинка ${index + 1}`
  const field = (f: string) => `stops.${index + 1}.${f}`
  const picker = Boolean(onMove) && (choosing || !stop.city_id)

  const chooseCity = async (id: number) => {
    if (!id) {
      onChange({ city_id: 0 })
      return
    }
    // Інше місто — нова зупинка: id і ціни старої до неї не стосуються.
    const identity = stop.keyCity && stop.keyCity !== id ? { id: undefined, key: `new${stop.uid}-${id}` } : {}
    onChange({ city_id: id, keyCity: id, city_name: '', timezone: '', ...identity })
    setChoosing(false)
    const city = await qc.fetchQuery({ queryKey: ['city-by-id', id], queryFn: () => catalogApi.cityById(id) })
    onChange({ city_name: city.name, timezone: city.timezone ?? '' })
  }

  const check = 'flex min-h-11 items-center gap-2 text-sm xl:justify-center'
  const small = 'min-h-11 min-w-11 rounded-lg border border-border px-2 text-sm disabled:opacity-40'
  const label = 'text-sm font-medium xl:sr-only'

  return (
    <li className="space-y-3 rounded-2xl border border-border p-3" aria-label={name}>
      <p className="font-medium xl:hidden">{name}</p>
      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_9.5rem_7.5rem_4.5rem_4.5rem] xl:items-start">
        <div className="space-y-1">
          <span className={label}>Місто *</span>
          <button
            type="button"
            className="input min-h-[50px] truncate text-left"
            aria-expanded={picker}
            aria-label={`${name}: ${stop.city_name || 'місто не обрано'}`}
            disabled={!onMove}
            onClick={() => setChoosing((v) => !v)}
            {...invalid(errors, field('city'))}
          >
            {stop.city_id ? stop.city_name || '…' : 'Оберіть місто'}
          </button>
          <FieldError errors={errors} field={field('city')} />
        </div>
        <label className="block space-y-1">
          <span className={label}>Місце (вокзал або точна адреса) *</span>
          <input
            className="input"
            maxLength={255}
            placeholder="Вокзал або адреса"
            value={stop.place}
            onChange={(e) => onChange({ place: e.target.value })}
            {...invalid(errors, field('place'))}
          />
          <FieldError errors={errors} field={field('place')} />
        </label>
        <div className="space-y-1">
          <span className={label}>{first ? 'Дата відправлення' : last ? 'Дата прибуття' : 'Дата'} *</span>
          {first ? (
            <p className="input min-h-[50px] bg-sand-50">{base ? formatDay(base) : 'День виїзду'}</p>
          ) : (
            <DaySelect label={`${name}: дата`} value={stop.day} base={base} onChange={(day) => onChange({ day })} />
          )}
        </div>
        <label className="block space-y-1">
          <span className={label}>{first ? 'Час відправлення' : last ? 'Час прибуття' : 'Час'} *</span>
          <input className="input" type="time" value={stop.time} onChange={(e) => onChange({ time: e.target.value })} {...invalid(errors, field('time'))} />
        </label>
        <label className={check}>
          <input
            type="checkbox"
            className="h-5 w-5 accent-teal-deep"
            checked={first || (!last && stop.boarding)}
            disabled={first || last}
            onChange={(e) => onChange({ boarding: e.target.checked })}
          />
          <span className="xl:sr-only">Посадка</span>
        </label>
        <label className={check}>
          <input
            type="checkbox"
            className="h-5 w-5 accent-teal-deep"
            checked={last || (!first && stop.alighting)}
            disabled={first || last}
            onChange={(e) => onChange({ alighting: e.target.checked })}
          />
          <span className="xl:sr-only">Висадка</span>
        </label>
      </div>
      <FieldError errors={errors} field={field('time')} />

      {picker && <GeoCityPicker label={`${name}: країна та місто`} value={stop.city_id} onChange={(id) => void chooseCity(id)} />}

      <details className="text-sm" open={Boolean(errors[field('transfer_note')]) || undefined}>
        <summary className="min-h-11 cursor-pointer py-3 text-brand-700">
          Додатково: платформа, стоянка, пересадка
          {!first && !last && !stop.boarding && !stop.alighting && <span className="text-muted"> · технічна зупинка</span>}
        </summary>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="block space-y-1 sm:col-span-2">
            <span>Платформа, орієнтир</span>
            <input className="input" maxLength={500} value={stop.place_details} onChange={(e) => onChange({ place_details: e.target.value })} />
          </label>
          <label className="flex min-h-11 items-center gap-2 sm:col-span-2">
            <input type="checkbox" className="h-5 w-5 accent-teal-deep" checked={stop.approx} onChange={(e) => onChange({ approx: e.target.checked })} />
            Час орієнтовний (пасажир побачить знак ≈)
          </label>
          {!first && !last && (
            <>
              <div className="space-y-1">
                <span>Якщо є стоянка — дата відправлення</span>
                <DaySelect label={`${name}: дата відправлення`} value={stop.departDay} base={base} onChange={(departDay) => onChange({ departDay })} />
              </div>
              <label className="block space-y-1">
                <span>Час відправлення після стоянки</span>
                <input
                  className="input"
                  type="time"
                  value={stop.departTime}
                  onChange={(e) => onChange({ departTime: e.target.value, ...(stop.departTime ? {} : { departDay: Math.max(stop.departDay, stop.day) }) })}
                />
              </label>
              <label className="flex min-h-11 items-center gap-2 sm:col-span-2">
                <input type="checkbox" className="h-5 w-5 accent-teal-deep" checked={stop.transfer} onChange={(e) => onChange({ transfer: e.target.checked })} />
                Пересадка: пасажири змінюють транспорт
              </label>
            </>
          )}
          {stop.transfer && (
            <label className="block space-y-1 sm:col-span-2">
              <span>Пояснення пересадки *</span>
              <input
                className="input"
                maxLength={500}
                value={stop.transferNote}
                onChange={(e) => onChange({ transferNote: e.target.value })}
                {...invalid(errors, field('transfer_note'))}
              />
              <FieldError errors={errors} field={field('transfer_note')} />
            </label>
          )}
        </div>
      </details>

      {onMove && <div className="flex flex-wrap gap-2">
        <button type="button" className={small} disabled={first} onClick={() => onMove(-1)} aria-label={`${name}: вище`}>↑</button>
        <button type="button" className={small} disabled={last} onClick={() => onMove(1)} aria-label={`${name}: нижче`}>↓</button>
        {count > 2 && onRemove && (
          <button type="button" className={small} onClick={onRemove} aria-label={`${name}: видалити`}>Видалити</button>
        )}
      </div>}
    </li>
  )
}
