import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import type { TransportListing } from '@gaido/api-client/api/types/transport'
import { formatApiError } from '@gaido/api-client/api/http'
import { transportBookingApi } from '@gaido/api-client/api/transportBooking'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { rideDraft } from '@gaido/ui-primitives/authDraft'
import { formatDay } from '../lib/tripFormat'

const SEATS_MAX = 8

type Props = {
  ride: TransportListing
  /** Кількість пасажирів із пошуку. */
  passengers: number
  /** Без обраної ділянки — вибір дати виїзду. */
  onDepartureChange: (id: number) => void
  onBooked: () => void
}

/** Заявка на бронювання: обрана ділянка або, без неї, увесь маршрут. */
export default function RideBookingCard({ ride, passengers, onDepartureChange, onBooked }: Props) {
  const navigate = useNavigate()
  const { pathname, search } = useLocation()
  const { data: me } = useMe()
  const [seats, setSeats] = useState(Math.min(passengers, SEATS_MAX))
  const [name, setName] = useState('')
  const [phone, setPhone] = useState('')
  const [success, setSuccess] = useState(false)

  const trip = ride.trip
  const segment = trip?.segment
  const dates = ride.departures ?? []
  // Без ділянки бронюється весь маршрут, тож потрібна дата, на яку він вільний повністю.
  const available = Boolean(trip) && (Boolean(segment) || dates.some((d) => d.id === trip!.departure_id))

  useEffect(() => {
    const d = rideDraft.load(ride.id)
    if (!d) return
    if (d.seats) setSeats(d.seats)
    if (d.passenger_name) setName(d.passenger_name)
    if (d.passenger_phone) setPhone(d.passenger_phone)
    // Дата з чернетки могла вже минути — тоді лишається найближча.
    if (!segment && ride.departures?.some((dep) => dep.id === d.departure_id)) onDepartureChange(d.departure_id!)
    // Лише раз: далі поля й дату змінює сам пасажир.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ride.id])

  const book = useMutation({
    mutationFn: () =>
      transportBookingApi.create({
        listing_id: ride.id,
        departure_id: trip!.departure_id,
        from_stop_id: segment?.from_stop_id,
        to_stop_id: segment?.to_stop_id,
        seats,
        passenger_name: name || `${me?.first_name ?? ''} ${me?.last_name ?? ''}`.trim(),
        passenger_phone: phone,
      }),
    onSuccess: () => {
      rideDraft.clear(ride.id)
      setSuccess(true)
      onBooked()
    },
  })

  return (
    <section aria-labelledby="ride-booking" className="space-y-4 rounded-3xl bg-surface p-5 shadow-[0_4px_24px_rgba(0,0,0,0.05)] md:p-6">
      <h2 id="ride-booking" className="font-display text-lg font-bold uppercase text-ink">Бронювання</h2>

      {trip && !segment && !success && (
        <label className="block space-y-1 text-sm">
          <span className="font-medium text-ink">Дата виїзду</span>
          <select className="input min-h-11" value={trip.departure_id} onChange={(e) => onDepartureChange(Number(e.target.value))}>
            {!available && <option value={trip.departure_id}>{formatDay(trip.depart_on)}</option>}
            {dates.map((d) => (
              <option key={d.id} value={d.id}>{formatDay(d.depart_on)}</option>
            ))}
          </select>
        </label>
      )}

      {success ? (
        <div role="status" className="space-y-3 rounded-2xl bg-green-50 p-4 text-sm text-green-900">
          <p className="font-medium">Заявку надіслано!</p>
          <p>Перевізник зв&apos;яжеться з вами для підтвердження.</p>
          <Link to="/account/bookings" className="btn-accent min-h-11 w-full">Мої бронювання</Link>
        </div>
      ) : !available ? (
        <p className="rounded-2xl bg-sand-50 px-4 py-3 text-sm text-muted">
          {trip ? 'На весь маршрут місць немає. Оберіть свою ділянку в пошуку.' : 'Немає доступних дат'}
        </p>
      ) : (
        <form
          className="space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            rideDraft.save(ride.id, { departure_id: trip!.departure_id, seats, passenger_name: name, passenger_phone: phone })
            if (!me) {
              navigate('/login', { state: { from: `${pathname}${search}` } })
              return
            }
            book.mutate()
          }}
        >
          <label className="block space-y-1 text-sm">
            <span>Місць</span>
            <input className="input min-h-11" type="number" min={1} max={SEATS_MAX} value={seats} onChange={(e) => setSeats(Number(e.target.value))} />
          </label>
          <label className="block space-y-1 text-sm">
            <span>Ім&apos;я</span>
            <input className="input min-h-11" value={name} placeholder={`${me?.first_name ?? ''} ${me?.last_name ?? ''}`.trim()} onChange={(e) => setName(e.target.value)} />
          </label>
          <label className="block space-y-1 text-sm">
            <span>Телефон {me && '*'}</span>
            <input className="input min-h-11" type="tel" value={phone} onChange={(e) => setPhone(e.target.value)} required={Boolean(me)} />
          </label>
          {book.isError && <p role="alert" className="text-sm text-red-700">{formatApiError(book.error)}</p>}
          <button type="submit" className="btn-accent min-h-11 w-full" disabled={book.isPending}>
            {book.isPending ? 'Надсилання…' : me ? 'Забронювати квиток' : 'Увійти та забронювати'}
          </button>
        </form>
      )}
    </section>
  )
}
