import { useEffect, useMemo, useState } from 'react'
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { MagnifyingGlassIcon } from '@heroicons/react/24/outline'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { classifiedsApi } from '@gaido/api-client/api/classifieds'
import type { City } from '@gaido/api-client/api/types/catalog'
import type { Classified } from '@gaido/api-client/api/types/classifieds'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import Breadcrumbs from '../components/Breadcrumbs'
import EmptyState from '../components/catalog/EmptyState'
import { FOCUS_RING } from '../components/catalog/focusRing'
import ClassifiedCard from '../components/forum/ClassifiedCard'
import LocationPicker from '../components/location/LocationPicker'
import { usePageMeta } from '../hooks/usePageMeta'
import {
  FORUM_PATH,
  FORUM_RULES_PATH,
  FORUM_SEARCH_MAX,
  forumHref,
  NEW_CLASSIFIED_PATH,
  readForumState,
  rubricFromSlug,
  rubricLabel,
  rubricPath,
  RUBRICS,
  type ForumState,
} from '../lib/classifieds'
import { plural } from '../lib/plural'
import { parseJsonLd, Seo } from '../lib/seo'
import ForumNotFoundPage from './ForumNotFoundPage'

const GRID = 'grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4'

export default function ForumPage() {
  const { rubric: slug } = useParams()
  const [params] = useSearchParams()
  const rubric = slug ? rubricFromSlug(slug) : undefined
  if (slug && !rubric) return <ForumNotFoundPage />
  return <Forum state={readForumState(rubric, params)} />
}

function Forum({ state }: { state: ForumState }) {
  const navigate = useNavigate()
  const { data: me } = useMe()
  const filtered = Boolean(state.category || state.city || state.q)
  const [text, setText] = useState(state.q)
  useEffect(() => setText(state.q), [state.q])

  const categories = useQuery({ queryKey: ['classified-categories'], queryFn: () => classifiedsApi.categories(), staleTime: 300_000 }).data?.items ?? []
  const cityQuery = useQuery({
    queryKey: ['city', state.city],
    queryFn: () => catalogApi.city(state.city),
    enabled: Boolean(state.city),
    retry: false,
    staleTime: Infinity,
  })

  const query = { rubric: state.rubric, category: state.category || undefined, city: state.city || undefined, q: state.q || undefined }
  // Відповідь залежить від того, хто дивиться: «моє» та «я вже рекомендую».
  const list = useInfiniteQuery({
    queryKey: ['classifieds', me?.id ?? 0, query],
    queryFn: ({ pageParam, signal }) => classifiedsApi.list(query, { offset: pageParam }, signal),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  })
  const items = useMemo(() => {
    const byId = new Map<number, Classified>()
    for (const page of list.data?.pages ?? []) for (const item of page.items) if (!byId.has(item.id)) byId.set(item.id, item)
    return [...byId.values()]
  }, [list.data])
  const total = list.data?.pages.at(-1)?.total ?? 0
  const refreshing = list.isPlaceholderData

  const update = (patch: Partial<ForumState>) => navigate(forumHref({ ...state, ...patch }))
  const reset = () => navigate(rubricPath(state.rubric))
  const knownCategory = categories.some((c) => c.slug === state.category)
  const label = state.rubric ? rubricLabel(state.rubric) : 'Форум'
  // Тексти готує Go. Фільтри не мають власних адрес для пошуковиків: canonical веде на весь список.
  const metaQuery = usePageMeta(rubricPath(state.rubric))
  const meta = metaQuery.data
  const heading = meta?.crawl_body?.h1 ?? (metaQuery.isError ? label : '')
  const intro = meta?.crawl_body?.paragraphs ?? []
  const addHref = state.rubric ? `${NEW_CLASSIFIED_PATH}?rubric=${state.rubric}` : NEW_CLASSIFIED_PATH

  return (
    <>
      {meta ? (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || rubricPath(state.rubric)}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      ) : (
        metaQuery.isError && <Seo title={pageTitle(label)} path={rubricPath(state.rubric)} />
      )}
      <Breadcrumbs
        schema={false}
        items={state.rubric ? [{ label: 'Форум', to: FORUM_PATH }, { label }] : [{ label: 'Форум' }]}
      />

      <div className="container-site space-y-6 py-8">
        <header className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
          <div className="max-w-3xl">
            <h1 className="section-title min-h-[1.2em]">{heading}</h1>
            {intro.map((text) => (
              <p key={text} className="mt-3 text-base text-muted">{text}</p>
            ))}
            <p>
              <Link to={FORUM_RULES_PATH} className={cn('link-accent inline-flex min-h-11 items-center rounded', FOCUS_RING)}>Правила форуму</Link>
            </p>
          </div>
          <Link to={addHref} className={cn('btn-primary min-h-12 shrink-0 px-5 max-sm:w-full', FOCUS_RING)}>Додати оголошення</Link>
        </header>

        <nav aria-label="Рубрики">
          <ul className="flex flex-wrap gap-2">
            {[undefined, ...RUBRICS].map((value) => {
              const current = state.rubric === value
              return (
                <li key={value ?? 'all'}>
                  <Link
                    to={forumHref({ ...state, rubric: value })}
                    aria-current={current ? 'page' : undefined}
                    className={cn(current ? 'btn-primary' : 'btn-secondary', 'px-4 no-underline', FOCUS_RING)}
                  >
                    {value ? rubricLabel(value) : 'Усі'}
                  </Link>
                </li>
              )
            })}
          </ul>
        </nav>

        <div className="space-y-4 rounded-[28px] border border-divider bg-surface p-4 shadow-[0_2px_10px_rgba(0,0,0,0.04)] md:p-5">
          <form
            role="search"
            className="flex flex-col gap-3 sm:flex-row sm:items-end"
            onSubmit={(e) => {
              e.preventDefault()
              update({ q: text.trim() })
            }}
          >
            <label className="block min-w-0 flex-1 space-y-1.5">
              <span className="block text-sm font-medium text-ink">Пошук</span>
              <input type="search" name="q" className="input" placeholder="Наприклад, дитячий візок" maxLength={FORUM_SEARCH_MAX} enterKeyHint="search" value={text} onChange={(e) => setText(e.target.value)} />
            </label>
            <button type="submit" className={cn('btn-primary min-h-12 gap-2 px-5', FOCUS_RING)}>
              <MagnifyingGlassIcon className="h-5 w-5" aria-hidden />
              Знайти
            </button>
          </form>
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

        <section aria-labelledby="forum-results" className="space-y-5">
          <div className="flex min-h-10 flex-wrap items-center justify-between gap-3">
            <h2 id="forum-results" className="section-title-sm" aria-live="polite">
              {list.isPending
                ? 'Завантаження…'
                : list.isError && items.length === 0
                  ? 'Оголошення'
                  : `${total} ${plural(total, 'оголошення', 'оголошення', 'оголошень')}`}
            </h2>
            {filtered && (
              <button type="button" className={cn('btn-ghost underline underline-offset-4', FOCUS_RING)} onClick={reset}>
                Скинути фільтри
              </button>
            )}
          </div>

          {list.isPending ? (
            <div className={GRID} aria-hidden>
              {Array.from({ length: 8 }, (_, i) => (
                <div key={i} className="h-96 animate-pulse rounded-[28px] bg-sand-100" />
              ))}
            </div>
          ) : list.isError && items.length === 0 ? (
            <div className="rounded-[28px] border border-divider bg-surface px-5 py-12 text-center" role="alert">
              <p className="text-lg font-medium text-ink">Не вдалося завантажити оголошення</p>
              <p className="mt-2 text-muted">Перевірте зʼєднання з інтернетом і спробуйте ще раз.</p>
              <button type="button" className={cn('btn-primary mt-6 px-5', FOCUS_RING)} onClick={() => void list.refetch()}>
                Спробувати ще раз
              </button>
            </div>
          ) : items.length === 0 ? (
            <EmptyState
              filtered={filtered}
              onReset={filtered ? reset : undefined}
              title={filtered ? undefined : 'Поки що тут порожньо — додайте перше оголошення'}
              action={{ to: addHref, label: 'Додати оголошення' }}
            />
          ) : (
            <>
              <ul className={cn(GRID, 'transition-opacity', refreshing && 'opacity-50')} aria-busy={refreshing}>
                {items.map((item) => (
                  <li key={item.id}>
                    <ClassifiedCard item={item} />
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
