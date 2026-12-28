import type { TransportDepartureDetails, TransportDepartureScope } from '@gaido/api-client/api/types/transport'
import { formatDay } from '../lib/tripFormat'

const SCOPES: { id: TransportDepartureScope; name: string }[] = [
  { id: 'this', name: 'Лише цей виїзд' },
  { id: 'following', name: 'Цей і наступні виїзди' },
]

export const isOpen = (d: TransportDepartureDetails) => d.status === 'scheduled' && !d.departed

/** Виїзди, яких стосується дія. */
export const affectedBy = (departure: TransportDepartureDetails, all: TransportDepartureDetails[], scope: TransportDepartureScope) =>
  scope === 'this' ? [departure] : all.filter((d) => isOpen(d) && d.depart_on >= departure.depart_on)

export const countBookings = (items: TransportDepartureDetails[]) => items.reduce((n, d) => n + d.bookings, 0)

export default function ScopeChoice({ departure, all, scope, onChange }: {
  departure: TransportDepartureDetails
  all: TransportDepartureDetails[]
  scope: TransportDepartureScope
  onChange: (scope: TransportDepartureScope) => void
}) {
  const affected = affectedBy(departure, all, scope)
  const bookings = countBookings(affected)
  return (
    <div className="space-y-3 text-sm">
      <fieldset>
        <legend className="mb-2 font-medium">Яких виїздів стосується</legend>
        <div className="flex flex-wrap gap-2">
          {SCOPES.map((s) => (
            <label key={s.id} className={`flex min-h-11 cursor-pointer items-center gap-2 rounded-xl border bg-white px-4 ${scope === s.id ? 'border-teal-deep' : 'border-border'}`}>
              <input type="radio" name={`scope-${departure.id}`} className="accent-teal-deep" checked={scope === s.id} onChange={() => onChange(s.id)} />
              {s.name}
            </label>
          ))}
        </div>
      </fieldset>
      <p aria-live="polite" className="max-h-40 overflow-y-auto">
        Дати ({affected.length}): {affected.map((d) => formatDay(d.depart_on)).join(', ')}. {bookings ? `Активних бронювань: ${bookings}.` : 'Активних бронювань немає.'}
      </p>
    </div>
  )
}
