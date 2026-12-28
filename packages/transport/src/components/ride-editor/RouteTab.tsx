import { useState } from 'react'
import type { CarrierVehicle } from '@gaido/api-client/api/types/carrier'
import { newStop, type RideForm, type StopForm } from '../../lib/rideEditor'
import { weekdayName } from '../../lib/departureDates'
import { formatDay } from '../../lib/tripFormat'
import DepartureCalendar from '../DepartureCalendar'
import { errorId, FieldError, invalid } from './fields'
import StopRow, { StopsHeader } from './StopRow'
import TermsFields from './TermsFields'

type Props = {
  form: RideForm
  vehicles: CarrierVehicle[]
  /** Дати збережених виїздів. */
  createdDates: string[]
  today: string
  errors: Record<string, string>
  update: (change: (form: RideForm) => RideForm) => void
}

export default function RouteTab({ form, vehicles, createdDates, today, errors, update }: Props) {
  const [calendar, setCalendar] = useState(false)
  const created = new Set(createdDates)
  const removed = createdDates.filter((d) => !form.dates.includes(d))
  const set = (patch: Partial<RideForm>) => update((f) => ({ ...f, ...patch }))
  const setStops = (change: (stops: StopForm[]) => StopForm[]) => update((f) => ({ ...f, stops: change(f.stops) }))

  return (
    <div className="space-y-6">
      <TermsFields form={form} vehicles={vehicles} errors={errors} update={update} />

      <section className="space-y-3">
        <h2 className="text-lg font-semibold">Дати виїзду</h2>
        <p className="text-sm text-muted">Дата відправлення з першого міста. Маршрут, час і тарифи однакові для всіх дат, крім виїздів з окремими умовами: їх змінюють у «Керувати датами».</p>
        <button
          type="button"
          className="input flex min-h-[50px] items-center justify-between gap-3 text-left"
          aria-expanded={calendar}
          onClick={() => setCalendar((v) => !v)}
          {...invalid(errors, 'departures')}
        >
          <span>{form.dates.length ? `Обрано дат: ${form.dates.length}` : 'Оберіть дати'}</span>
          <svg aria-hidden viewBox="0 0 24 24" className="h-5 w-5 shrink-0 fill-none stroke-current" strokeWidth="2">
            <path d="M4 6h16v14H4zM4 10h16M8 3v5M16 3v5" />
          </svg>
        </button>
        {calendar && (
          <DepartureCalendar
            value={form.dates}
            existing={createdDates}
            today={today}
            onApply={(dates) => { set({ dates }); setCalendar(false) }}
            onClose={() => setCalendar(false)}
          />
        )}
        <FieldError errors={errors} field="departures" />
        {form.dates.length > 0 && (
          <ul className="flex max-h-60 flex-wrap gap-2 overflow-y-auto">
            {form.dates.map((d) => (
              <li key={d} className={`flex min-h-11 items-center gap-2 rounded-xl px-3 text-sm ${created.has(d) ? 'bg-sand-100' : 'bg-teal/15'}`}>
                {weekdayName(d)}, {formatDay(d)}
                <span className="text-xs text-muted">{created.has(d) ? 'уже створено' : 'новий'}</span>
              </li>
            ))}
          </ul>
        )}
        {form.dates.length > 0 && <p className="text-sm">Нових виїздів: {form.dates.filter((d) => !created.has(d)).length}</p>}
        {removed.length > 0 && <p role="status" className="text-sm text-amber-800">Після збереження зникнуть виїзди: {removed.map(formatDay).join(', ')}</p>}
      </section>

      <section className="space-y-3">
        <h2 className="text-lg font-semibold">Зупинки маршруту</h2>
        <StopsHeader />
        <ol className="space-y-3">
          {form.stops.map((stop, i) => (
            <StopRow
              key={stop.uid}
              stop={stop}
              index={i}
              count={form.stops.length}
              base={form.dates[0]}
              errors={errors}
              onChange={(patch) => setStops((stops) => stops.map((s) => (s.uid === stop.uid ? { ...s, ...patch } : s)))}
              onMove={(shift) =>
                setStops((stops) => {
                  const next = [...stops]
                  ;[next[i], next[i + shift]] = [next[i + shift], next[i]]
                  return next
                })
              }
              onRemove={() => setStops((stops) => stops.filter((s) => s.uid !== stop.uid))}
            />
          ))}
        </ol>
        {errors.stops && <p id={errorId('stops')} className="text-sm text-red-700">{errors.stops}</p>}
        <button
          type="button"
          className="min-h-11 font-semibold text-teal-deep hover:underline"
          onClick={() => setStops((stops) => [...stops.slice(0, -1), { ...newStop(), day: stops.at(-2)?.day ?? 0 }, ...stops.slice(-1)])}
        >
          + Додати зупинку
        </button>
        <p className="text-sm text-muted">Час вказуйте місцевий для кожного міста. Щоб заборонити посадку чи висадку, зніміть позначку на зупинці.</p>
      </section>
      <p className="rounded-xl bg-teal/15 p-4 text-sm">ⓘ Без тарифу для ділянки пасажир побачить «Уточнити ціну у перевізника»</p>
    </div>
  )
}
