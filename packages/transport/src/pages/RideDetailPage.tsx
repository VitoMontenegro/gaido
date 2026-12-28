import { useState } from 'react'
import { Link, useLocation, useParams, useSearchParams } from 'react-router-dom'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { TransportListing } from '@gaido/api-client/api/types/transport'
import { pageTitle } from '@gaido/site-urls/brand'
import CarrierPanel from '../components/CarrierPanel'
import CarrierReviews from '../components/CarrierReviews'
import RideBookingCard from '../components/RideBookingCard'
import TripTimeline from '../components/TripTimeline'
import { buildSearch, parseSearch } from '../lib/searchParams'
import { absoluteUrl, Seo } from '../lib/seo'
import { routeLabel } from '../lib/transportDestinations'
import { fareUnitNames, formatDuration, formatFare, PRICE_ON_REQUEST } from '../lib/tripFormat'

const BACK = 'vezu-focus inline-flex min-h-11 items-center font-medium text-teal-deep hover:underline'

/** Назад до видачі: з тим самим запитом, а за прямим посиланням — за містами й датою ділянки. */
function searchLink(ride: TransportListing | undefined, passengers: number, fromState?: string) {
  if (fromState) return `/search${fromState}`
  const trip = ride?.trip
  const from = trip?.stops.find((s) => s.id === trip.segment?.from_stop_id)
  const to = trip?.stops.find((s) => s.id === trip.segment?.to_stop_id)
  if (!from || !to) return '/search'
  const query = buildSearch({ ...parseSearch(new URLSearchParams()), from: from.city_id, to: to.city_id, date: trip!.segment!.board_on, passengers })
  return `/search?${query}`
}

function RideView({ rideId }: { rideId: number }) {
  const [params] = useSearchParams()
  const fromSearch = (useLocation().state as { search?: string } | null)?.search
  const fromStop = params.get('fromStop')
  const toStop = params.get('toStop')
  const chosen = fromStop !== null || toStop !== null
  const passengers = parseSearch(params).passengers
  // departure_id — посилання з каталогу на конкретний виїзд без обраної ділянки.
  const [departureId, setDepartureId] = useState<number | undefined>(Number(params.get('departure_id')) || undefined)
  const [booked, setBooked] = useState(false)

  const { data: ride, error, isPending, refetch } = useQuery({
    queryKey: ['transport-ride', rideId, fromStop, toStop, passengers, departureId],
    queryFn: () =>
      transportApi.get(rideId, {
        fromStop: fromStop === null ? undefined : Number(fromStop),
        toStop: toStop === null ? undefined : Number(toStop),
        departure_id: chosen ? undefined : departureId,
        passengers: passengers > 1 ? passengers : undefined,
      }),
    enabled: rideId > 0,
    placeholderData: keepPreviousData,
    retry: (count, err) => !getApiErrorCode(err) && count < 2,
  })

  const code = getApiErrorCode(error)
  // Після власної заявки місць може вже не лишитися — тоді сторінку не ховаємо.
  const changed = !booked && (code === 'SEGMENT_UNAVAILABLE' || (chosen && code === 'VALIDATION_ERROR'))

  if (changed) {
    return (
      <div className="container-site space-y-4 py-12">
        <Seo title={pageTitle('Ділянка недоступна')} path={`/rides/${rideId}`} noIndex />
        <h1 className="font-display text-2xl font-bold text-ink">Обрана ділянка більше недоступна</h1>
        <p className="text-muted">Розклад, зупинки або наявність місць змінилися. Поверніться до пошуку й оберіть поїздку ще раз.</p>
        <Link to={fromSearch ? `/search${fromSearch}` : '/search'} className={BACK}>← До результатів пошуку</Link>
      </div>
    )
  }
  if (!ride) {
    if (rideId > 0 && isPending) return <div className="container-site py-12 text-muted">Завантаження…</div>
    if (error && code !== 'NOT_FOUND') {
      return (
        <div className="container-site space-y-3 py-12">
          <p className="text-muted">Не вдалося завантажити рейс.</p>
          <button type="button" className="btn-secondary min-h-11" onClick={() => void refetch()}>Спробувати ще раз</button>
        </div>
      )
    }
    return <div className="container-site py-12 text-muted">Рейс не знайдено</div>
  }

  const trip = ride.trip
  const stops = [...(ride.stops ?? [])].sort((a, b) => a.sort_order - b.sort_order)
  const cities = trip ? trip.stops.map((s) => s.city_name) : stops.map((s) => s.city_name ?? '—')
  const title = `${cities[0] ?? '—'} → ${cities[cities.length - 1] ?? '—'}`
  const name = trip?.carrier.name || ride.company_name || ride.provider_name || 'Перевізник'
  const segment = trip?.segment
  const from = trip?.stops.find((s) => s.id === segment?.from_stop_id)
  const to = trip?.stops.find((s) => s.id === segment?.to_stop_id)
  const fare = segment ? segment.fare : trip?.full_fare
  const description = `${routeLabel(ride.stops)}. ${name} — міжнародні перевезення на Vezu.`

  return (
    <>
      <Seo
        title={pageTitle(title)}
        description={description}
        path={`/rides/${ride.id}`}
        image={ride.vehicle_photo_url}
        jsonLd={{
          '@context': 'https://schema.org',
          '@type': 'Trip',
          name,
          description,
          url: absoluteUrl(`/rides/${ride.id}`),
          itinerary: cities.map((city) => ({ '@type': 'City', name: city })),
        }}
      />
      <div className="container-site space-y-6 py-6 md:py-8">
        <Link to={searchLink(ride, passengers, fromSearch)} className={BACK}>← До результатів пошуку</Link>
        <header className="space-y-3 text-center [overflow-wrap:anywhere]">
          <h1 className="font-display text-[clamp(1.75rem,6vw,3.5rem)] font-bold uppercase leading-tight text-ink">{title}</h1>
          {segment && from && to && (
            <p className="inline-block rounded-3xl bg-teal/10 px-5 py-2.5 font-semibold text-ink md:text-xl">
              Ваша поїздка: {from.city_name} → {to.city_name}
              {segment.duration_minutes !== null && <span className="inline-block">&nbsp;• {formatDuration(segment.duration_minutes)}</span>}
            </p>
          )}
        </header>

        <div className="grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:items-start">
          <section aria-labelledby="full-route" className="rounded-3xl bg-surface p-4 shadow-[0_4px_24px_rgba(0,0,0,0.05)] md:p-6">
            <h2 id="full-route" className="mb-4 font-display text-2xl font-bold uppercase text-ink">Повний маршрут</h2>
            {trip ? (
              <>
                <TripTimeline trip={trip} />
                <div className="mt-4">
                  {!segment && <p className="text-sm text-muted">Весь маршрут</p>}
                  {fare ? (
                    <p>
                      <span className="text-2xl font-bold text-ink">{formatFare(fare)}</span>{' '}
                      <span className="text-muted">{fareUnitNames[fare.unit]}</span>
                    </p>
                  ) : (
                    <p className="text-lg font-semibold text-ink">{PRICE_ON_REQUEST}</p>
                  )}
                </div>
              </>
            ) : (
              <>
                <ol className="list-decimal space-y-1 pl-5">
                  {cities.map((city, i) => <li key={i}>{city}</li>)}
                </ol>
                <p className="mt-4 text-muted">Немає доступних дат</p>
              </>
            )}
          </section>

          <div className="space-y-6">
            <CarrierPanel ride={ride} name={name} />
            <RideBookingCard ride={ride} passengers={passengers} onDepartureChange={setDepartureId} onBooked={() => setBooked(true)} />
          </div>
        </div>

        <CarrierReviews providerId={ride.provider_id} name={name} />
      </div>
    </>
  )
}

export default function RideDetailPage() {
  const { id } = useParams()
  const { search } = useLocation()
  // Інший рейс чи інша ділянка — новий стан дати й заявки.
  return <RideView key={`${id}${search}`} rideId={Number(id)} />
}
