import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, Navigate, useParams, useSearchParams } from 'react-router-dom'
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { toursApi, type TourCatalogParams, type TourCategory } from '@gaido/api-client/api/tours'
import { reviewsApi } from '@gaido/api-client/api/reviews'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { pageTitle } from '@gaido/site-urls/brand'
import Breadcrumbs from '../../components/Breadcrumbs'
import TourCard, { TourCardGrid } from '../../components/tours/TourCard'
import TourReviewsBlock from '../../components/tours/TourReviewsBlock'
import { Seo } from '../../lib/seo'
import { cn } from '@gaido/ui-primitives/cn'
import { plural, resolveTourCategorySlug, todayKyiv } from '../../lib/tours'

const PAGE = 24
const PRICE_OPTIONS = [
  { id: '', label: 'Будь-яка ціна' },
  { id: '500', label: 'до 500 €' },
  { id: '1000', label: 'до 1000 €' },
  { id: '1500', label: 'до 1500 €' },
  { id: '2000', label: 'до 2000 €' },
] as const
const DURATION_OPTIONS = [
  { id: '', label: 'Будь-яка' },
  { id: '2-3', label: '2–3 дні' },
  { id: '4-7', label: '4–7 днів' },
  { id: '8-14', label: '8–14 днів' },
  { id: '15+', label: '15+ днів' },
] as const

export const TOURS_HEADING = 'Тури українською'
export const TOURS_DESCRIPTION =
  'Збірні тури з українськими організаторами: в гори, морські, для дітей, дівочі, гастрономічні, йога-тури та авторські подорожі. Дати заїздів, вартість і програма кожного туру.'

function categoryImage(c: TourCategory) {
  return c.image_url || `/images/tours/${c.slug}.jpg`
}

/** Каталог турів (/tours) і тематичні добірки (?cat= або /tours/:categorySlug). */
export default function ToursCatalogPage() {
  const { categorySlug = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const [filtersOpen, setFiltersOpen] = useState(false)
  const listRef = useRef<HTMLElement>(null)
  const sheetRef = useRef<HTMLDivElement>(null)
  const swipeStartY = useRef<number | null>(null)

  const cat = params.get('cat') ?? ''
  const resolvedCat = resolveTourCategorySlug(cat)
  const country = params.get('country') ?? ''
  const dateFrom = params.get('from') ?? params.get('date_from') ?? ''
  const dateTo = params.get('to') ?? params.get('date_to') ?? ''
  const price = params.get('price') ?? params.get('price_max') ?? ''
  const dur = params.get('dur') ?? ''
  const today = todayKyiv()

  const update = (patch: Record<string, string>) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(patch)) {
      if (v) next.set(k, v)
      else next.delete(k)
    }
    next.delete('date_from')
    next.delete('date_to')
    next.delete('price_max')
    setParams(next, { replace: true })
  }

  const categoriesQ = useQuery({ queryKey: ['tour-categories'], queryFn: () => toursApi.categories(), staleTime: 5 * 60_000 })
  const countriesQ = useQuery({ queryKey: ['tour-countries'], queryFn: () => toursApi.countries(), staleTime: 5 * 60_000 })
  const totalQ = useQuery({
    queryKey: ['tours-total'],
    queryFn: () => toursApi.list({ limit: 1 }),
    staleTime: 60_000,
  })
  const reviewsQ = useQuery({
    queryKey: ['reviews', 'tours', 'seo'],
    queryFn: () => reviewsApi.list({ type: 'tours', limit: 1 }),
    staleTime: 5 * 60_000,
  })

  const allCategories = categoriesQ.data?.items ?? []
  const mainSections = allCategories.filter((c) => c.group === 'main')
  const selectedCat = mainSections.find((c) => c.slug === resolvedCat) ?? allCategories.find((c) => c.slug === resolvedCat)

  const apiParams: TourCatalogParams = {
    cat: resolvedCat || undefined,
    country: country || undefined,
    from: dateFrom || undefined,
    to: dateTo || undefined,
    price: price || undefined,
    dur: dur || undefined,
    limit: PAGE,
  }
  const listQ = useInfiniteQuery({
    queryKey: ['tours', apiParams],
    queryFn: ({ pageParam }) => toursApi.list({ ...apiParams, offset: pageParam }),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, p) => n + p.items.length, 0)
      return loaded < last.total && last.items.length > 0 ? loaded : undefined
    },
    placeholderData: keepPreviousData,
  })

  const items = listQ.data?.pages.flatMap((p) => p.items) ?? []
  const total = listQ.data?.pages[0]?.total ?? 0
  const allTotal = totalQ.data?.total ?? mainSections.reduce((n, c) => n + (c.tour_count ?? 0), 0)
  const extraFilters = !!(country || dateFrom || dateTo || price || dur)
  const hasFilters = extraFilters || !!resolvedCat
  const activeFilterCount = [country, dateFrom, dateTo, price, dur].filter(Boolean).length

  const heading = selectedCat ? selectedCat.seo_title || selectedCat.name : TOURS_HEADING
  const description = selectedCat
    ? selectedCat.seo_description || `${selectedCat.name}: багатоденні збірні тури з українськомовними організаторами. Дати заїздів, ціни, програма по днях.`
    : TOURS_DESCRIPTION
  const path = resolvedCat ? `/tours?cat=${encodeURIComponent(resolvedCat)}` : '/tours'

  const pickCategory = (slug: string) => {
    update({ cat: slug === resolvedCat ? '' : slug })
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.setTimeout(() => listRef.current?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' }), 50)
  }

  useEffect(() => {
    if (!filtersOpen) return
    const prev = document.body.style.overflow
    const prevFocus = document.activeElement as HTMLElement | null
    document.body.style.overflow = 'hidden'
    const focusables = () =>
      Array.from(sheetRef.current?.querySelectorAll<HTMLElement>('button:not([disabled]), select:not([disabled]), input:not([disabled]), [href], [tabindex]:not([tabindex="-1"])') ?? [])
    focusables()[0]?.focus()
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setFiltersOpen(false)
        return
      }
      if (e.key === 'Tab' && sheetRef.current) {
        const list = focusables()
        if (!list.length) return
        const first = list[0]
        const last = list[list.length - 1]
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault()
          last.focus()
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault()
          first.focus()
        }
      }
    }
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', onKey)
      prevFocus?.focus()
    }
  }, [filtersOpen])

  const jsonLd = useMemo(() => {
    const scripts: Record<string, unknown>[] = []
    if (items.length) {
      scripts.push({
        '@context': 'https://schema.org',
        '@type': 'ItemList',
        name: heading,
        numberOfItems: total,
        itemListElement: items.slice(0, 24).map((t, i) => ({
          '@type': 'ListItem',
          position: i + 1,
          url: `/tour/${t.slug}`,
          name: t.title,
        })),
      })
    }
    const ratingCount = reviewsQ.data?.rating_count ?? 0
    const ratingAvg = reviewsQ.data?.rating_avg ?? 0
    if (ratingCount > 0 && ratingAvg > 0) {
      scripts.push({
        '@context': 'https://schema.org',
        '@type': 'Product',
        name: heading,
        aggregateRating: {
          '@type': 'AggregateRating',
          ratingValue: Number(ratingAvg.toFixed(1)),
          reviewCount: ratingCount,
          bestRating: 5,
          worstRating: 1,
        },
      })
    }
    return scripts.length ? scripts : undefined
  }, [heading, items, total, reviewsQ.data])

  if (categorySlug) {
    const next = new URLSearchParams(params)
    const resolvedFromPath = resolveTourCategorySlug(categorySlug)
    if (resolvedFromPath) next.set('cat', resolvedFromPath)
    else next.delete('cat')
    const q = next.toString()
    return <Navigate to={q ? `/tours?${q}` : '/tours'} replace />
  }

  return (
    <>
      <Seo
        title={pageTitle(heading)}
        description={description}
        path={path}
        noIndex={extraFilters || (!!selectedCat && total === 0 && !listQ.isFetching)}
        jsonLd={jsonLd}
      />
      <Breadcrumbs items={selectedCat ? [{ label: 'Тури', to: '/tours' }, { label: selectedCat.name }] : [{ label: 'Тури' }]} currentPath={path} />
      <div className="container-site px-4 py-5 md:px-5 md:py-8">
        <h1 className="section-title mb-2 text-[28px] leading-tight uppercase md:text-[32px]">{selectedCat ? selectedCat.name : TOURS_HEADING}</h1>
        <p className="mb-6 max-w-[760px] text-base text-muted md:mb-8">{description}</p>
        {selectedCat?.intro && <p className="mb-6 max-w-3xl whitespace-pre-line text-sm text-stone-700">{selectedCat.intro}</p>}

        {mainSections.length > 0 && (
          <section className="mb-6" aria-labelledby="tour-kinds-title">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <h2 id="tour-kinds-title" className="font-display text-lg font-bold">
                Види турів
              </h2>
              <button
                type="button"
                className={cn(
                  'inline-flex min-h-11 items-center rounded-full border px-4 py-2 text-sm font-semibold',
                  !resolvedCat ? 'border-ink bg-ink text-white' : 'border-border bg-white text-ink hover:border-teal',
                )}
                aria-pressed={!resolvedCat}
                onClick={() => pickCategory('')}
              >
                Усі тури · {allTotal}
              </button>
            </div>
            <ul className="grid grid-cols-2 gap-3 min-[900px]:grid-cols-4 min-[900px]:gap-5">
              {mainSections.map((c, i) => {
                const on = c.slug === resolvedCat
                const src = categoryImage(c)
                return (
                  <li key={c.slug}>
                    <button
                      type="button"
                      aria-pressed={on}
                      onClick={() => pickCategory(c.slug)}
                      className={cn(
                        'flex h-full min-h-11 w-full flex-col overflow-hidden rounded-[18px] border-2 bg-white p-2.5 text-left transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal',
                        on ? 'border-teal shadow-[0_0_0_2px_rgba(13,148,136,0.25)]' : 'border-transparent shadow-[0_2px_12px_rgba(0,0,0,0.06)] hover:border-teal/40',
                      )}
                    >
                      <span className="aspect-[16/10] w-full overflow-hidden rounded-xl bg-stone-100">
                        <img
                          src={resolveMediaUrl(src) || src}
                          alt=""
                          width={400}
                          height={250}
                          sizes="(max-width: 768px) 50vw, 25vw"
                          loading={i < 2 ? 'eager' : 'lazy'}
                          className="h-full w-full object-cover"
                        />
                      </span>
                      <span className="mt-2 text-[15px] font-bold leading-snug text-ink">{c.name}</span>
                      <span className="mt-0.5 text-[13px] font-medium text-stone-500">Турів: {c.tour_count ?? 0}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </section>
        )}

        <div className="mb-4 hidden rounded-[20px] bg-white p-4 shadow-[0_2px_12px_rgba(0,0,0,0.05)] min-[900px]:block">
          <div className="flex flex-wrap items-end gap-3">
            <FilterFields
              countries={countriesQ.data?.items ?? []}
              country={country}
              dateFrom={dateFrom}
              dateTo={dateTo}
              price={price}
              dur={dur}
              today={today}
              onChange={update}
            />
          </div>
        </div>

        <div className="mb-4 min-[900px]:hidden">
          <button type="button" className="btn-secondary w-full min-h-12" aria-expanded={filtersOpen} onClick={() => setFiltersOpen(true)}>
            Фільтри{activeFilterCount ? ` · ${activeFilterCount}` : ''}
          </button>
        </div>

        {filtersOpen && (
          <div className="fixed inset-0 z-50 min-[900px]:hidden" role="dialog" aria-modal="true" aria-labelledby="tour-filters-title">
            <button type="button" className="absolute inset-0 bg-ink/40" aria-label="Закрити" onClick={() => setFiltersOpen(false)} />
            <div
              ref={sheetRef}
              className="absolute inset-x-0 bottom-0 flex max-h-[90vh] flex-col rounded-t-[28px] bg-white shadow-[0_-12px_40px_rgba(0,0,0,0.15)]"
              style={{ paddingBottom: 'max(1rem, env(safe-area-inset-bottom))' }}
            >
              <div
                className="px-4 pt-2.5 pb-2"
                onTouchStart={(e) => { swipeStartY.current = e.touches[0]?.clientY ?? null }}
                onTouchEnd={(e) => {
                  const start = swipeStartY.current
                  const end = e.changedTouches[0]?.clientY
                  swipeStartY.current = null
                  if (start !== null && end !== undefined && end - start > 60) setFiltersOpen(false)
                }}
              >
                <div className="mx-auto mb-2 h-1 w-10 rounded-full bg-stone-300" aria-hidden />
                <div className="flex items-center justify-between">
                  <h2 id="tour-filters-title" className="font-display text-lg font-bold">
                    Фільтри
                  </h2>
                  <button type="button" className="flex h-11 w-11 items-center justify-center rounded-full bg-sand-100 text-xl" aria-label="Закрити" onClick={() => setFiltersOpen(false)}>
                    ×
                  </button>
                </div>
              </div>
              <div className="min-h-0 flex-1 overflow-y-auto px-4 py-2">
                <FilterFields
                  countries={countriesQ.data?.items ?? []}
                  country={country}
                  dateFrom={dateFrom}
                  dateTo={dateTo}
                  price={price}
                  dur={dur}
                  today={today}
                  onChange={update}
                  mobile
                />
              </div>
              <div className="flex gap-2 border-t border-divider px-4 pt-3">
                <button type="button" className="btn-secondary min-h-12 flex-1" onClick={() => { setParams({}, { replace: true }) }}>
                  Скинути
                </button>
                <button type="button" className="btn-primary min-h-12 flex-[2]" onClick={() => setFiltersOpen(false)}>
                  Показати {total} {plural(total, 'тур', 'тури', 'турів')}
                </button>
              </div>
            </div>
          </div>
        )}

        <section ref={listRef} className="scroll-mt-24">
          <div className="mb-3 flex flex-wrap items-end justify-between gap-2">
            <h2 className="font-display text-xl font-bold">{selectedCat ? selectedCat.name : 'Усі опубліковані тури'}</h2>
            <p className="text-sm text-muted" aria-live="polite">
              {listQ.isError ? '' : listQ.isFetching ? 'Пошук…' : `Знайдено: ${total} · спочатку нові`}
            </p>
          </div>

          <TourCardGrid>
            {items.map((t, i) => (
              <TourCard key={t.id} t={t} priority={i < 2} />
            ))}
          </TourCardGrid>

          {listQ.isError && <div className="card mt-2 text-sm text-red-600">Не вдалося завантажити тури. Оновіть сторінку трохи пізніше.</div>}

          {!listQ.isFetching && !listQ.isError && items.length === 0 && (
            <div className="card mt-2 space-y-2 text-sm text-stone-600">
              <p className="font-semibold text-ink">
                {hasFilters
                  ? 'За цими фільтрами турів немає'
                  : 'Тури зʼявляться тут, щойно організатори опублікують перші поїздки.'}
              </p>
              {hasFilters && <p>Спробуйте іншу країну, дати чи ціну.</p>}
              {hasFilters && (
                <button type="button" className="btn-secondary min-h-11 text-sm" onClick={() => setParams({}, { replace: true })}>
                  Показати всі тури
                </button>
              )}
            </div>
          )}

          {listQ.hasNextPage && (
            <div className="mt-6 text-center">
              <button type="button" className="btn-secondary min-h-12" disabled={listQ.isFetchingNextPage} onClick={() => void listQ.fetchNextPage()}>
                Показати ще
              </button>
            </div>
          )}
        </section>

        <TourReviewsBlock />

        <section className="mt-10 rounded-2xl bg-sand-50 p-4 text-sm text-stone-700 md:p-6">
          <h2 className="font-display text-lg font-bold">Організовуєте тури?</h2>
          <p className="mt-1">
            Розмістіть свій тур на Gaido: програма по днях, кілька заїздів, заявки та чат з мандрівниками в одному кабінеті.
          </p>
          <Link to="/account/tours" className="mt-3 inline-block font-medium text-teal hover:underline">
            Кабінет організатора →
          </Link>
        </section>
      </div>
    </>
  )
}

function FilterFields({
  countries,
  country,
  dateFrom,
  dateTo,
  price,
  dur,
  today,
  onChange,
  mobile,
}: {
  countries: { slug: string; name: string; tour_count: number }[]
  country: string
  dateFrom: string
  dateTo: string
  price: string
  dur: string
  today: string
  onChange: (patch: Record<string, string>) => void
  mobile?: boolean
}) {
  const field = 'block w-full text-sm'
  const input = 'input h-[52px] rounded-[14px] text-base md:text-sm'
  const countryField = (
    <label className={cn(field, mobile ? '' : 'min-w-40 flex-1')}>
      <span className="mb-1 block text-muted">Країна</span>
      <select className={input} value={country} onChange={(e) => onChange({ country: e.target.value })}>
        <option value="">Усі країни</option>
        {countries.map((c) => (
          <option key={c.slug} value={c.slug}>
            {c.name}
          </option>
        ))}
      </select>
    </label>
  )
  const priceField = (
    <label className={cn(field, mobile ? '' : 'w-40')}>
      <span className="mb-1 block text-muted">Ціна до</span>
      <select className={input} value={price} onChange={(e) => onChange({ price: e.target.value })}>
        {PRICE_OPTIONS.map((p) => (
          <option key={p.id} value={p.id}>
            {p.label}
          </option>
        ))}
      </select>
    </label>
  )
  const dates = (
    <>
      <label className={cn(field, mobile ? '' : 'w-44')}>
        <span className="mb-1 block text-muted">Дата заїзду з</span>
        <input className={input} type="date" min={today} value={dateFrom} onChange={(e) => onChange({ from: e.target.value })} />
      </label>
      <label className={cn(field, mobile ? '' : 'w-44')}>
        <span className="mb-1 block text-muted">по</span>
        <input className={input} type="date" min={dateFrom || today} value={dateTo} onChange={(e) => onChange({ to: e.target.value })} />
      </label>
    </>
  )
  const durField = (
    <label className={cn(field, mobile ? '' : 'min-w-40 flex-1')}>
      <span className="mb-1 block text-muted">Тривалість</span>
      <select className={input} value={dur} onChange={(e) => onChange({ dur: e.target.value })}>
        {DURATION_OPTIONS.map((p) => (
          <option key={p.id} value={p.id}>
            {p.label}
          </option>
        ))}
      </select>
    </label>
  )
  const reset = !mobile && (
    <button type="button" className="btn-secondary h-[52px] rounded-[14px] text-sm" onClick={() => onChange({ cat: '', country: '', from: '', to: '', price: '', dur: '' })}>
      Скинути фільтри
    </button>
  )
  if (mobile) {
    return (
      <div className="space-y-3">
        <div className="grid grid-cols-2 gap-3">
          {countryField}
          {priceField}
        </div>
        <div className="grid grid-cols-2 gap-3">{dates}</div>
        {durField}
      </div>
    )
  }
  return (
    <>
      {countryField}
      {dates}
      {priceField}
      {durField}
      {reset}
    </>
  )
}
