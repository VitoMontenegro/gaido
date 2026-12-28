import { useId, useState } from 'react'
import { Link } from 'react-router-dom'
import type { CarrierCatalogTrip, CarrierProfile, CarrierType } from '@gaido/api-client/api/types/carrier'
import { carrierTypeNames } from '../lib/carrierLabels'
import { formatDay } from '../lib/tripFormat'
import CarrierBadge from './CarrierBadge'
import { CarrierAvatar } from './CarrierCard'
import { ExtraInfo, TripTerms } from './TripConditions'

function Conditions({ trip }: { trip: CarrierCatalogTrip }) {
  return (
    <div className="min-w-0 space-y-1 [overflow-wrap:anywhere]">
      <Link to={`/rides/${trip.ride_id}?departure_id=${trip.departure_id}`} className="vezu-focus flex min-h-11 flex-col justify-center rounded-md">
        <span className="font-semibold text-ink hover:text-teal">
          {trip.from.name} → {trip.to.name}
        </span>
        <span className="text-sm text-muted">Виїзд {formatDay(trip.depart_on)}</span>
      </Link>
      <TripTerms tripType={trip.trip_type} takesParcels={trip.takes_parcels} />
      <ExtraInfo text={trip.extra_info} />
    </div>
  )
}

/** Картка каталогу «Перевізники»: умови найближчого виїзду, решта — під «Інші рейси». */
export default function CarrierCatalogCard({ carrier }: { carrier: CarrierProfile }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  const slug = carrier.website_slug
  if (!slug) return null

  const title = carrier.display_name || carrier.business_name || carrier.contact_person || 'Перевізник'
  const typeName = carrierTypeNames[carrier.carrier_type as CarrierType] || carrier.carrier_type
  const [nearest, ...others] = carrier.trips ?? []

  return (
    <article className="min-w-0 space-y-3 rounded-2xl bg-surface p-4 shadow-[0_4px_24px_rgba(0,0,0,0.05)]">
      <div className="flex gap-3">
        <CarrierAvatar carrier={carrier} className="h-16 w-16 shrink-0 rounded-2xl object-cover" />
        <div className="min-w-0 [overflow-wrap:anywhere]">
          <h2 className="font-semibold leading-snug">
            <Link to={`/carriers/${slug}`} className="vezu-focus inline-flex min-h-11 items-center rounded-md text-ink hover:text-teal">{title}</Link>
          </h2>
          <p className="text-xs text-muted">{[typeName, carrier.base_city_name].filter(Boolean).join(' · ')}</p>
          <p className="text-xs text-muted">
            {carrier.rating_count ? `★ ${carrier.rating_avg?.toFixed(1)} · ${carrier.rating_count}` : 'Новий перевізник'}
            {carrier.verified_ukrainian ? ' · 🇺🇦' : ''}
          </p>
        </div>
      </div>
      <CarrierBadge show={carrier.documents_complete} />

      {nearest && (
        <div className="border-t border-border pt-3">
          <Conditions trip={nearest} />
        </div>
      )}
      {others.length > 0 && (
        <>
          <button
            type="button"
            className="vezu-btn vezu-focus vezu-btn--outline w-full"
            aria-expanded={open}
            aria-controls={id}
            onClick={() => setOpen(!open)}
          >
            {open ? 'Сховати інші рейси' : `Інші рейси (${others.length})`}
          </button>
          <ul id={id} hidden={!open} className="space-y-3">
            {others.map((trip) => (
              <li key={trip.departure_id} className="border-t border-border pt-3">
                <Conditions trip={trip} />
              </li>
            ))}
          </ul>
        </>
      )}
    </article>
  )
}
