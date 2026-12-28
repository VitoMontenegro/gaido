import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import type { TransportSearchItem, TransportTripStop } from '@gaido/api-client/api/types/transport'
import CarrierBadge from './CarrierBadge'
import PhotoGallery from './PhotoGallery'
import { ExtraInfo, TripTerms } from './TripConditions'
import { vehicleTypeNames } from '../lib/carrierLabels'
import { alightLocal, boardLocal, fareUnitNames, formatDay, formatDuration, formatFare, formatTime, PRICE_ON_REQUEST } from '../lib/tripFormat'

type Item = TransportSearchItem

function Point({ stop, local, fallback, end }: { stop: TransportTripStop; local: string; fallback?: string; end?: boolean }) {
  return (
    <span className={`block min-w-0 [overflow-wrap:anywhere] ${end ? 'text-right' : ''}`}>
      <span className="block text-base font-semibold text-ink">{stop.city_name}</span>
      {(local || fallback) && <span className="block whitespace-nowrap text-[clamp(0.7rem,4.8cqw,0.875rem)] leading-5 text-ink">{formatDay(local || fallback!)}</span>}
      <span className={`block font-bold text-ink ${local ? 'text-[clamp(1.1rem,7cqw,2rem)] leading-tight whitespace-nowrap' : 'text-base'}`}>
        {local ? `${stop.time_approx ? '≈\u00a0' : ''}${formatTime(local)}` : 'час уточнюйте'}
      </span>
      <span className="block text-sm text-muted">{stop.place}</span>
    </span>
  )
}

/** Ділянка пасажира; із link уся схема веде на сторінку маршруту. */
function Route({ item, link }: { item: Item; link?: CardLink }) {
  const { segment } = item
  const content: ReactNode = (
    <span className="grid grid-cols-[minmax(0,1fr)_minmax(3.5rem,1fr)_minmax(0,1fr)] gap-x-2 sm:gap-x-4">
      <Point stop={item.from} local={boardLocal(item.from)} fallback={segment.board_on} />
      <span className="block self-center text-center text-sm text-ink">
        {segment.duration_minutes !== null && <span className="block">{formatDuration(segment.duration_minutes)}</span>}
        <span className="relative my-1.5 block h-0.5 bg-teal-deep" aria-hidden="true">
          <span className="absolute -top-1.5 left-0 h-3.5 w-3.5 rounded-full border-[3px] border-teal-deep bg-surface" />
          <span className="absolute -top-1.5 right-0 h-3.5 w-3.5 rounded-full border-[3px] border-teal-deep bg-surface" />
        </span>
        <span className="block text-muted">{segment.transfers ? `Пересадок: ${segment.transfers}` : 'Без пересадок'}</span>
      </span>
      <Point stop={item.to} local={alightLocal(item.to)} end />
    </span>
  )
  if (!link) return content
  return (
    <Link {...link} className="vezu-focus block rounded-lg">
      {content}
    </Link>
  )
}

type CardLink = { to: string; state?: unknown; onClick?: () => void }

/** Картка результату пошуку за ділянкою. Без link (перегляд у редакторі) посилань і кнопки немає. */
export default function TripCard({ item, link }: { item: Item; link?: CardLink }) {
  const { segment, vehicle } = item
  const vehicleName = [vehicle.brand, vehicle.model].filter(Boolean).join(' ') || 'Транспорт перевізника'
  return (
    // Колонки залежать від ширини місця для картки: у редакторі вона вужча, ніж у пошуку.
    <div className="@container">
      <article className="grid gap-4 rounded-3xl bg-surface p-4 shadow-[0_6px_28px_rgba(21,61,71,0.08)] @2xl:grid-cols-[200px_minmax(0,1fr)] @6xl:grid-cols-[260px_minmax(0,1fr)_300px]">
        <div className="min-w-0">
          {vehicle.photos.length ? (
            <PhotoGallery photos={vehicle.photos} alt={vehicleName} thumbClassName="h-48 @6xl:h-52" />
          ) : (
            <div className="grid h-48 place-items-center rounded-xl bg-sand-100 text-sm text-muted @6xl:h-52">Без фото</div>
          )}
        </div>

        <div className="min-w-0 space-y-3">
          <div className="[overflow-wrap:anywhere]">
            <p className="inline-block max-w-full rounded-lg bg-[#d8f6ee] px-3 py-1.5 font-semibold text-ink">
              {[item.carrier.name || 'Перевізник', vehicleTypeNames[vehicle.type]].filter(Boolean).join(' • ')}
            </p>
            <CarrierBadge show={item.carrier.documents_complete} />
            <TripTerms tripType={item.trip_type} takesParcels={item.takes_parcels} className="mt-1" />
          </div>
          <Route item={item} link={link} />
          {item.full_route && (
            <p className="text-base text-ink [overflow-wrap:anywhere]">
              Повний рейс: {item.full_route.from.name} → {item.full_route.to.name}
            </p>
          )}
          <ExtraInfo text={item.extra_info} />
        </div>

        <div className="min-w-0 space-y-3 @2xl:col-span-2 @6xl:col-span-1 @6xl:border-l @6xl:border-border @6xl:pl-6">
          {segment.fare ? (
            <p>
              <span className="block text-[1.9rem] font-bold leading-tight text-ink">{formatFare(segment.fare)}</span>
              <span className="text-sm text-muted">{fareUnitNames[segment.fare.unit]}</span>
            </p>
          ) : (
            <p className="text-2xl font-bold leading-tight text-ink">{PRICE_ON_REQUEST}</p>
          )}
          {link && (
            <Link {...link} className="vezu-btn vezu-focus vezu-btn--primary w-full !px-3 @6xl:!text-[15px]">
              Повний маршрут та інформація про перевізника
            </Link>
          )}
        </div>
      </article>
    </div>
  )
}
