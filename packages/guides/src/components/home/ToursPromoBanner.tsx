import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { XMarkIcon } from '@heroicons/react/24/outline'
import { toursApi } from '@gaido/api-client/api/tours'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { tourDays, tourPrice } from '../../lib/tours'

const DISMISS_KEY = 'gaido_tours_promo_dismissed_until'
const THIRTY_DAYS_MS = 30 * 24 * 60 * 60 * 1000

function isDismissed(): boolean {
  try {
    const raw = window.localStorage.getItem(DISMISS_KEY)
    if (!raw) return false
    return Number(raw) > Date.now()
  } catch {
    return false
  }
}

function saveDismissed() {
  try {
    window.localStorage.setItem(DISMISS_KEY, String(Date.now() + THIRTY_DAYS_MS))
  } catch {
    /* ignore storage errors */
  }
}

/** Помітний закриваний банер «Новинка — Тури» на головній /svit. */
export default function ToursPromoBanner() {
  const [hidden, setHidden] = useState(true)

  useEffect(() => {
    setHidden(isDismissed())
  }, [])

  const { data } = useQuery({
    queryKey: ['tours-home-promo'],
    queryFn: () => toursApi.list({ limit: 3 }),
    staleTime: 5 * 60_000,
    enabled: !hidden,
  })

  const items = data?.items ?? []
  if (hidden || !data || items.length === 0) return null

  return (
    <section className="container-site pt-6 md:pt-8" aria-label="Новий розділ Тури">
      <div className="relative overflow-hidden rounded-3xl border border-teal/25 bg-linear-to-br from-teal/10 via-white to-sand-50 p-5 shadow-xs md:p-7">
        <button
          type="button"
          aria-label="Закрити банер"
          className="absolute top-3 right-3 rounded-full p-1.5 text-stone-500 transition hover:bg-white/80 hover:text-ink"
          onClick={() => {
            saveDismissed()
            setHidden(true)
          }}
        >
          <XMarkIcon className="h-5 w-5" />
        </button>

        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-center">
          <div className="min-w-0 pr-6">
            <span className="inline-flex items-center rounded-full bg-teal px-2.5 py-0.5 text-xs font-semibold text-white">
              Новинка
            </span>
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
                  className="group overflow-hidden rounded-2xl border border-border/70 bg-white transition hover:border-teal"
                >
                  <div className="aspect-4/3 w-full overflow-hidden bg-sand-100">
                    {cover && (
                      <img
                        src={cover}
                        alt={t.title}
                        loading="lazy"
                        className="h-full w-full object-cover transition duration-300 group-hover:scale-105"
                      />
                    )}
                  </div>
                  <div className="p-2">
                    <p className="line-clamp-1 text-xs font-semibold text-ink group-hover:text-teal">{t.title}</p>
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
