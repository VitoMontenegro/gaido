import { useEffect, useMemo, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { toursApi, type TourCatalogParams, type TourCategory } from '@gaido/api-client/api/tours'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { pageTitle } from '@gaido/site-urls/brand'
import Breadcrumbs from '../../components/Breadcrumbs'
import CatalogNotFound from '../../components/CatalogNotFound'
import TourCard, { TourCardGrid } from '../../components/tours/TourCard'
import { Seo } from '../../lib/seo'
import { cn } from '@gaido/ui-primitives/cn'

const PAGE = 24

/**
 * Групи категорій, що показуються рядками фільтрів у каталозі.
 * Категорії турів — лише 9 «Видів турів» (група main); вони показані окремим рядком-навігацією вгорі,
 * тому додаткових рядків фільтрів немає. Додайте код групи, якщо колись знадобляться інші фільтри.
 */
const CATALOG_FILTER_GROUPS: string[] = []

const DURATION_PRESETS = [
  { id: '2-3', label: '2–3 дні', min: '2', max: '3' },
  { id: '4-7', label: '4–7 днів', min: '4', max: '7' },
  { id: '8-14', label: '8–14 днів', min: '8', max: '14' },
  { id: '15+', label: '15+ днів', min: '15', max: '' },
] as const

const SORTS = [
  { id: '', label: 'Найближчі дати' },
  { id: 'price_asc', label: 'Спочатку дешевші' },
  { id: 'price_desc', label: 'Спочатку дорожчі' },
  { id: 'duration', label: 'Коротші спочатку' },
  { id: 'new', label: 'Нові' },
]

export const TOURS_HEADING = 'Тури українською'
export const TOURS_DESCRIPTION =
  'Багатоденні збірні тури з українськомовними організаторами: гори, море, йога, гастрономія, сімейні та авторські поїздки. Дати заїздів, ціни й програма по днях.'

function useDebounced<T>(value: T, ms = 300) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = window.setTimeout(() => setV(value), ms)
    return () => window.clearTimeout(t)
  }, [value, ms])
  return v
}

/** Каталог турів (/tours) і тематичні добірки (/tours/:categorySlug). */
export default function ToursCatalogPage() {
  const { categorySlug = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const [filtersOpen, setFiltersOpen] = useState(false)

  const q = params.get('q') ?? ''
  const [qInput, setQInput] = useState(q)
  const debouncedQ = useDebounced(qInput)
  useEffect(() => setQInput(q), [q])

  const selected = useMemo(() => (params.get('category') ?? '').split(',').filter(Boolean), [params])
  const country = params.get('country') ?? ''
  const dateFrom = params.get('date_from') ?? ''
  const dateTo = params.get('date_to') ?? ''
  const priceMin = params.get('price_min') ?? ''
  const priceMax = params.get('price_max') ?? ''
  const daysMin = params.get('days_min') ?? ''
  const daysMax = params.get('days_max') ?? ''
  const sort = params.get('sort') ?? ''

  const update = (patch: Record<string, string>) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(patch)) {
      if (v) next.set(k, v)
      else next.delete(k)
    }
    setParams(next, { replace: true })
  }

  useEffect(() => {
    if (debouncedQ.trim() !== q) update({ q: debouncedQ.trim() })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [debouncedQ])

  const categoriesQ = useQuery({ queryKey: ['tour-categories'], queryFn: () => toursApi.categories(), staleTime: 5 * 60_000 })
  const countriesQ = useQuery({ queryKey: ['tour-countries'], queryFn: () => toursApi.countries(), staleTime: 5 * 60_000 })
  const categoryQ = useQuery({
    queryKey: ['tour-category', categorySlug],
    queryFn: () => toursApi.category(categorySlug),
    enabled: !!categorySlug,
    retry: (_, err) => getApiErrorCode(err) !== 'NOT_FOUND',
  })

  const allCategories = categoriesQ.data?.items ?? []
  const groups = categoriesQ.data?.groups ?? []
  const fixed = categoryQ.data
  const effective = useMemo(() => {
    const list = new Set(selected)
    if (categorySlug) list.add(categorySlug)
    return [...list]
  }, [selected, categorySlug])

  const apiParams: TourCatalogParams = {
    q: q || undefined,
    category: effective,
    country: country || undefined,
    date_from: dateFrom || undefined,
    date_to: dateTo || undefined,
    price_min: priceMin || undefined,
    price_max: priceMax || undefined,
    days_min: daysMin || undefined,
    days_max: daysMax || undefined,
    sort: sort || undefined,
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

  if (categorySlug && categoryQ.isError) return <CatalogNotFound kind="excursion" />

  const items = listQ.data?.pages.flatMap((p) => p.items) ?? []
  const total = listQ.data?.pages[0]?.total ?? 0
  const hasFilters = !!(q || selected.length || country || dateFrom || dateTo || priceMin || priceMax || daysMin || daysMax || sort)
  const durationPreset = DURATION_PRESETS.find((p) => p.min === daysMin && p.max === daysMax)?.id ?? ''

  const heading = fixed ? fixed.seo_title || `${fixed.name} тури` : TOURS_HEADING
  const description = fixed
    ? fixed.seo_description || `${fixed.name}: багатоденні збірні тури з українськомовними організаторами. Дати заїздів, ціни, програма по днях.`
    : TOURS_DESCRIPTION
  const path = categorySlug ? `/tours/${categorySlug}` : '/tours'

  const toggleCategory = (slug: string) => {
    const set = new Set(selected)
    if (set.has(slug)) set.delete(slug)
    else set.add(slug)
    update({ category: [...set].join(',') })
  }

  const mainSections = allCategories.filter((c) => c.group === 'main')
  const collections = allCategories.filter((c) => (c.tour_count ?? 0) > 0 && c.group !== 'main')

  return (
    <>
      <Seo
        title={pageTitle(heading)}
        description={description}
        path={path}
        noIndex={hasFilters || (!!fixed && total === 0 && !listQ.isFetching)}
      />
      <Breadcrumbs
        items={fixed ? [{ label: 'Тури', to: '/tours' }, { label: fixed.name }] : [{ label: 'Тури' }]}
        currentPath={path}
      />
      <div className="container-site py-5 md:py-8">
        <h1 className="section-title mb-1 text-2xl md:text-[28px]">{heading}</h1>
        <p className="mb-4 max-w-3xl text-sm text-muted md:mb-6 md:text-base">{description}</p>
        {fixed?.intro && <p className="mb-6 max-w-3xl whitespace-pre-line text-sm text-stone-700">{fixed.intro}</p>}

        {mainSections.length > 0 && (
          <nav aria-label="Види турів" className="mb-6">
            <ul className="flex gap-2 overflow-x-auto pb-1 [-ms-overflow-style:none] [scrollbar-width:none] md:flex-wrap md:overflow-visible [&::-webkit-scrollbar]:hidden">
              <li className="shrink-0">
                <Link to="/tours" className={tile(!categorySlug)} aria-current={!categorySlug ? 'page' : undefined}>
                  Усі тури
                </Link>
              </li>
              {mainSections.map((c) => (
                <li key={c.slug} className="shrink-0">
                  <Link to={`/tours/${c.slug}`} className={tile(c.slug === categorySlug)} aria-current={c.slug === categorySlug ? 'page' : undefined}>
                    {c.name}
                    <span className="ml-1.5 text-xs opacity-70">{c.tour_count ?? 0}</span>
                  </Link>
                </li>
              ))}
            </ul>
          </nav>
        )}

        <div className="mb-4 grid gap-3 md:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]">
          <input
            className="input"
            placeholder="Куди, тема або назва тура…"
            value={qInput}
            onChange={(e) => setQInput(e.target.value)}
            aria-label="Пошук турів"
            autoComplete="off"
          />
          <select className="input" value={country} onChange={(e) => update({ country: e.target.value })} aria-label="Країна">
            <option value="">Усі напрямки</option>
            {(countriesQ.data?.items ?? []).map((c) => (
              <option key={c.slug} value={c.slug}>
                {c.name} ({c.tour_count})
              </option>
            ))}
          </select>
          <select className="input" value={sort} onChange={(e) => update({ sort: e.target.value })} aria-label="Сортування">
            {SORTS.map((s) => (
              <option key={s.id} value={s.id}>
                {s.label}
              </option>
            ))}
          </select>
        </div>

        <div className="mb-3 flex items-center justify-between md:hidden">
          <button
            type="button"
            className="btn-secondary text-sm"
            aria-expanded={filtersOpen}
            onClick={() => setFiltersOpen((v) => !v)}
          >
            {filtersOpen ? 'Сховати фільтри' : 'Фільтри'}
          </button>
        </div>

        <div className={cn('mb-4 flex-wrap items-end gap-3', filtersOpen ? 'flex' : 'hidden md:flex')}>
          <label className="text-sm">
            <span className="mb-1 block text-muted">Дати: з</span>
            <input className="input" type="date" value={dateFrom} onChange={(e) => update({ date_from: e.target.value })} />
          </label>
          <label className="text-sm">
            <span className="mb-1 block text-muted">по</span>
            <input className="input" type="date" value={dateTo} min={dateFrom || undefined} onChange={(e) => update({ date_to: e.target.value })} />
          </label>
          <label className="text-sm">
            <span className="mb-1 block text-muted">Ціна від</span>
            <input className="input w-28" inputMode="numeric" value={priceMin} onChange={(e) => update({ price_min: e.target.value.replace(/[^\d]/g, '') })} />
          </label>
          <label className="text-sm">
            <span className="mb-1 block text-muted">до</span>
            <input className="input w-28" inputMode="numeric" value={priceMax} onChange={(e) => update({ price_max: e.target.value.replace(/[^\d]/g, '') })} />
          </label>
          <div className="text-sm">
            <span className="mb-1 block text-muted">Тривалість</span>
            <div className="flex flex-wrap gap-1.5">
              {DURATION_PRESETS.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  className={chip(durationPreset === p.id)}
                  aria-pressed={durationPreset === p.id}
                  onClick={() =>
                    durationPreset === p.id ? update({ days_min: '', days_max: '' }) : update({ days_min: p.min, days_max: p.max })
                  }
                >
                  {p.label}
                </button>
              ))}
            </div>
          </div>
        </div>

        {groups.length > 0 && (
          <div className="mb-6 space-y-2">
            {groups.map((g) => {
              const cats = allCategories.filter((c) => c.group === g.code)
              // У фільтрах каталогу — лише «Тематика та заняття». «Види турів» — окремий рядок-навігація вгорі;
              // «Для кого», «Привід і сезон», «Формат» прибрано з фільтрів (категорії лишаються в картці тура
              // й у тематичних добірках /tours/{категорія}).
              if (cats.length === 0 || !CATALOG_FILTER_GROUPS.includes(g.code)) return null
              return (
                <div key={g.code} className="flex items-start gap-2">
                  <span className="mt-1.5 w-36 shrink-0 text-xs text-muted">{g.label}</span>
                  <div className="flex flex-wrap gap-1.5">
                    {cats.map((c) => {
                      const locked = c.slug === categorySlug
                      const on = locked || selected.includes(c.slug)
                      return (
                        <button
                          key={c.slug}
                          type="button"
                          className={chip(on)}
                          aria-pressed={on}
                          disabled={locked}
                          onClick={() => toggleCategory(c.slug)}
                        >
                          {c.name}
                        </button>
                      )
                    })}
                  </div>
                </div>
              )
            })}
          </div>
        )}

        {hasFilters && (
          <button type="button" className="mb-4 text-sm text-brand-700 hover:underline" onClick={() => { setQInput(''); setParams({}, { replace: true }) }}>
            Скинути фільтри
          </button>
        )}

        <p className="mb-3 text-sm text-muted" aria-live="polite">
          {listQ.isError ? '' : listQ.isFetching ? 'Пошук…' : `Знайдено турів: ${total}`}
        </p>

        <TourCardGrid>
          {items.map((t, i) => (
            <TourCard key={t.id} t={t} priority={i === 0} />
          ))}
        </TourCardGrid>

        {listQ.isError && <div className="card mt-2 text-sm text-red-600">Не вдалося завантажити тури. Оновіть сторінку трохи пізніше.</div>}

        {!listQ.isFetching && !listQ.isError && items.length === 0 && (
          <div className="card mt-2 text-sm text-stone-600">
            {hasFilters || categorySlug
              ? 'За обраними умовами турів поки немає. Спробуйте змінити дати чи фільтри.'
              : 'Тури зʼявляться тут, щойно організатори опублікують перші поїздки.'}
          </div>
        )}

        {listQ.hasNextPage && (
          <div className="mt-6 text-center">
            <button type="button" className="btn-secondary" disabled={listQ.isFetchingNextPage} onClick={() => void listQ.fetchNextPage()}>
              Показати ще
            </button>
          </div>
        )}

        {collections.length > 0 && (
          <section className="mt-10">
            <h2 className="font-display text-xl font-bold">Тематичні добірки</h2>
            <CollectionsGrid categories={collections} current={categorySlug} groupsLabel={groups} />
          </section>
        )}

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

function tile(on: boolean) {
  return cn(
    'inline-flex min-h-11 items-center rounded-2xl border px-4 py-2 text-sm font-medium transition',
    on ? 'border-ink bg-ink text-white' : 'border-border bg-surface text-ink hover:border-teal hover:text-teal',
  )
}

function chip(on: boolean) {
  return cn(
    'rounded-full border px-3 py-1 text-sm transition disabled:cursor-default',
    on ? 'border-teal bg-teal text-white' : 'border-border bg-surface text-ink hover:border-teal hover:text-teal',
  )
}

function CollectionsGrid({
  categories,
  current,
  groupsLabel,
}: {
  categories: TourCategory[]
  current: string
  groupsLabel: { code: string; label: string }[]
}) {
  const label = (code: string) => groupsLabel.find((g) => g.code === code)?.label ?? ''
  return (
    <ul className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
      {categories
        .filter((c) => c.slug !== current)
        .map((c) => (
          <li key={c.slug}>
            <Link to={`/tours/${c.slug}`} className="card flex h-full items-center justify-between gap-3 hover:bg-sand-50">
              <div>
                <p className="font-medium">{c.name}</p>
                <p className="text-xs text-stone-500">
                  {label(c.group)} · {c.tour_count}
                </p>
              </div>
              <span aria-hidden>→</span>
            </Link>
          </li>
        ))}
    </ul>
  )
}
