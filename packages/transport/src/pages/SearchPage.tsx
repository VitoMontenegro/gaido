import { useEffect, useState } from 'react'
import { useLocation, useSearchParams } from 'react-router-dom'
import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import { pageTitle } from '@gaido/site-urls/brand'
import PopularDirections from '../components/PopularDirections'
import SearchFilters from '../components/search/SearchFilters'
import SearchForm from '../components/search/SearchForm'
import TripCard from '../components/TripCard'
import { Seo } from '../lib/seo'
import { apiParams, buildSearch, parseSearch, ridePath, validateSearch, type SearchErrors, type SearchState } from '../lib/searchParams'
import { kyivToday } from '../lib/tripFormat'

const NOTE = 'rounded-3xl bg-surface p-5 shadow-[0_6px_28px_rgba(21,61,71,0.08)]'

const scrollKey = (search: string) => `vezu-search-scroll:${search}`

/** Помилка поля з відповіді сервера (details.field), наприклад минула дата в місті посадки. */
function serverFieldError(error: unknown): SearchErrors {
  if (!(error instanceof ApiClientError)) return {}
  const field = (error.details as { field?: string } | undefined)?.field
  return field ? { [field]: error.message } : {}
}

export default function SearchPage() {
  const [params, setParams] = useSearchParams()
  const { search } = useLocation()
  const state = parseSearch(params)
  const query = buildSearch(state).toString()

  const [draft, setDraft] = useState(state)
  const [submitted, setSubmitted] = useState(false)
  useEffect(() => {
    setDraft(parseSearch(new URLSearchParams(query)))
    setSubmitted(false)
  }, [query])

  // Неповна адреса (старе посилання без дати) лише заповнює форму.
  const invalid = validateSearch(state, kyivToday())
  const hasRoute = Boolean(state.from && state.to)
  const ready = Object.keys(invalid).length === 0

  const results = useInfiniteQuery({
    queryKey: ['transport-segment-search', query],
    queryFn: ({ pageParam }) => transportApi.searchSegments(apiParams(state, pageParam)),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length && loaded < last.total ? loaded : undefined
    },
    enabled: ready,
    // Щоб після повернення з картки були ті самі сторінки.
    gcTime: 30 * 60_000,
    // Під час зміни фільтрів того самого пошуку список не блимає.
    placeholderData: (previous, previousQuery) => {
      const before = parseSearch(new URLSearchParams(String(previousQuery?.queryKey[1] ?? '')))
      return before.from === state.from && before.to === state.to && before.date === state.date ? previous : undefined
    },
    retry: (count, error) => !(error instanceof ApiClientError && error.code === 'VALIDATION') && count < 1,
  })

  const fromCity = useQuery({ queryKey: ['city-by-id', state.from], queryFn: () => catalogApi.cityById(state.from!), enabled: hasRoute })
  const toCity = useQuery({ queryKey: ['city-by-id', state.to], queryFn: () => catalogApi.cityById(state.to!), enabled: hasRoute })

  const items = results.data?.pages.flatMap((page) => page.items) ?? []
  const total = results.data?.pages[0]?.total ?? 0
  const carriers = results.data?.pages[0]?.carriers ?? []
  const loaded = items.length > 0

  // Позиція прокрутки запамʼятовується при переході з картки й відновлюється один раз.
  useEffect(() => {
    if (!loaded) return
    let top: string | null = null
    try {
      top = sessionStorage.getItem(scrollKey(search))
    } catch {
      return
    }
    if (top === null) return
    const frame = requestAnimationFrame(() => {
      sessionStorage.removeItem(scrollKey(search))
      window.scrollTo(0, Number(top))
    })
    return () => cancelAnimationFrame(frame)
  }, [loaded, search])

  const rememberScroll = () => {
    try {
      sessionStorage.setItem(scrollKey(search), String(window.scrollY))
    } catch {
      // Без сховища повернення лише не відновить позицію.
    }
  }

  const apply = (next: SearchState, replace: boolean) => setParams(buildSearch(next), { replace })

  const submit = () => {
    setSubmitted(true)
    if (Object.keys(validateSearch(draft, kyivToday())).length) return
    // Перевізник із попереднього маршруту чи дати тут може не їздити.
    const sameTrip = draft.from === state.from && draft.to === state.to && draft.date === state.date
    const next = { ...draft, provider: sameTrip ? draft.provider : undefined }
    if (buildSearch(next).toString() === query) void results.refetch()
    else apply(next, false)
  }

  const serverErrors = serverFieldError(results.error)
  // Адреса з помилкою (стара дата, однакові міста) пояснює її одразу; порожні поля — лише після «Знайти».
  const urlErrors: SearchErrors = hasRoute ? invalid : {}
  const errors = submitted ? validateSearch(draft, kyivToday()) : { ...urlErrors, ...serverErrors }

  const filtered = Boolean(state.departFrom || state.departTo || state.transfers || state.provider)
  const resetFilters = () => apply({ ...state, departFrom: '', departTo: '', transfers: '', provider: undefined }, true)

  return (
    <>
      <Seo
        title={pageTitle('Пошук перевізника')}
        description="Пошук перевізника за містом посадки, містом висадки та датою: міжнародні рейси для українців."
        path="/search"
      />
      <div className="container-site space-y-6 py-8 md:py-10">
        <h1 className="font-display text-[clamp(1.75rem,6vw,3.5rem)] font-bold leading-tight text-ink">Пошук перевізника</h1>

        <SearchForm value={draft} errors={errors} onChange={(patch) => setDraft((d) => ({ ...d, ...patch }))} onSubmit={submit} />

        {!ready ? (
          <>
            <p className={NOTE}>Оберіть міста, дату та кількість пасажирів і натисніть «Знайти».</p>
            <PopularDirections />
          </>
        ) : (
          <section className="space-y-4" aria-labelledby="search-results">
            <div className="flex flex-col gap-4 xl:flex-row xl:items-end xl:justify-between">
              <h2 id="search-results" className="min-w-0 text-[clamp(1.5rem,4vw,2.25rem)] font-bold normal-case [overflow-wrap:anywhere]">
                {fromCity.data && toCity.data ? `${fromCity.data.name} → ${toCity.data.name}` : 'Результати пошуку'}
              </h2>
              <SearchFilters value={state} carriers={carriers} onChange={(patch) => apply({ ...state, ...patch }, true)} />
            </div>

            <p className="sr-only" role="status">
              {results.isFetching ? 'Завантаження…' : results.isSuccess ? `Знайдено рейсів: ${total}` : ''}
            </p>

            {results.isPending ? (
              <p className={NOTE}>Завантаження…</p>
            ) : results.isError && !loaded ? (
              <div className={`${NOTE} space-y-3`} role="alert">
                <p>{Object.keys(serverErrors).length ? formatApiError(results.error) : 'Не вдалося виконати пошук. Перевірте зʼєднання та спробуйте ще раз.'}</p>
                <button type="button" className="vezu-btn vezu-focus vezu-btn--primary px-6" onClick={() => void results.refetch()}>
                  Повторити пошук
                </button>
              </div>
            ) : !loaded ? (
              <div className={`${NOTE} space-y-3`}>
                <p className="text-xl font-bold">Рейсів не знайдено</p>
                <div className="flex flex-col gap-3 sm:flex-row">
                  <button
                    type="button"
                    className="vezu-btn vezu-focus vezu-btn--primary px-6"
                    onClick={() => document.getElementById('search-date')?.focus()}
                  >
                    Змінити дату
                  </button>
                  {filtered && (
                    <button type="button" className="vezu-btn vezu-focus vezu-btn--outline px-6" onClick={resetFilters}>
                      Скинути фільтри
                    </button>
                  )}
                </div>
              </div>
            ) : (
              <>
                <ul className={`space-y-4 ${results.isPlaceholderData ? 'opacity-60' : ''}`}>
                  {items.map((item) => (
                    <li key={`${item.departure_id}-${item.segment.from_stop_id}-${item.segment.to_stop_id}`}>
                      <TripCard item={item} link={{ to: ridePath(item, state.passengers), state: { search }, onClick: rememberScroll }} />
                    </li>
                  ))}
                </ul>
                {results.hasNextPage && (
                  <div className="flex justify-center">
                    <button
                      type="button"
                      className="vezu-btn vezu-focus vezu-btn--outline px-8"
                      disabled={results.isFetchingNextPage}
                      onClick={() => void results.fetchNextPage()}
                    >
                      {results.isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}
                    </button>
                  </div>
                )}
                {results.isFetchNextPageError && (
                  <p className="text-center text-sm text-red-700" role="alert">
                    Не вдалося завантажити наступні рейси. Спробуйте ще раз.
                  </p>
                )}
              </>
            )}
          </section>
        )}
      </div>
    </>
  )
}
