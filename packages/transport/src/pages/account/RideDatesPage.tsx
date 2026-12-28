import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { CarrierAccount } from '@gaido/api-client/api/types/carrier'
import type { MyTransportListing, TransportDepartureDetails, TransportDepartureScope } from '@gaido/api-client/api/types/transport'
import { pageTitle } from '@gaido/site-urls/brand'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import BookingsConfirm, { bookingsConfirm } from '../../components/BookingsConfirm'
import DepartureCalendar from '../../components/DepartureCalendar'
import DepartureEditor from '../../components/ride-editor/DepartureEditor'
import ScopeChoice, { affectedBy, countBookings, isOpen } from '../../components/ScopeChoice'
import { weekdayName } from '../../lib/departureDates'
import { rideStatus } from '../../lib/rideStatus'
import { Seo } from '../../lib/seo'
import { formatDay, kyivToday } from '../../lib/tripFormat'

const PAGE = 30

function CancelPanel({ ride, departure, all, onClose }: {
  ride: MyTransportListing
  departure: TransportDepartureDetails
  all: TransportDepartureDetails[]
  onClose: () => void
}) {
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [scope, setScope] = useState<TransportDepartureScope>('this')
  const bookings = countBookings(affectedBy(departure, all, scope))
  const cancel = useMutation({
    mutationFn: (confirm: boolean) => transportApi.cancelDeparture(ride.id, departure.id, scope, confirm),
    onSuccess: async (res) => {
      notify(`Скасовано виїздів: ${res.cancelled.length}.`)
      onClose()
      await refresh(qc, ride.id)
    },
  })
  const confirm = bookingsConfirm(cancel.error)
  return (
    <div role="group" aria-label={`Скасувати виїзд ${formatDay(departure.depart_on)}`} className="w-full space-y-3 rounded-xl bg-sand-100 p-4 text-sm">
      <ScopeChoice departure={departure} all={all} scope={scope} onChange={(s) => { cancel.reset(); setScope(s) }} />
      <p>
        Виїзди зникнуть із пошуку.
        {bookings > 0 && ' Бронювання на ці дати буде скасовано, а пасажирів сповіщено на сайті та електронною поштою.'}
      </p>
      {cancel.isError && !confirm && <p role="alert" className="text-red-700">{formatApiError(cancel.error)}</p>}
      {confirm ? (
        <BookingsConfirm details={confirm} busy={cancel.isPending} onConfirm={() => cancel.mutate(true)} onBack={onClose} />
      ) : (
        <div className="flex flex-wrap gap-2">
          <button type="button" className="btn-primary min-h-11" disabled={cancel.isPending} onClick={() => cancel.mutate(bookings > 0)}>
            {scope === 'this' ? 'Скасувати виїзд' : 'Скасувати виїзди'}
          </button>
          <button type="button" className="btn-secondary min-h-11" onClick={onClose}>Не скасовувати</button>
        </div>
      )}
    </div>
  )
}

const refresh = (qc: ReturnType<typeof useQueryClient>, rideId: number) =>
  Promise.all([
    qc.invalidateQueries({ queryKey: ['my-transport-rides'] }),
    qc.invalidateQueries({ queryKey: ['transport-departures', rideId] }),
    qc.invalidateQueries({ queryKey: ['incoming-bookings'] }),
  ])

function DatesList({ ride, items, account }: { ride: MyTransportListing; items: TransportDepartureDetails[]; account?: CarrierAccount }) {
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [calendar, setCalendar] = useState(false)
  const [cancelling, setCancelling] = useState<number | null>(null)
  const [limit, setLimit] = useState(PAGE)
  const scheduled = items.filter((d) => d.status === 'scheduled')
  const status = rideStatus(ride)
  const add = useMutation({
    mutationFn: (dates: string[]) => transportApi.addDepartures(ride.id, dates),
    onSuccess: async (res) => {
      setCalendar(false)
      notify(`Нових виїздів: ${res.added}.`)
      await refresh(qc, ride.id)
    },
  })
  const vehicle = (d: TransportDepartureDetails) => {
    const v = account?.vehicles?.find((x) => x.id === d.vehicle_id)
    return v ? `${v.brand} ${v.model}`.trim() : ''
  }
  const action = 'min-h-11 text-sm hover:underline'

  return (
    <div className="space-y-5">
      <div className="space-y-2">
        <Link to="/account/rides" className="inline-flex min-h-11 items-center text-sm text-brand-700 hover:underline">← До списку рейсів</Link>
        <h1 className="section-title-sm">Керувати датами</h1>
        <p className="flex flex-wrap items-center gap-2 text-sm [overflow-wrap:anywhere]">
          {ride.stops.length > 1 && `${ride.stops[0].city_name} → ${ride.stops[ride.stops.length - 1].city_name}`}
          <span className={`rounded-full px-3 py-0.5 text-xs font-medium ${status.className}`}>{status.name}</span>
        </p>
        <p className="text-sm">Заплановано виїздів: {scheduled.length}</p>
      </div>
      {ride.status === 'cancelled' ? (
        <p className="text-sm text-muted">Рейс скасовано, тому додати дати не можна.</p>
      ) : calendar ? (
        <DepartureCalendar
          addOnly
          value={scheduled.map((d) => d.depart_on)}
          existing={scheduled.map((d) => d.depart_on)}
          today={kyivToday()}
          busy={add.isPending}
          onApply={(dates) => add.mutate(dates)}
          onClose={() => { add.reset(); setCalendar(false) }}
        />
      ) : (
        <button type="button" className="btn-accent min-h-11" onClick={() => setCalendar(true)}>Додати дати</button>
      )}
      {add.isError && <p role="alert" className="text-sm text-red-700">{formatApiError(add.error)}</p>}

      {!items.length && <p className="card p-5 text-muted">Майбутніх виїздів немає.</p>}
      <ul className="space-y-3">
        {items.slice(0, limit).map((d) => (
          <li key={d.id} className="card flex flex-wrap items-center gap-x-5 gap-y-2 p-4 text-sm" aria-label={`Виїзд ${formatDay(d.depart_on)}`}>
            <div className="min-w-0 flex-1 basis-52 space-y-1">
              <p className="flex flex-wrap items-center gap-2">
                <strong className={`text-base ${d.status === 'cancelled' ? 'text-muted line-through' : ''}`}>{weekdayName(d.depart_on)}, {formatDay(d.depart_on)}</strong>
                {d.status === 'cancelled' && <span className="rounded-full bg-sand-100 px-2 py-0.5 text-xs">Скасовано</span>}
                {d.customized && d.status === 'scheduled' && <span className="rounded-full bg-teal/15 px-2 py-0.5 text-xs">Окремі умови</span>}
                {d.departed && <span className="rounded-full bg-sand-100 px-2 py-0.5 text-xs">Уже вирушив</span>}
              </p>
              {d.status === 'scheduled' && (
                <p className="text-muted">
                  {[d.stops[0]?.depart_time, vehicle(d), d.bookings ? `бронювань: ${d.bookings}` : 'без бронювань'].filter(Boolean).join(' · ')}
                </p>
              )}
            </div>
            {ride.status !== 'cancelled' && (
              <div className="flex flex-wrap gap-x-5">
                {isOpen(d) && (
                  <>
                    <Link to={`/account/rides/${ride.id}/dates/${d.id}`} className={`${action} inline-flex items-center text-brand-700`} aria-label={`Змінити виїзд ${formatDay(d.depart_on)}`}>Змінити</Link>
                    <button type="button" className={`${action} text-red-700`} aria-label={`Скасувати виїзд ${formatDay(d.depart_on)}`} onClick={() => setCancelling(d.id)}>Скасувати виїзд</button>
                  </>
                )}
                {d.status === 'cancelled' && (
                  <button type="button" className={`${action} text-brand-700`} disabled={add.isPending} onClick={() => add.mutate([d.depart_on])} aria-label={`Повернути виїзд ${formatDay(d.depart_on)}`}>
                    Повернути
                  </button>
                )}
              </div>
            )}
            {cancelling === d.id && <CancelPanel ride={ride} departure={d} all={items} onClose={() => setCancelling(null)} />}
          </li>
        ))}
      </ul>
      {items.length > limit && (
        <button type="button" className="btn-secondary min-h-11" onClick={() => setLimit((n) => n + PAGE)}>Показати ще</button>
      )}
    </div>
  )
}

export default function RideDatesPage({ ride, account }: { ride: MyTransportListing; account?: CarrierAccount }) {
  const departureId = Number(useParams().departureId)
  const { data, isError, error, isFetching } = useQuery({
    queryKey: ['transport-departures', ride.id],
    queryFn: () => transportApi.departures(ride.id),
  })
  const seo = <Seo title={pageTitle('Керувати датами')} path={`/account/rides/${ride.id}/dates`} noIndex />
  if (isError) return <>{seo}<p role="alert" className="text-sm text-red-700">{formatApiError(error)}</p></>
  // Форма виїзду заповнюється один раз, тому чекаємо на свіжі дані.
  if (!data || (departureId && isFetching)) return <>{seo}<p className="text-muted">Завантаження…</p></>
  if (!departureId) return <>{seo}<DatesList ride={ride} items={data.items} account={account} /></>
  const departure = data.items.find((d) => d.id === departureId && isOpen(d))
  return (
    <>
      {seo}
      {departure ? (
        <DepartureEditor key={departure.id} ride={ride} departure={departure} departures={data.items} account={account} />
      ) : (
        <p className="text-muted">Цей виїзд уже не можна змінити. <Link to={`/account/rides/${ride.id}/dates`} className="text-brand-700 underline">До дат рейсу</Link></p>
      )}
    </>
  )
}
