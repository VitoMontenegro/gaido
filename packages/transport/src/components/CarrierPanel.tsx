import { Link } from 'react-router-dom'
import type { TransportListing } from '@gaido/api-client/api/types/transport'
import { carrierTypeNames, formatExperience, plural, vehicleTypeNames } from '../lib/carrierLabels'
import { tripTypeNames } from '../lib/tripFormat'
import CarrierBadge from './CarrierBadge'
import CarrierContacts from './CarrierContacts'
import PhotoGallery from './PhotoGallery'

/** Перевізник, автомобіль, умови поїздки й контакти. Без доступних виїздів (trip = null) — лише перевізник і контакти. */
export default function CarrierPanel({ ride, name }: { ride: TransportListing; name: string }) {
  const trip = ride.trip
  const vehicle = trip?.vehicle
  const slug = trip?.carrier.slug || ride.provider_slug
  const type = carrierTypeNames[(trip?.carrier.carrier_type || ride.carrier_type) as keyof typeof carrierTypeNames]
  const experience = trip && formatExperience(trip.carrier.experience_years, trip.carrier.experience_months)
  const about = [type, experience && `${experience} досвіду`].filter(Boolean).join(' • ')
  const model = vehicle && [[vehicle.brand, vehicle.model].filter(Boolean).join(' '), vehicle.year].filter(Boolean).join(' • ')
  const capacity = [
    vehicle && vehicle.seats > 0 && plural(vehicle.seats, 'пасажирське місце', 'пасажирські місця', 'пасажирських місць'),
    trip?.drivers_count && plural(trip.drivers_count, 'водій', 'водії', 'водіїв'),
  ].filter(Boolean).join(' • ')
  const hasTerms = Boolean(trip?.trip_type || trip?.takes_parcels != null || trip?.extra_info || ride.description)

  return (
    <section aria-labelledby="carrier-name" className="space-y-5 rounded-3xl bg-surface p-5 shadow-[0_4px_24px_rgba(0,0,0,0.05)] [overflow-wrap:anywhere] md:p-6">
      <div className="space-y-1">
        <h2 id="carrier-name" className="font-display text-2xl font-bold uppercase text-ink">{name}</h2>
        {about && <p className="text-muted">{about}</p>}
        <CarrierBadge show={trip ? trip.carrier.documents_complete : ride.documents_complete} />
        {ride.verified_ukrainian && <p className="text-sm font-medium text-green-800">🇺🇦 верифікований</p>}
        {slug && (
          <Link to={`/carriers/${slug}`} className="inline-flex min-h-11 items-center text-sm font-medium text-teal-deep hover:underline">
            Профіль перевізника →
          </Link>
        )}
      </div>

      {vehicle && (
        <div className="space-y-3">
          {vehicle.photos.length > 0 ? (
            <PhotoGallery photos={vehicle.photos} alt={model || 'Транспорт перевізника'} layout="grid" thumbClassName="aspect-[4/3] h-auto" />
          ) : (
            <div className="grid h-32 place-items-center rounded-xl bg-sand-100 text-sm text-muted">Без фото</div>
          )}
          <div>
            {vehicleTypeNames[vehicle.type] && <p className="text-sm text-muted">{vehicleTypeNames[vehicle.type]}</p>}
            {model && <p className="text-lg font-semibold text-ink">{model}</p>}
            {capacity && <p className="text-muted">{capacity}</p>}
          </div>
        </div>
      )}

      {hasTerms && (
        <div className="space-y-2 border-t border-divider pt-4">
          {trip?.trip_type && <p className="font-medium text-ink">{tripTypeNames[trip.trip_type]}</p>}
          {trip?.takes_parcels != null && <p>Бере посилки: {trip.takes_parcels ? 'Так' : 'Ні'}</p>}
          {trip?.extra_info && <p className="whitespace-pre-line text-sm">{trip.extra_info}</p>}
          {ride.description && <p className="whitespace-pre-line text-sm text-muted">{ride.description}</p>}
        </div>
      )}

      <div className="border-t border-divider pt-4">
        <CarrierContacts rideId={ride.id} />
      </div>
    </section>
  )
}
