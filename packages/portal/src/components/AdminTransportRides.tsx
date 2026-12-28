import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { adminApi } from '@gaido/api-client/api/admin'
import { REFUSAL_REASON_MAX, REFUSAL_REASON_MIN } from '@gaido/api-client/api/classifieds'
import { formatApiError, resolveMediaUrl } from '@gaido/api-client/api/http'
import type { MyTransportListing, TransportStop, TransportStopDetails } from '@gaido/api-client/api/types/transport'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { ListShell } from './AdminEntityLists'

const LIST_KEY = 'mod-transport-rides'

type Action = { kind: 'approve' } | { kind: 'return'; reason: string }

const day = (iso: string) => iso.split('-').reverse().join('.')

function stopTime(s: TransportStopDetails) {
  const at = (d: number | null, time: string) => time && `${time}${d ? ` (+${d} дн.)` : ''}`
  const times = [...new Set([at(s.arrive_day, s.arrive_time), at(s.depart_day, s.depart_time)].filter(Boolean))]
  return times.length ? `${s.time_approx ? '≈ ' : ''}${times.join(' – ')}` : 'час не вказано'
}

/** Черга рейсів на модерації. */
export default function AdminTransportRides() {
  const { data, isPending, isError, error } = useQuery({
    queryKey: [LIST_KEY],
    queryFn: () => adminApi.modTransportRides(),
    // Список не оновлюється сам: модератор вирішує саме про ту версію, яку бачить.
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
  const items = data?.items ?? []
  return (
    <ListShell title="Рейси на модерації" count={data && items.length}>
      {isPending && <p className="px-4 py-4 text-sm text-muted">Завантаження…</p>}
      {isError && <p role="alert" className="px-4 py-4 text-sm text-red-700">{formatApiError(error)}</p>}
      {data && !items.length && <p className="px-4 py-4 text-sm text-muted">Черга порожня</p>}
      <div className="divide-y divide-divider">
        {items.map((r) => <RideCard key={`${r.id}-${r.revision}`} ride={r} />)}
      </div>
    </ListShell>
  )
}

function RideCard({ ride: r }: { ride: MyTransportListing }) {
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [returning, setReturning] = useState(false)
  const [reason, setReason] = useState('')
  const action = useMutation({
    mutationFn: (a: Action) => (a.kind === 'approve' ? adminApi.approveTransportRide(r.id, r.revision) : adminApi.returnTransportRide(r.id, a.reason)),
    onSuccess: (_, a) => notify(a.kind === 'approve' ? 'Рейс опубліковано.' : 'Рейс повернуто перевізнику.'),
    onError: (e) => notify(formatApiError(e), 'error'),
    onSettled: () => {
      for (const key of [LIST_KEY, 'admin-transport-rides', 'analytics']) void qc.invalidateQueries({ queryKey: [key] })
    },
  })
  const stops: Array<TransportStop & TransportStopDetails> = [...r.stops].sort((a, b) => a.sort_order - b.sort_order)
  const city = (order: number) => stops.find((s) => s.sort_order === order)?.city_name
  const reasonId = `ride-reason-${r.id}`

  return (
    <article className="space-y-3 px-4 py-4 text-sm [overflow-wrap:anywhere]" aria-label={`Рейс №${r.id}`}>
      <p className="font-medium">№{r.id} · {r.provider_name} · {stops[0]?.city_name} → {stops[stops.length - 1]?.city_name}</p>
      <div className="flex flex-wrap gap-4">
        {r.vehicle_photo_url && <img src={resolveMediaUrl(r.vehicle_photo_url)} alt="" className="h-24 w-36 rounded-lg object-cover" />}
        <div>
          <p>{r.vehicle_brand || 'Авто не вказано'}, місць: {r.seats_total}, водіїв: {r.drivers_count ?? 'не вказано'}</p>
          <p>
            Тип поїздки: {r.trip_type === 'regular' ? 'Регулярний рейс' : r.trip_type === 'occasional' ? 'Попутник' : 'не вказано'} · Бере посилки:{' '}
            {r.takes_parcels === null ? 'не вказано' : r.takes_parcels ? 'Так' : 'Ні'}
          </p>
          <p>Дати виїзду: {r.upcoming_dates.map(day).join(', ') || 'немає майбутніх'}</p>
        </div>
      </div>
      <ol className="list-decimal space-y-1 pl-5">
        {stops.map((s) => (
          <li key={s.id}>
            <strong>{s.city_name}</strong>, {[s.place || 'місце не вказано', s.place_details].filter(Boolean).join(', ')} · {stopTime(s)}
            {' · '}{[s.boarding && 'посадка', s.alighting && 'висадка'].filter(Boolean).join(', ') || 'технічна зупинка'}
            {s.is_transfer && ` · пересадка: ${s.transfer_note}`}
          </li>
        ))}
      </ol>
      {r.fares.length > 0 && (
        <p>
          Тарифи: {r.fares.map((f) => `${city(f.from_order)} → ${city(f.to_order)} — ${f.amount === null ? 'уточнити ціну' : `${f.amount} ${f.currency} ${f.unit === 'vehicle' ? 'за авто' : 'за пасажира'}`}`).join('; ')}
        </p>
      )}
      {r.extra_info && <p className="whitespace-pre-wrap rounded-lg bg-sand-50 p-3">{r.extra_info}</p>}

      {Boolean(r.customized_departures?.length) && (
        <section className="space-y-2" aria-label="Виїзди з окремими умовами">
          <p className="font-medium">Виїзди з окремими умовами</p>
          {r.customized_departures!.map((d) => (
            <div key={d.id} className="space-y-1 rounded-lg border border-divider p-3">
              <p className="font-medium">{day(d.depart_on)}</p>
              <p>{d.stops.map((s) => `${s.city_name}, ${[s.place || 'місце не вказано', s.place_details].filter(Boolean).join(', ')} · ${stopTime(s)}${s.is_transfer ? ` · пересадка: ${s.transfer_note}` : ''}`).join(' → ')}</p>
              {d.extra_info && <p className="whitespace-pre-wrap">{d.extra_info}</p>}
            </div>
          ))}
        </section>
      )}

      {returning ? (
        <form
          className="space-y-2"
          onSubmit={(e) => {
            e.preventDefault()
            if (!action.isPending) action.mutate({ kind: 'return', reason: reason.trim() })
          }}
        >
          <label htmlFor={reasonId} className="font-medium">Що потрібно змінити (це побачить перевізник)</label>
          <textarea id={reasonId} className="input min-h-20" value={reason} maxLength={REFUSAL_REASON_MAX} required autoFocus onChange={(e) => setReason(e.target.value)} />
          <div className="flex flex-wrap gap-2">
            <button type="submit" className="btn-primary" disabled={action.isPending || reason.trim().length < REFUSAL_REASON_MIN}>Повернути</button>
            <button type="button" className="btn-secondary" onClick={() => setReturning(false)}>Скасувати</button>
          </div>
        </form>
      ) : (
        <div className="flex flex-wrap gap-2">
          <button type="button" className="btn-primary" disabled={action.isPending} onClick={() => action.mutate({ kind: 'approve' })}>Опублікувати</button>
          <button type="button" className="btn-secondary" disabled={action.isPending} onClick={() => setReturning(true)}>Повернути на доопрацювання</button>
        </div>
      )}
    </article>
  )
}
