import { useMemo } from 'react'
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { discoverApi } from '@gaido/api-client/api/discover'
import { jobsApi } from '@gaido/api-client/api/jobs'
import { seoApi } from '@gaido/api-client/api/seo'
import type { City } from '@gaido/api-client/api/types/catalog'
import type { Job } from '@gaido/api-client/api/types/jobs'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesUrl } from '@gaido/site-urls/site'
import { cn } from '@gaido/ui-primitives/cn'
import Breadcrumbs from '../components/Breadcrumbs'
import { FOCUS_RING } from '../components/catalog/focusRing'
import JobCard from '../components/jobs/JobCard'
import LocationPicker from '../components/location/LocationPicker'
import { jobListHref, readJobListState, type JobListState } from '../lib/jobs'
import { plural } from '../lib/plural'
import { parseJsonLd, Seo } from '../lib/seo'

const GRID = 'grid gap-4 md:grid-cols-2 xl:grid-cols-3'

export default function VacanciesPage() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const state = readJobListState(params)
  const filtered = Boolean(state.category || state.city)

  const categories = useQuery({ queryKey: ['categories'], queryFn: () => discoverApi.categories(), staleTime: 60_000 }).data?.items ?? []
  const cityQuery = useQuery({
    queryKey: ['city', state.city],
    queryFn: () => catalogApi.city(state.city),
    enabled: Boolean(state.city),
    retry: false,
    staleTime: Infinity,
  })

  const list = useInfiniteQuery({
    queryKey: ['jobs', state.category, state.city],
    queryFn: ({ pageParam, signal }) =>
      jobsApi.list({ category: state.category || undefined, city: state.city || undefined }, { offset: pageParam }, signal),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  })
  const items = useMemo(() => {
    const byId = new Map<number, Job>()
    for (const page of list.data?.pages ?? []) for (const job of page.items) byId.set(job.id, job)
    return [...byId.values()]
  }, [list.data])
  const total = list.data?.pages.at(-1)?.total ?? 0
  const refreshing = list.isPlaceholderData

  // Заголовок, опис, H1 і вступ ті самі, що в серверному HTML. Фільтри не мають
  // власних адрес для пошуковиків: canonical завжди веде на весь список.
  const metaPath = servicesUrl('/vakansii')
  const metaQuery = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    refetchOnMount: 'always',
  })
  const meta = metaQuery.data
  const heading = meta?.crawl_body?.h1 ?? (metaQuery.isError ? 'Вакансії' : '')
  const intro = meta?.crawl_body?.paragraphs ?? []

  const update = (patch: Partial<JobListState>) => navigate(jobListHref({ ...state, ...patch }))
  const reset = () => navigate(jobListHref({}))
  const knownCategory = categories.some((c) => c.slug === state.category)

  return (
    <>
      {meta ? (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || '/vakansii'}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      ) : (
        metaQuery.isError && <Seo title={pageTitle('Вакансії')} path="/vakansii" />
      )}
      <Breadcrumbs schema={false} items={[{ label: 'Вакансії' }]} />

      <div className="container-site space-y-6 py-8">
        <header className="max-w-3xl">
          <h1 className="section-title min-h-[1.2em]">{heading}</h1>
          {intro.map((text) => (
            <p key={text} className="mt-3 text-base text-muted">{text}</p>
          ))}
        </header>

        <div className="space-y-4 rounded-[28px] border border-divider bg-surface p-4 shadow-[0_2px_10px_rgba(0,0,0,0.04)] md:p-5">
          <label className="block space-y-1.5 sm:max-w-md">
            <span className="block text-sm font-medium text-ink">Категорія</span>
            <select className="input" value={knownCategory ? state.category : ''} onChange={(e) => update({ category: e.target.value })}>
              <option value="">Усі категорії</option>
              {categories.map((c) => (
                <option key={c.slug} value={c.slug}>{c.name}</option>
              ))}
            </select>
          </label>
          <LocationPicker value={state.city} onChange={(city: City | null) => update({ city: city?.slug ?? '' })} />
          {state.city && cityQuery.isError && <p className="text-sm text-muted">Такого міста не знайдено.</p>}
        </div>

        <section aria-labelledby="job-results" className="space-y-5">
          <div className="flex min-h-10 flex-wrap items-center justify-between gap-3">
            <h2 id="job-results" className="section-title-sm" aria-live="polite">
              {list.isPending
                ? 'Завантаження…'
                : list.isError && items.length === 0
                  ? 'Вакансії'
                  : `${total} ${plural(total, 'вакансія', 'вакансії', 'вакансій')}`}
            </h2>
            {filtered && (
              <button type="button" className={cn('btn-ghost underline underline-offset-4', FOCUS_RING)} onClick={reset}>
                Скинути фільтри
              </button>
            )}
          </div>

          {list.isPending ? (
            <div className={GRID} aria-hidden>
              {Array.from({ length: 6 }, (_, i) => (
                <div key={i} className="h-56 animate-pulse rounded-[28px] bg-sand-100" />
              ))}
            </div>
          ) : list.isError && items.length === 0 ? (
            <div className="rounded-[28px] border border-divider bg-surface px-5 py-12 text-center" role="alert">
              <p className="text-lg font-medium text-ink">Не вдалося завантажити вакансії</p>
              <p className="mt-2 text-muted">Перевірте зʼєднання з інтернетом і спробуйте ще раз.</p>
              <button type="button" className={cn('btn-primary mt-6 px-5', FOCUS_RING)} onClick={() => void list.refetch()}>
                Спробувати ще раз
              </button>
            </div>
          ) : items.length === 0 ? (
            <div className="rounded-[28px] border border-divider bg-surface px-5 py-12 text-center">
              <p className="mx-auto max-w-md text-lg font-medium text-ink">
                {filtered ? 'За цими умовами вакансій немає' : 'Поки що вакансій немає'}
              </p>
              <p className="mx-auto mt-2 max-w-md text-muted">Шукаєте працівника? Додайте вакансію у кабінеті свого бізнесу.</p>
              <div className="mt-6 flex flex-wrap justify-center gap-3">
                {filtered && (
                  <button type="button" className={cn('btn-secondary px-5', FOCUS_RING)} onClick={reset}>
                    Скинути фільтри
                  </button>
                )}
                <Link to="/account/provider#vakansii" className={cn('btn-primary px-5', FOCUS_RING)}>
                  Додати вакансію
                </Link>
              </div>
            </div>
          ) : (
            <>
              <ul className={cn(GRID, 'transition-opacity', refreshing && 'opacity-50')} aria-busy={refreshing}>
                {items.map((job) => (
                  <li key={job.id}>
                    <JobCard job={job} />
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
      </div>
    </>
  )
}
