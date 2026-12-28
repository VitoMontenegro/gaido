import { useMemo, useRef } from 'react'
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { businessesApi } from '@gaido/api-client/api/businesses'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { seoApi, type SeoCrawlLink } from '@gaido/api-client/api/seo'
import type { BusinessListItem, BusinessSort } from '@gaido/api-client/api/types/businesses'
import { servicesUrl } from '@gaido/site-urls/site'
import { cn } from '@gaido/ui-primitives/cn'
import AddBusinessCta from '../components/catalog/AddBusinessCta'
import BusinessCard from '../components/catalog/BusinessCard'
import CatalogFaq from '../components/catalog/CatalogFaq'
import CatalogFilters from '../components/catalog/CatalogFilters'
import CatalogMapDialog from '../components/catalog/CatalogMapDialog'
import CategoryGrid from '../components/catalog/CategoryGrid'
import EmptyState from '../components/catalog/EmptyState'
import ServiceSearch, { type ServiceSearchValue } from '../components/catalog/ServiceSearch'
import { FOCUS_RING } from '../components/catalog/focusRing'
import Breadcrumbs from '../components/Breadcrumbs'
import { useLocation as useSavedLocation } from '../contexts/LocationContext'
import { findPlace, useCategories, useCategoryGroups, usePlaceOptions } from '../hooks/useCatalogOptions'
import { useGeoPoint } from '../hooks/useGeoPoint'
import { useScrollMemory } from '../hooks/useScrollMemory'
import {
  CATALOG_PATH,
  businessQuery,
  catalogHref,
  catalogPath,
  hasExtraFilters,
  legacyCatalogHref,
  readCatalogState,
  type CatalogState,
} from '../lib/catalogUrl'
import { plural } from '../lib/plural'
import { parseJsonLd, Seo } from '../lib/seo'
import NotFoundPage from './NotFoundPage'

/** Go додає цей абзац до порожніх сторінок; у каталозі його показує EmptyState. */
const EMPTY_PARAGRAPH = 'Поки що тут немає закладів'

const GRID = 'grid gap-4 md:grid-cols-2 xl:grid-cols-4'

/** Посилання на міста з crawl_body мають повну адресу; для SPA лишаємо шлях усередині розділу. */
function sectionPath(link: SeoCrawlLink): string {
  const root = servicesUrl('/').replace(/\/$/, '')
  const path = new URL(link.href, window.location.origin).pathname
  return path.startsWith(`${root}/`) ? path.slice(root.length) : '/'
}

export default function CatalogPage() {
  const route = useParams()
  const [params] = useSearchParams()
  const legacy = legacyCatalogHref(route, params)
  if (legacy) return <Navigate to={legacy} replace />
  return <Catalog state={readCatalogState(route, params)} />
}

function Catalog({ state }: { state: CatalogState }) {
  const navigate = useNavigate()
  const { state: historyState } = useLocation()
  const saved = useSavedLocation()
  const geo = useGeoPoint()
  const resultsRef = useRef<HTMLElement>(null)
  const isRoot = !state.category

  const pagePath = catalogPath(state.category, state.city)
  const metaPath = servicesUrl(pagePath).replace(/\/$/, '')
  const metaQuery = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    staleTime: 300_000,
  })
  const meta = metaQuery.data

  const categoriesQuery = useCategories()
  const categories = useMemo(() => categoriesQuery.data?.items ?? [], [categoriesQuery.data])
  const groupsQuery = useCategoryGroups()
  const groups = groupsQuery.data?.items ?? []
  // Група з однієї категорії живе на сторінці категорії, тому звіряємо адресу, а не лише slug.
  const group = groups.find((g) => g.slug === state.category && g.path === `/${state.category}`)
  const sectionName = group?.name ?? categories.find((c) => c.slug === state.category)?.name
  const icons = useMemo(() => new Map(categories.map((c) => [c.slug, c.icon])), [categories])

  const cityQuery = useQuery({
    queryKey: ['city', state.city],
    queryFn: () => catalogApi.city(state.city),
    enabled: Boolean(state.city),
    retry: false,
    staleTime: Infinity,
  })
  const places = usePlaceOptions()
  const place = findPlace(places.options, state.city, state.country)
  const cityName = place?.label ?? cityQuery.data?.name ?? (cityQuery.isError ? 'Невідоме місто' : '…')
  const placeName = state.city ? cityName : (place?.label ?? (places.loading ? '…' : state.country))

  const query = businessQuery(state, geo.point, Boolean(group))
  const list = useInfiniteQuery({
    queryKey: ['businesses', query],
    queryFn: ({ pageParam, signal }) => businessesApi.list(query, { offset: pageParam }, signal),
    initialPageParam: 0,
    // Поки не знаємо, група це чи категорія, запит був би помилковим.
    enabled: isRoot || !groupsQuery.isPending,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
    placeholderData: keepPreviousData,
    staleTime: 60_000,
    // Повернення з картки показує вже завантажені сторінки.
    gcTime: 30 * 60_000,
  })
  // Між сторінками каталог міг змінитися — той самий бізнес не показуємо двічі.
  const items = useMemo(() => {
    const byId = new Map<number, BusinessListItem>()
    for (const page of list.data?.pages ?? []) for (const item of page.items) if (!byId.has(item.id)) byId.set(item.id, item)
    return [...byId.values()]
  }, [list.data])
  const total = list.data?.pages.at(-1)?.total ?? 0

  // Поки невідомо, чи існує категорія, не показуємо «порожньо».
  const loading = list.isPending || (!isRoot && metaQuery.isPending)
  const refreshing = list.isPlaceholderData

  useScrollMemory({
    ready: !loading && !refreshing,
    pages: list.data?.pages.length,
    loadMore: list.hasNextPage && !list.isFetchNextPageError ? () => void list.fetchNextPage({ cancelRefetch: false }) : undefined,
  })

  if (meta?.found === false) return <NotFoundPage />

  const update = (patch: Partial<CatalogState>) => navigate(catalogHref({ ...state, ...patch }))
  const reset = () => navigate(CATALOG_PATH)
  const showResults = () => resultsRef.current?.scrollIntoView({ block: 'start' })

  const runSearch = ({ picked, category, ...value }: ServiceSearchValue) => {
    if (picked) saved.setCity(picked)
    update({ ...value, ...(category && { category }) })
    showResults()
  }

  const sortNearest = async () => {
    if (!(await geo.request())) return false
    update({ sort: 'nearest' })
    return true
  }
  const pickSort = (sort: BusinessSort) => (sort === 'nearest' ? void sortNearest() : update({ sort }))

  const openMap = () => navigate(catalogHref({ ...state, map: true }), { state: { catalogMap: true } })
  const closeMap = () => {
    // Мапу відкрили кнопкою — повертаємось, щоб «Назад» не відкривав її знову.
    if ((historyState as { catalogMap?: boolean } | null)?.catalogMap) navigate(-1)
    else navigate(catalogHref({ ...state, map: false }), { replace: true })
  }

  const search = (
    <>
      <ServiceSearch
        q={state.q}
        city={state.city}
        country={state.country}
        onSearch={runSearch}
        actions={
          <button
            type="button"
            className="vezu-btn vezu-btn--outline servis-search__btn whitespace-nowrap"
            disabled={geo.status === 'pending'}
            onClick={() => void sortNearest().then((ok) => ok && showResults())}
          >
            {geo.status === 'pending' ? 'Визначаємо…' : 'Поруч зі мною'}
          </button>
        }
      />
      {saved.citySlug && saved.cityName && !state.city && !state.country && (
        <p className="mt-3 text-sm text-muted">
          Раніше ви обирали:{' '}
          <button type="button" className={cn('link-accent rounded text-sm', FOCUS_RING)} onClick={() => update({ city: saved.citySlug })}>
            {saved.cityName}
          </button>
        </p>
      )}
    </>
  )

  const paragraphs = (meta?.crawl_body?.paragraphs ?? []).filter((p) => !p.startsWith(EMPTY_PARAGRAPH))
  const cityLinks = meta?.crawl_body?.sections?.find((s) => s.title === 'Міста')?.links ?? []
  // Якщо тексти не завантажилися, сторінка все одно має заголовок.
  const heading =
    meta?.crawl_body?.h1 ?? (metaQuery.isError ? [sectionName ?? 'Каталог послуг', !isRoot && state.city && cityName].filter(Boolean).join(' · ') : '')
  const filtered = hasExtraFilters(state)
  const changed = filtered || Boolean(state.category || state.city) || state.sort !== 'recommended'

  return (
    <>
      {meta && (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || pagePath}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      )}

      <Breadcrumbs
        schema={false}
        items={
          isRoot
            ? [{ label: 'Каталог' }]
            : [
                { label: 'Каталог', to: CATALOG_PATH },
                { label: sectionName ?? state.category, to: state.city ? catalogPath(state.category, '') : undefined },
                ...(state.city ? [{ label: cityName }] : []),
              ]
        }
      />
      <div className="container-site space-y-5 pt-8">
        <header className="max-w-3xl">
          {heading ? (
            <h1 className="section-title">{heading}</h1>
          ) : (
            <div className="h-9 w-72 max-w-full animate-pulse rounded bg-sand-100" role="status" aria-label="Завантаження" />
          )}
          {paragraphs[0] && <p className="mt-3 text-base text-muted">{paragraphs[0]}</p>}
        </header>
        <div>{search}</div>
      </div>

      <div className="container-site space-y-10 py-8 md:space-y-12 md:py-10">
        {/* Після пошуку одразу показуємо результати, а не сітку над ними. */}
        {isRoot && !changed && (
          <CategoryGrid
            categories={categories}
            loading={categoriesQuery.isPending}
            hrefFor={(slug) => catalogHref({ ...state, category: slug, map: false })}
          />
        )}

        <section key="results" ref={resultsRef} aria-labelledby="catalog-results" className="scroll-mt-20 space-y-5 md:scroll-mt-24">
          <CatalogFilters
            state={state}
            categories={categories}
            groups={groups}
            placeName={placeName}
            onChange={update}
            onSort={pickSort}
            onOpenMap={openMap}
          />

          {geo.status === 'error' && (
            <p className="rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink" role="alert">
              Не вдалося визначити ваше місце. Дозвольте доступ до геолокації в браузері або оберіть місто.
            </p>
          )}
          {state.sort === 'nearest' && !geo.point && geo.status !== 'error' && (
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink">
              <p>
                {state.city
                  ? 'Відстань рахуємо від центру міста.'
                  : 'Щоб упорядкувати бізнеси за відстанню, дозвольте визначити ваше місце.'}
              </p>
              <button type="button" className={cn('link-accent rounded text-sm', FOCUS_RING)} disabled={geo.status === 'pending'} onClick={() => void geo.request()}>
                {geo.status === 'pending' ? 'Визначаємо…' : 'Визначити моє місце'}
              </button>
            </div>
          )}

          <div className="flex min-h-10 flex-wrap items-center justify-between gap-3">
            <h2 id="catalog-results" className="section-title-sm" aria-live="polite">
              {loading ? 'Завантаження…' : list.isError && items.length === 0 ? 'Каталог' : `${total} ${plural(total, 'бізнес', 'бізнеси', 'бізнесів')}`}
            </h2>
            {changed && (
              <button type="button" className={cn('btn-ghost underline underline-offset-4', FOCUS_RING)} onClick={reset}>
                Скинути фільтри
              </button>
            )}
          </div>

          {loading ? (
            <div className={GRID} aria-hidden>
              {Array.from({ length: 8 }, (_, i) => (
                <div key={i} className="h-96 animate-pulse rounded-[28px] bg-sand-100" />
              ))}
            </div>
          ) : list.isError && items.length === 0 ? (
            <div className="rounded-[28px] border border-divider bg-surface px-5 py-12 text-center" role="alert">
              <p className="text-lg font-medium text-ink">Не вдалося завантажити каталог</p>
              <p className="mt-2 text-muted">Перевірте зʼєднання з інтернетом і спробуйте ще раз.</p>
              <button type="button" className={cn('btn-primary mt-6 px-5', FOCUS_RING)} onClick={() => void list.refetch()}>
                Спробувати ще раз
              </button>
            </div>
          ) : items.length === 0 ? (
            <EmptyState filtered={filtered} onReset={filtered ? reset : undefined} />
          ) : (
            <>
              <ul className={cn(GRID, 'transition-opacity', refreshing && 'opacity-50')} aria-busy={refreshing}>
                {items.map((item) => (
                  <li key={item.id}>
                    <BusinessCard item={item} icon={icons.get(item.category.slug)} />
                  </li>
                ))}
              </ul>
              {(list.hasNextPage || list.isFetchNextPageError) && (
                <div className="flex flex-col items-center gap-3 pt-2">
                  <p className="text-sm text-muted">Показано {items.length} з {total}</p>
                  {list.isFetchNextPageError && (
                    <p className="text-sm text-red-700" role="alert">Не вдалося завантажити ще. Спробуйте ще раз.</p>
                  )}
                  <button
                    type="button"
                    className={cn('btn-secondary min-h-12 min-w-56 px-5', FOCUS_RING)}
                    aria-disabled={list.isFetchingNextPage}
                    onClick={() => {
                      if (!list.isFetchingNextPage) void list.fetchNextPage()
                    }}
                  >
                    {list.isFetchingNextPage ? 'Завантажуємо…' : 'Показати ще'}
                  </button>
                </div>
              )}
            </>
          )}
        </section>

        <AddBusinessCta />

        {cityLinks.length > 0 && (
          <nav aria-labelledby="catalog-cities">
            <h2 id="catalog-cities" className="section-title-sm mb-4">Міста</h2>
            <ul className="flex flex-wrap gap-2">
              {cityLinks.map((link) => (
                <li key={link.href}>
                  <Link
                    to={sectionPath(link)}
                    className={cn('inline-flex min-h-10 items-center rounded-xl border border-border bg-surface px-3 text-base text-ink no-underline transition hover:bg-sand-100', FOCUS_RING)}
                  >
                    {link.label}
                  </Link>
                </li>
              ))}
            </ul>
          </nav>
        )}

        {paragraphs.slice(1).length > 0 && (
          <section className="max-w-3xl space-y-3 text-base text-muted">
            {paragraphs.slice(1).map((p) => (
              <p key={p}>{p}</p>
            ))}
          </section>
        )}

        <CatalogFaq items={meta?.crawl_body?.faq ?? []} />
      </div>

      {state.map && <CatalogMapDialog title={heading || 'Мапа'} query={query} onClose={closeMap} />}
    </>
  )
}
