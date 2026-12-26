import { Link } from 'react-router-dom'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import FitImage from '@gaido/ui-primitives/FitImage'
import type { TourCard as TourCardData } from '@gaido/api-client/api/tours'
import { countriesCountLabel, formatDateRange, tourCountries, tourCountriesLine, tourDays, tourPrice } from '../../lib/tours'

function mainCategory(t: TourCardData) {
  return t.categories.find((c) => c.group === 'main') ?? t.categories[0]
}

export default function TourCard({ t, priority }: { t: TourCardData; priority?: boolean }) {
  const names = tourCountries(t)
  const multi = names.length > 1
  const countryLine = tourCountriesLine(t, 4)
  const cat = mainCategory(t)
  const cover = resolveMediaUrl(t.cover_image_url)
  const logo = t.organizer_logo_url ? resolveMediaUrl(t.organizer_logo_url) : ''
  const dates = t.next_departure ? formatDateRange(t.next_departure.start_date, t.next_departure.end_date) : ''

  return (
    <Link
      to={`/tour/${t.slug}`}
      className="group flex h-full flex-col overflow-hidden rounded-[20px] bg-white shadow-[0_3px_18px_rgba(0,0,0,0.06)] transition hover:shadow-[0_8px_24px_rgba(0,0,0,0.1)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal"
    >
      <div className="relative aspect-[16/10] overflow-hidden bg-stone-100">
        {cover ? (
          <FitImage
            src={cover}
            alt=""
            width={640}
            height={360}
            loading={priority ? 'eager' : 'lazy'}
            fetchPriority={priority ? 'high' : undefined}
            sizes="(max-width: 640px) 100vw, (max-width: 1024px) 50vw, 290px"
            className="transition duration-300 group-hover:scale-[1.03]"
          />
        ) : (
          <div className="h-full w-full bg-sand-100" />
        )}
        {cat && (
          <span className="absolute top-2.5 left-2.5 max-w-[70%] truncate rounded-full bg-white/92 px-2.5 py-1 text-[11px] font-medium text-ink shadow-sm">
            {cat.name}
          </span>
        )}
        {t.is_new && (
          <span className="absolute top-2.5 right-2.5 rounded-full bg-ink px-2.5 py-1 text-[11px] font-semibold text-white">
            Новий
          </span>
        )}
        {countryLine && (
          <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/65 to-transparent px-3 pt-8 pb-2.5">
            {multi ? (
              <>
                <span className="mb-1 inline-flex items-center gap-1 rounded-full bg-black/70 px-2 py-0.5 text-[11px] font-medium text-white">
                  <span aria-hidden>🌐</span>
                  {countriesCountLabel(names.length)}
                </span>
                <p className="line-clamp-2 pr-16 text-[16px] font-semibold leading-snug text-white">{countryLine}</p>
              </>
            ) : (
              <p className="line-clamp-1 pr-16 text-[22px] font-bold leading-tight text-white">{names[0]}</p>
            )}
          </div>
        )}
        <span
          title={t.organizer_name || undefined}
          className="absolute right-2.5 bottom-2.5 h-14 w-14 overflow-hidden rounded-full border-[3px] border-white bg-stone-200 shadow-[0_2px_8px_rgba(0,0,0,0.18)]"
        >
          {logo ? (
            <img src={logo} alt="Фото організатора туру" className="h-full w-full object-cover" />
          ) : (
            <span className="flex h-full w-full items-center justify-center text-stone-400" aria-hidden>
              <svg viewBox="0 0 24 24" className="h-8 w-8" fill="currentColor">
                <circle cx="12" cy="8.5" r="4" />
                <path d="M4 20c0-3.8 3.6-6.5 8-6.5s8 2.7 8 6.5" />
              </svg>
            </span>
          )}
        </span>
      </div>
      <div className="flex flex-1 flex-col p-3 md:p-4">
        <h3 className="line-clamp-2 text-[18px] font-semibold leading-[110%] text-ink group-hover:text-teal">{t.title}</h3>
        <p className="mt-1.5 text-sm text-stone-500">
          {dates}
          {dates ? ' · ' : ''}
          {tourDays(t.duration_days)}
        </p>
        {t.summary && <p className="mt-1.5 line-clamp-2 text-sm leading-snug text-muted md:line-clamp-3">{t.summary}</p>}
        <div className="mt-auto flex items-center justify-between gap-2 pt-3">
          <p className="text-base font-semibold text-ink">{tourPrice(t.price, t.currency)}</p>
          <span className="inline-flex h-11 items-center rounded-full bg-teal px-4 text-sm font-semibold text-white">Детальніше</span>
        </div>
      </div>
    </Link>
  )
}

export function TourCardGrid({ children }: { children: React.ReactNode }) {
  return <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-[repeat(auto-fill,minmax(290px,1fr))] lg:gap-5">{children}</div>
}
