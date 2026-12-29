import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { toursApi } from '@gaido/api-client/api/tours'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { tourDays, tourPrice } from '../../lib/tours'

/** Помітний банер «Новинка — Тури» на головній /svit. */
export default function ToursPromoBanner() {
  const { data } = useQuery({
    queryKey: ['tours-home-promo'],
    queryFn: () => toursApi.list({ limit: 3 }),
    staleTime: 5 * 60_000,
  })

  const items = data?.items ?? []
  if (!data || items.length === 0) return null

  return (
    <section className="container-site pt-6 md:pt-8" aria-label="Новий розділ Тури">
      <div className="card relative overflow-hidden bg-linear-to-br from-teal/10 via-white to-sand-50 p-5 shadow-xs md:p-7">
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-center">
          <div className="min-w-0">
            <span className="badge-teal">Новинка</span>
            <h2 className="mt-2 font-display text-xl font-bold text-ink md:text-2xl">
              Тури від українських організаторів
            </h2>
            <p className="mt-1 text-sm text-muted md:text-base">
              Багатоденні збірні поїздки з програмою по днях, датами заїздів і прямим спілкуванням.
            </p>
            <div className="mt-4">
              <Link to="/tours" className="btn-primary text-sm">
                Переглянути тури →
              </Link>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:w-[420px]">
            {items.slice(0, 3).map((t) => {
              const cover = resolveMediaUrl(t.cover_image_url)
              return (
                <Link
                  key={t.id}
                  to={`/tour/${t.slug}`}
                  className="preview clickable"
                >
                  <div className="aspect-4/3 w-full overflow-hidden bg-sand-100">
                    {cover && (
                      <img
                        src={cover}
                        alt={t.title}
                        loading="lazy"
                        className="h-full w-full object-cover"
                      />
                    )}
                  </div>
                  <div className="p-2">
                    <p className="line-clamp-1 text-xs font-semibold text-ink">{t.title}</p>
                    <p className="mt-0.5 text-[11px] text-muted">
                      {tourDays(t.duration_days)} · {tourPrice(t.price, t.currency)}
                    </p>
                  </div>
                </Link>
              )
            })}
          </div>
        </div>
      </div>
    </section>
  )
}
