import { Link } from 'react-router-dom'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import type { TransportListing } from '@gaido/api-client/api/types/transport'
import { staticAssetUrl } from '@gaido/site-urls/staticAsset'
import CarrierBadge from './CarrierBadge'
import { TripTerms } from './TripConditions'
import { carrierTypeLabel } from '../lib/carrierLabels'
import { formatDay, formatFare } from '../lib/tripFormat'
import { routeLabel } from '../lib/transportDestinations'

function nextDeparture(listing: TransportListing) {
  const next = listing.departures?.find((d) => d.id === listing.next_departure_id) ?? listing.departures?.[0]
  return next?.depart_on ?? null
}

/** Ділянка зі списку за парою міст; інакше — виїзд, чиї ціна й час показані в картці. */
function ridePath(ride: TransportListing) {
  const stops = ride.segment_stops
  if (stops) return `/rides/${ride.id}?fromStop=${stops.from_stop_id}&toStop=${stops.to_stop_id}`
  return `/rides/${ride.id}${ride.next_departure_id ? `?departure_id=${ride.next_departure_id}` : ''}`
}

export default function RideCard({ ride }: { ride: TransportListing }) {
  const carrierName = ride.company_name || ride.driver_names || ride.provider_name || 'Перевізник'
  const route = routeLabel(ride.stops)
  const typeLabel = carrierTypeLabel(ride)
  const photo = ride.vehicle_photo_url ? resolveMediaUrl(ride.vehicle_photo_url) : staticAssetUrl('/images/home/search.jpg')
  const nextDate = nextDeparture(ride)

  return (
    <article
      className="group card relative flex overflow-hidden focus-within:outline-2 focus-within:outline-teal transition hover:-translate-y-0.5 hover:shadow-[0_12px_40px_rgba(0,0,0,0.08)]"
    >
      <img src={photo} alt="" className="hidden h-auto w-36 shrink-0 object-cover sm:block md:w-44 rounded-md" loading="lazy" />
      <div className="flex min-w-0 flex-1 flex-col gap-2 p-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <h3 className="font-display text-base font-semibold text-ink group-hover:text-teal md:text-lg">
              {/* Розтягнуте посилання: у картці є ще кнопка значка. */}
              <Link to={ridePath(ride)} className="outline-none after:absolute after:inset-0">{route}</Link>
            </h3>
            <p className="mt-0.5 truncate text-sm text-muted">{carrierName}</p>
          </div>
          <p className="shrink-0 text-right font-semibold text-teal">
            {ride.price_amount > 0 ? formatFare({ amount: ride.price_amount, currency: ride.price_currency, unit: ride.price_unit ?? 'seat' }) : 'Уточнити ціну'}
            {ride.price_amount > 0 && ride.price_unit === 'vehicle' && (
              <span className="block text-xs font-normal text-muted">за авто</span>
            )}
            {ride.segment && (
              <span className="block text-xs font-normal text-muted">
                {ride.segment.from.name} → {ride.segment.to.name}
              </span>
            )}
          </p>
        </div>

        <CarrierBadge show={ride.documents_complete} className="-my-2" />
        <div className="flex flex-wrap items-center gap-2 text-xs">
          {typeLabel && <span className="rounded-full bg-brand-50 px-2 py-0.5 text-brand-800">{typeLabel}</span>}
          {ride.verified_ukrainian && (
            <span className="rounded-full bg-green-50 px-2 py-0.5 text-green-800">🇺🇦</span>
          )}
        </div>

        {/* Старе поле kind заповнене й там, де перевізник типу не вказував, тому беремо лише умови виїзду. */}
        <TripTerms tripType={ride.trip_type ?? null} takesParcels={ride.takes_parcels ?? null} />

        <div className="mt-auto flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted">
          <span>
            {ride.depart_time?.slice(0, 5)}
            {ride.arrive_time_approx ? ` → ~${ride.arrive_time_approx.slice(0, 5)}` : ''}
            {nextDate ? ` · ${formatDay(nextDate)}` : ''}
          </span>
          {ride.takes_parcels == null && ride.parcels_accepted && <span>📦 посилки</span>}
        </div>
      </div>
    </article>
  )
}
