import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Helmet } from 'react-helmet-async'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/client'
import Breadcrumbs from '../components/Breadcrumbs'
import ExcursionCard, { ExcursionCardGrid } from '../components/ExcursionCard'
import { DateFilterStrip } from '../components/PublicDateCalendar'
import type { ExcursionItem } from '../components/excursionUi'
import { buildExcursionListingJsonLd } from '../lib/excursionListingSchema'
import { Seo } from '../lib/seo'
import { SEO_SEARCH_DESCRIPTION, SEO_SEARCH_HEADING } from '../lib/seoTemplates'
import { pageTitle } from '@gaido/site-urls/brand'

const PAGE_SIZE = 24

function buildPageHref(q: string, date: string, page: number) {
  const sp = new URLSearchParams()
  if (q) sp.set('q', q)
  if (date) sp.set('date', date)
  if (page > 1) sp.set('page', String(page))
  const s = sp.toString()
  return s ? `/search?${s}` : '/search'
}

export default function SearchPage() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const date = params.get('date') ?? ''
  const rawPage = Number(params.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage >= 1 ? Math.floor(rawPage) : 1
  const [input, setInput] = useState(q)

  useEffect(() => {
    setInput(q)
  }, [q])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const trimmed = input.trim()
      if (trimmed === q) return
      const next: Record<string, string> = {}
      if (trimmed) next.q = trimmed
      if (date) next.date = date
      // При зміні фільтра скидаємо на 1-шу сторінку.
      setParams(next, { replace: true })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [input, q, date, setParams])

  const offset = (page - 1) * PAGE_SIZE
  const queryParams: Record<string, string> = {
    limit: String(PAGE_SIZE),
    offset: String(offset),
  }
  if (q) queryParams.q = q
  if (date) queryParams.date = date

  const { data, isFetching } = useQuery({
    queryKey: ['excursions', q, date, page],
    queryFn: () =>
      catalogApi.excursions(queryParams) as Promise<{ items: ExcursionItem[]; total?: number; limit?: number; offset?: number }>,
    placeholderData: keepPreviousData,
  })

  const { data: countriesData } = useQuery({
    queryKey: ['countries-with-excursions'],
    queryFn: () => catalogApi.countriesWithExcursions(),
    staleTime: 60_000,
  })
  const countries = countriesData?.items ?? []

  const setDate = (value: string) => {
    const next: Record<string, string> = {}
    if (q) next.q = q
    if (value) next.date = value
    setParams(next, { replace: true })
  }

  const goToPage = (nextPage: number) => {
    const next: Record<string, string> = {}
    if (q) next.q = q
    if (date) next.date = date
    if (nextPage > 1) next.page = String(nextPage)
    setParams(next)
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  const items = data?.items ?? []
  const total = typeof data?.total === 'number' ? data.total : items.length
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  const listingJsonLd = useMemo(
    () =>
      buildExcursionListingJsonLd(items, {
        name: q ? `Екскурсії: ${q}` : 'Пошук екскурсій',
        description: SEO_SEARCH_DESCRIPTION,
      }),
    [items, q],
  )

  const pageNumbers = useMemo(() => {
    const pages: (number | 'dots')[] = []
    for (let i = 1; i <= totalPages; i++) {
      if (i === 1 || i === totalPages || Math.abs(i - page) <= 2) {
        pages.push(i)
      } else if (pages[pages.length - 1] !== 'dots') {
        pages.push('dots')
      }
    }
    return pages
  }, [page, totalPages])

  const canonicalPath = page > 1 ? `/search?page=${page}` : '/search'

  return (
    <>
      <Seo
        title={pageTitle(page > 1 ? `${SEO_SEARCH_HEADING} — сторінка ${page}` : SEO_SEARCH_HEADING)}
        description={SEO_SEARCH_DESCRIPTION}
        path={canonicalPath}
        noIndex={Boolean(q || date)}
        jsonLd={listingJsonLd.length > 0 ? listingJsonLd : undefined}
      />
      <Helmet>
        {page > 1 && <link rel="prev" href={`/svit${buildPageHref(q, date, page - 1)}`} />}
        {page < totalPages && <link rel="next" href={`/svit${buildPageHref(q, date, page + 1)}`} />}
      </Helmet>
      <Breadcrumbs items={[{ label: 'Пошук' }]} currentPath="/search" />
      <div className="container-site py-5 md:py-8">
        <h1 className="section-title mb-1 text-2xl md:text-[28px]">{SEO_SEARCH_HEADING}</h1>
        <p className="mb-4 text-sm text-muted md:mb-6 md:text-base">{SEO_SEARCH_DESCRIPTION}</p>
        <input
          className="input mb-4 max-w-xl md:mb-6"
          placeholder="Місто, тема, назва..."
          value={input}
          onChange={(e) => setInput(e.target.value)}
          autoComplete="off"
        />
        {countries.length > 0 && (
          <nav aria-label="Країни" className="mb-3 flex items-center gap-2">
            <span className="shrink-0 text-sm text-muted">Країни</span>
            <div className="flex min-w-0 gap-1.5 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
              {countries.map((c) => (
                <Link
                  key={c.id}
                  to={`/countries/${c.slug}`}
                  className="shrink-0 rounded-full border border-border bg-surface px-3 py-1 text-sm text-ink transition hover:border-teal hover:text-teal"
                >
                  {c.name}
                </Link>
              ))}
            </div>
          </nav>
        )}
        <div className="mb-6 md:mb-8">
          <DateFilterStrip
            selected={date || null}
            onSelect={(dateKey) => setDate(dateKey === date ? '' : dateKey)}
          />
        </div>
        {date && (
          <p className="mb-4 text-sm text-stone-600">
            Екскурсії на {new Date(`${date}T12:00:00`).toLocaleDateString('uk-UA', { day: 'numeric', month: 'long', year: 'numeric' })}
            {' · '}
            <button type="button" className="text-brand-700 hover:underline" onClick={() => setDate('')}>
              скинути дату
            </button>
          </p>
        )}
        <p className="mb-4 text-sm text-muted" aria-live="polite">
          {isFetching ? 'Пошук…' : `Знайдено екскурсій: ${total}${totalPages > 1 ? ` · сторінка ${page} з ${totalPages}` : ''}`}
        </p>
        <ExcursionCardGrid>
          {items.map((e, index) => (
            <ExcursionCard key={e.id} e={e} compact priority={index === 0} />
          ))}
        </ExcursionCardGrid>
        {!isFetching && items.length === 0 && (
          <p className="mt-4 text-muted">
            {date && q
              ? `За запитом «${q}» на обрану дату нічого не знайдено.`
              : date
                ? 'На обрану дату немає доступних екскурсій.'
                : q
                  ? `За запитом «${q}» нічого не знайдено.`
                  : 'Екскурсій не знайдено.'}
          </p>
        )}

        {totalPages > 1 && (
          <div className="mt-8 space-y-4">
            {page < totalPages && (
              <div className="text-center">
                <button type="button" className="btn-secondary" onClick={() => goToPage(page + 1)}>
                  Показати ще (сторінка {page + 1})
                </button>
              </div>
            )}
            <nav aria-label="Сторінки результатів" className="flex flex-wrap items-center justify-center gap-1.5">
              {page > 1 && (
                <Link
                  to={buildPageHref(q, date, page - 1)}
                  className="rounded-xl border border-border bg-surface px-3 py-1.5 text-sm text-ink transition hover:border-teal hover:text-teal"
                >
                  ← Попередня
                </Link>
              )}
              {pageNumbers.map((p, idx) =>
                p === 'dots' ? (
                  <span key={`dots-${idx}`} className="px-2 text-sm text-muted">
                    …
                  </span>
                ) : (
                  <Link
                    key={p}
                    to={buildPageHref(q, date, p)}
                    aria-current={p === page ? 'page' : undefined}
                    className={`min-w-9 rounded-xl border px-3 py-1.5 text-center text-sm font-medium transition ${
                      p === page
                        ? 'border-teal bg-teal text-white'
                        : 'border-border bg-surface text-ink hover:border-teal hover:text-teal'
                    }`}
                  >
                    {p}
                  </Link>
                ),
              )}
              {page < totalPages && (
                <Link
                  to={buildPageHref(q, date, page + 1)}
                  className="rounded-xl border border-border bg-surface px-3 py-1.5 text-sm text-ink transition hover:border-teal hover:text-teal"
                >
                  Наступна →
                </Link>
              )}
            </nav>
          </div>
        )}
      </div>
    </>
  )
}
