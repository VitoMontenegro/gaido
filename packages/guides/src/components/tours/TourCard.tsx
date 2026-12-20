import { Link } from 'react-router-dom'
import type { TourCard as TourCardData } from '@gaido/api-client/api/tours'
import ExcursionCover from '../ExcursionCover'
import { departuresCount, formatDateRange, tourDays, tourPrice } from '../../lib/tours'

function seatsLine(t: TourCardData) {
  const d = t.next_departure
  if (!d) return ''
  if (d.seats_available <= 0) return 'Місць немає'
  if (d.seats_available <= 3) return `Залишилось місць: ${d.seats_available}`
  return ''
}

export default function TourCard({ t, priority }: { t: TourCardData; priority?: boolean }) {
  const where = [t.destination, t.country_name].filter(Boolean).join(', ')
  const route = t.start_city && t.end_city && t.start_city !== t.end_city ? `${t.start_city} → ${t.end_city}` : t.start_city ? `Старт: ${t.start_city}` : ''
  const seats = seatsLine(t)
  return (
    <Link
      to={`/tour/${t.slug}`}
      className="group flex h-full flex-col overflow-hidden rounded-2xl bg-surface transition hover:shadow-[0_8px_24px_rgba(0,0,0,0.08)]"
    >
      <ExcursionCover
        cover={t.cover_image_url}
        title={t.title}
        className="aspect-4/3"
        typeLabel={tourDays(t.duration_days)}
        metaLine={t.next_departure ? formatDateRange(t.next_departure.start_date, t.next_departure.end_date) : undefined}
        priority={priority}
      />
      <div className="flex flex-1 flex-col p-2.5 md:p-3">
        {(t.country_name || where) && (
          <p className="line-clamp-1 text-xs font-medium text-teal">{where || t.country_name}</p>
        )}
        <h3 className="mt-1 line-clamp-2 text-[14px] font-semibold leading-[110%] text-ink group-hover:text-teal sm:text-[18px]">
          {t.title}
        </h3>
        {t.organizer_name && <p className="mt-1 line-clamp-1 text-[11px] text-muted-light">Організатор: {t.organizer_name}</p>}
        {route && <p className="mt-1 line-clamp-1 text-xs text-stone-600">{route}</p>}
        {t.summary && <p className="mt-1.5 line-clamp-2 text-sm leading-snug text-muted">{t.summary}</p>}
        {t.categories.length > 0 && (
          <p className="mt-1.5 line-clamp-1 text-[11px] text-muted-light">
            {t.categories.slice(0, 3).map((c) => c.name).join(' · ')}
          </p>
        )}
        <div className="mt-auto flex items-end justify-between gap-2 pt-2.5">
          <div>
            <p className="text-sm font-semibold text-ink">
              {tourPrice(t.price, t.currency)} <span className="text-xs font-normal text-muted">за особу</span>
            </p>
            <p className="mt-0.5 text-[11px] leading-tight text-muted-light">
              група до {t.max_participants}
              {t.upcoming_count > 1 ? ` · ${departuresCount(t.upcoming_count)}` : ''}
            </p>
          </div>
          {seats && <span className="text-[11px] font-medium text-amber-700">{seats}</span>}
        </div>
      </div>
    </Link>
  )
}

export function TourCardGrid({ children }: { children: React.ReactNode }) {
  return <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">{children}</div>
}
