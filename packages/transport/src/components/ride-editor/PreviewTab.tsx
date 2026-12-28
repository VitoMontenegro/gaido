import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { CarrierAccount } from '@gaido/api-client/api/types/carrier'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { carrierTypeNames, contactNames, formatExperience, vehicleTypeNames } from '../../lib/carrierLabels'
import { allowedPairs, buildTrip, pairLabel, type RideError, type RideForm, withSegment } from '../../lib/rideEditor'
import { formatDay, tripTypeNames } from '../../lib/tripFormat'
import TripCard from '../TripCard'
import TripTimeline from '../TripTimeline'

type Props = {
  form: RideForm
  account?: CarrierAccount
  today: string
  errors: RideError[]
  onFix: (error: RideError) => void
}

export default function PreviewTab({ form, account, today, errors, onFix }: Props) {
  const [pairKey, setPairKey] = useState('')
  const [chosenDate, setChosenDate] = useState('')
  const pairs = allowedPairs(form.stops)
  const pair = pairs.find((p) => p.key === pairKey) ?? pairs.find((p) => p.from === form.stops[0] && p.to === form.stops.at(-1)) ?? pairs[0]
  const date = form.dates.includes(chosenDate) ? chosenDate : form.dates[0] ?? today
  const profile = account?.profile

  const problems = errors.length > 0 && (
    <section className="rounded-xl bg-red-50 p-4 text-sm" aria-label="Що потрібно виправити">
      <h2 className="font-semibold text-red-800">Перед надсиланням виправте</h2>
      <ul>
        {errors.map((e) => (
          <li key={e.field + e.message}>
            <button type="button" className="min-h-11 text-left text-red-800 underline [overflow-wrap:anywhere]" onClick={() => onFix(e)}>
              {/^stops\.\d/.test(e.field) && `Зупинка ${e.field.split('.')[1]}: `}{e.message}
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
  if (!pair) return <div className="space-y-4">{problems}<p className="text-muted">Оберіть міста на вкладці «Маршрут», щоб побачити рейс.</p></div>

  const trip = withSegment(buildTrip(form, date, account), form, pair)
  const segment = trip.segment!
  const from = trip.stops[segment.from_stop_id - 1]
  const to = trip.stops[segment.to_stop_id - 1]
  const first = trip.stops[0]
  const end = trip.stops[trip.stops.length - 1]
  const whole = from === first && to === end
  const { vehicle } = trip

  return (
    <div className="space-y-6">
      {problems}
      <div className="grid gap-4 sm:grid-cols-2">
        <label className="block space-y-1 text-sm">
          <span className="font-medium">Ділянка пасажира</span>
          <select className="input" value={pair.key} onChange={(e) => setPairKey(e.target.value)}>
            {pairs.map((p) => <option key={p.key} value={p.key}>{pairLabel(p.from, p.to)}</option>)}
          </select>
        </label>
        {form.dates.length > 1 && (
          <label className="block space-y-1 text-sm">
            <span className="font-medium">Дата виїзду</span>
            <select className="input" value={date} onChange={(e) => setChosenDate(e.target.value)}>
              {form.dates.map((d) => <option key={d} value={d}>{formatDay(d)}</option>)}
            </select>
          </label>
        )}
      </div>
      {!form.dates.length && <p className="text-sm text-muted">Дат виїзду ще немає: для прикладу показано сьогоднішню.</p>}

      <section className="space-y-3">
        <h2 className="text-lg font-semibold">Картка в пошуку</h2>
        <TripCard item={{ ...trip, segment, from, to, full_route: whole ? null : { from: { name: first.city_name, slug: first.city_slug }, to: { name: end.city_name, slug: end.city_slug } } }} />
      </section>

      <section className="space-y-4">
        <h2 className="text-lg font-semibold">Сторінка рейсу</h2>
        <div className="card-flat space-y-5 border-border p-4 [overflow-wrap:anywhere] sm:p-6">
          <h3 className="text-xl font-bold">{first.city_name} → {end.city_name}</h3>
          <TripTimeline trip={trip} />
          {vehicle.photos.length > 0 && (
            <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {vehicle.photos.map((p, i) => <li key={p}><img src={resolveMediaUrl(p)} alt={`Фото авто ${i + 1}`} className="h-24 w-full rounded-lg object-cover" /></li>)}
            </ul>
          )}
          <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
            {([
              ['Перевізник', [trip.carrier.name, profile && carrierTypeNames[profile.carrier_type]].filter(Boolean).join(', ')],
              ['Досвід', formatExperience(trip.carrier.experience_years, trip.carrier.experience_months)],
              ['Авто', [vehicleTypeNames[vehicle.type], `${vehicle.brand} ${vehicle.model}`.trim(), vehicle.year].filter(Boolean).join(', ')],
              ['Пасажирських місць', vehicle.seats || ''],
              ['Водіїв', trip.drivers_count ?? ''],
              ['Тип поїздки', trip.trip_type ? tripTypeNames[trip.trip_type] : ''],
              ['Бере посилки', trip.takes_parcels === null ? '' : trip.takes_parcels ? 'Так' : 'Ні'],
            ] as const).map(([name, value]) => (
              <div key={name}>
                <dt className="text-muted">{name}</dt>
                <dd className="font-medium">{value || 'не вказано'}</dd>
              </div>
            ))}
          </dl>
          {trip.extra_info && (
            <div className="text-sm">
              <h4 className="font-semibold">Додаткова інформація</h4>
              <p className="whitespace-pre-line">{trip.extra_info}</p>
            </div>
          )}
        </div>
      </section>

      <section className="space-y-2 rounded-xl bg-teal/10 p-4 text-sm [overflow-wrap:anywhere]">
        <h2 className="font-semibold">Хто бачить ваші дані</h2>
        <p>Усі відвідувачі: імʼя або назва, статус, досвід, авто, маршрут, тарифи й додаткова інформація.</p>
        <p>
          Лише після входу:{' '}
          {(Object.keys(contactNames) as (keyof typeof contactNames)[]).map((k) => `${contactNames[k]} — ${profile?.[k] || 'не вказано'}`).join('; ')}.
        </p>
        <Link to="/account/carrier" className="inline-flex min-h-11 items-center text-brand-700 underline">Змінити у профілі</Link>
      </section>
    </div>
  )
}
