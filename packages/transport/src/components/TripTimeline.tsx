import type { TransportTrip, TransportTripStop } from '@gaido/api-client/api/types/transport'
import { alightLocal, boardLocal, formatDay, formatTime } from '../lib/tripFormat'

/** Одне значення, якщо прибуття й відправлення збігаються. */
function StopTime({ stop }: { stop: TransportTripStop }) {
  const approx = stop.time_approx ? '≈\u00a0' : ''
  const arrive = alightLocal(stop)
  const depart = boardLocal(stop)
  const moment = (local: string) => (
    <span className="inline-flex flex-wrap gap-x-3">
      <span>{formatDay(local)}</span>
      <span>{approx}{formatTime(local)}</span>
    </span>
  )
  if (!arrive && !depart) return <span className="font-normal text-muted">час уточнюйте</span>
  if (arrive === depart) return moment(arrive)
  return (
    <span className="flex basis-full flex-col">
      <span>прибуття {moment(arrive)}</span>
      <span>відправлення {moment(depart)}</span>
    </span>
  )
}

const MARK = 'rounded-lg bg-teal-deep px-3 py-1.5 text-sm font-medium text-white'

/** Повний маршрут виїзду з виділеною ділянкою пасажира. */
export default function TripTimeline({ trip }: { trip: TransportTrip }) {
  const from = trip.stops.findIndex((s) => s.id === trip.segment?.from_stop_id)
  const to = trip.stops.findIndex((s) => s.id === trip.segment?.to_stop_id)

  return (
    <div>
      <ol className="space-y-2">
        {trip.stops.map((stop, i) => {
          const marked = i === from || i === to
          const inside = from >= 0 && i >= from && i <= to
          const line = from >= 0 && i >= from && i < to
          return (
            <li key={stop.id} className={`relative rounded-lg py-3 pl-9 pr-3 ${marked ? 'bg-teal/10' : ''}`}>
              {i < trip.stops.length - 1 && (
                <span aria-hidden className={`absolute left-[15px] top-6 z-[1] h-[calc(100%+0.5rem)] w-1 ${line ? 'bg-teal-deep' : 'bg-border'}`} />
              )}
              <span aria-hidden className={`absolute left-[7px] top-4 z-[2] h-5 w-5 rounded-full border-4 ${inside ? 'border-teal-deep bg-teal' : 'border-border bg-surface'}`} />
              <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
                <div className="min-w-0 flex-1 basis-48 [overflow-wrap:anywhere]">
                  <p className="flex flex-wrap items-baseline gap-x-4 font-semibold text-ink">
                    <span className="text-base">{stop.city_name}</span>
                    <StopTime stop={stop} />
                  </p>
                  {stop.place && <p className="text-sm">{stop.place}</p>}
                  {stop.place_details && <p className="text-sm text-muted">{stop.place_details}</p>}
                  {stop.is_transfer && <p className="mt-1 text-sm font-medium">Пересадка{stop.transfer_note && `: ${stop.transfer_note}`}</p>}
                  {!stop.boarding && !stop.alighting && <p className="text-sm text-muted">Технічна зупинка</p>}
                </div>
                {i === from && <span className={MARK}>Ваша посадка</span>}
                {i === to && <span className={MARK}>Ваша висадка</span>}
              </div>
            </li>
          )
        })}
      </ol>
      <p className="mt-4 border-t border-divider pt-3 text-sm text-muted">
        Час місцевий{trip.stops.some((s) => s.time_approx) && '. ≈ — орієнтовний час'}
      </p>
    </div>
  )
}
