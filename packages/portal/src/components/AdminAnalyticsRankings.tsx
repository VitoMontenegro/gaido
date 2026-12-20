import { useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { adminApi, type AdminAnalyticsEventRow } from '@gaido/api-client/api/admin'
import { guidesUrl } from '@gaido/site-urls/site'

const PERIODS = [
  { days: 7, label: '7 днів' },
  { days: 28, label: '28 днів' },
  { days: 90, label: '90 днів' },
  { days: 365, label: 'Рік' },
] as const

type RankTab = 'countries' | 'cities' | 'guides' | 'events'
type GuideSort = 'clicks' | 'views'
type EventScope = 'all' | 'countries' | 'cities' | 'guides' | 'clicks'

type DrillFilter = {
  label: string
  country_id?: number
  city_id?: number
  guide_id?: number
  scope?: EventScope
}

function formatEventLabel(ev: AdminAnalyticsEventRow): string {
  switch (ev.event_type) {
    case 'country_view':
      return 'Перегляд країни'
    case 'city_view':
      return 'Перегляд міста'
    case 'country_click':
      return 'Клік по країні'
    case 'city_click':
      return 'Клік по місту'
    case 'guide_card_click':
      return 'Клік по картці гіда'
    case 'profile_view':
      return 'Перегляд профілю гіда'
    case 'excursion_view':
      return 'Перегляд екскурсії'
    case 'contact_click':
      return ev.contact_type ? `Клік по контакту (${ev.contact_type})` : 'Клік по контакту'
    default:
      return ev.event_type
  }
}

function formatEventTime(iso: string): string {
  try {
    const d = new Date(iso)
    return d.toLocaleString('uk-UA', {
      day: '2-digit',
      month: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return iso
  }
}

function formatVisitorLocation(ev: AdminAnalyticsEventRow): string {
  const parts = [ev.visitor_country, ev.visitor_city].filter(Boolean)
  return parts.length > 0 ? parts.join(', ') : '—'
}

export default function AdminAnalyticsRankings() {
  const [days, setDays] = useState<number>(28)
  const [rankTab, setRankTab] = useState<RankTab>('countries')
  const [guideSort, setGuideSort] = useState<GuideSort>('clicks')
  const [eventScope, setEventScope] = useState<EventScope>('all')
  const [drillFilter, setDrillFilter] = useState<DrillFilter | null>(null)
  const tableRef = useRef<HTMLDivElement | null>(null)

  const { data, isLoading, isError } = useQuery({
    queryKey: ['admin-analytics-rankings', days],
    queryFn: () => adminApi.analyticsRankings(days),
    staleTime: 60_000,
  })

  const eventsQuery = useQuery({
    queryKey: [
      'admin-analytics-events',
      days,
      drillFilter?.scope ?? eventScope,
      drillFilter?.country_id ?? 0,
      drillFilter?.city_id ?? 0,
      drillFilter?.guide_id ?? 0,
    ],
    queryFn: () =>
      adminApi.analyticsEvents({
        days,
        scope: drillFilter?.scope ?? eventScope,
        country_id: drillFilter?.country_id,
        city_id: drillFilter?.city_id,
        guide_id: drillFilter?.guide_id,
      }),
    enabled: rankTab === 'events',
    staleTime: 30_000,
  })

  const sortedGuides = useMemo(() => {
    if (!data?.guides) return []
    const list = [...data.guides]
    if (guideSort === 'views') {
      list.sort((a, b) => (b.profile_views + b.excursion_views) - (a.profile_views + a.excursion_views) || b.total_clicks - a.total_clicks)
    } else {
      list.sort((a, b) => b.total_clicks - a.total_clicks || (b.profile_views + b.excursion_views) - (a.profile_views + a.excursion_views))
    }
    return list
  }, [data?.guides, guideSort])

  function focusTab(nextTab: RankTab, nextGuideSort?: GuideSort) {
    setRankTab(nextTab)
    if (nextGuideSort) setGuideSort(nextGuideSort)
    if (nextTab !== 'events') setDrillFilter(null)
    setTimeout(() => {
      tableRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
    }, 20)
  }

  function openDrillDown(filter: DrillFilter) {
    setDrillFilter(filter)
    setEventScope(filter.scope ?? 'all')
    setRankTab('events')
    setTimeout(() => {
      tableRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
    }, 20)
  }

  return (
    <section className="card space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-lg font-bold text-ink">Рейтинг переходів і кліків</h2>
          <p className="mt-0.5 text-xs text-stone-500">
            Тільки реальні відвідувачі — перегляди та кліки адміністраторів, модераторів, власників профілів і ботів виключено.
            {data ? ` Період: ${data.from} — ${data.to} (UTC).` : ''}
          </p>
        </div>
        <div className="flex flex-wrap gap-1.5">
          {PERIODS.map((p) => (
            <button
              key={p.days}
              type="button"
              className={days === p.days ? 'btn-primary px-3 py-1 text-xs' : 'btn-secondary px-3 py-1 text-xs'}
              onClick={() => setDays(p.days)}
            >
              {p.label}
            </button>
          ))}
        </div>
      </div>

      {data && (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <button
            type="button"
            onClick={() => focusTab('countries')}
            className={`rounded-xl border p-3 text-left transition hover:border-teal hover:shadow-sm ${
              rankTab === 'countries' ? 'border-teal bg-teal/5 ring-1 ring-teal/30' : 'border-border bg-sand-50/60'
            }`}
          >
            <p className="text-xs text-stone-500">Перегляди країн</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.country_views}</p>
            <p className="mt-1 text-[11px] font-medium text-teal">Відкрити рейтинг →</p>
          </button>

          <button
            type="button"
            onClick={() => focusTab('cities')}
            className={`rounded-xl border p-3 text-left transition hover:border-teal hover:shadow-sm ${
              rankTab === 'cities' ? 'border-teal bg-teal/5 ring-1 ring-teal/30' : 'border-border bg-sand-50/60'
            }`}
          >
            <p className="text-xs text-stone-500">Перегляди міст</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.city_views}</p>
            <p className="mt-1 text-[11px] font-medium text-teal">Відкрити рейтинг →</p>
          </button>

          <button
            type="button"
            onClick={() => focusTab('guides', 'views')}
            className={`rounded-xl border p-3 text-left transition hover:border-teal hover:shadow-sm ${
              rankTab === 'guides' && guideSort === 'views' ? 'border-teal bg-teal/5 ring-1 ring-teal/30' : 'border-border bg-sand-50/60'
            }`}
          >
            <p className="text-xs text-stone-500">Візити гідів/екскурсій</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.guide_profile_views}</p>
            <p className="mt-1 text-[11px] font-medium text-teal">Список за візитами →</p>
          </button>

          <button
            type="button"
            onClick={() => focusTab('guides', 'clicks')}
            className={`rounded-xl border p-3 text-left transition hover:border-teal hover:shadow-sm ${
              rankTab === 'guides' && guideSort === 'clicks' ? 'border-teal bg-teal/15 ring-1 ring-teal/40' : 'border-border bg-teal/10'
            }`}
          >
            <p className="text-xs text-teal-dark">Кліки по гідах</p>
            <p className="mt-1 font-display text-2xl font-bold text-teal">{data.summary.guide_clicks}</p>
            <p className="mt-1 text-[11px] font-medium text-teal-dark">Список за кліками →</p>
          </button>
        </div>
      )}

      <div ref={tableRef} className="flex flex-wrap items-center justify-between gap-2 border-b border-divider pb-3">
        <div className="flex flex-wrap gap-2">
          {(
            [
              ['countries', `Країни (${data?.countries.length ?? 0})`],
              ['cities', `Міста (${data?.cities.length ?? 0})`],
              ['guides', `Гіди (${data?.guides.length ?? 0})`],
              ['events', 'Детальний журнал'],
            ] as const
          ).map(([id, label]) => (
            <button
              key={id}
              type="button"
              className={rankTab === id ? 'rounded-xl bg-ink px-3 py-1.5 text-sm font-medium text-white' : 'rounded-xl border border-border px-3 py-1.5 text-sm text-ink hover:bg-sand-50'}
              onClick={() => {
                setRankTab(id)
                if (id !== 'events') setDrillFilter(null)
              }}
            >
              {label}
            </button>
          ))}
        </div>

        {rankTab === 'guides' && (
          <div className="flex items-center gap-1.5 text-xs">
            <span className="text-stone-500">Сортування:</span>
            <button
              type="button"
              onClick={() => setGuideSort('clicks')}
              className={guideSort === 'clicks' ? 'rounded-lg bg-teal px-2.5 py-1 font-medium text-white' : 'rounded-lg border border-border px-2.5 py-1 text-stone-600'}
            >
              За кліками
            </button>
            <button
              type="button"
              onClick={() => setGuideSort('views')}
              className={guideSort === 'views' ? 'rounded-lg bg-teal px-2.5 py-1 font-medium text-white' : 'rounded-lg border border-border px-2.5 py-1 text-stone-600'}
            >
              За переглядами
            </button>
          </div>
        )}
      </div>

      {isLoading && <p className="text-sm text-stone-500">Завантаження рейтингу…</p>}
      {isError && <p className="text-sm text-red-600">Не вдалося завантажити рейтинг переходів.</p>}

      {data && rankTab === 'countries' && (
        data.countries.length === 0 ? (
          <p className="text-sm text-stone-500">За обраний період ще немає даних по країнах.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-divider text-xs text-stone-500">
                  <th className="py-2 pr-3">#</th>
                  <th className="py-2 pr-3">Країна</th>
                  <th className="py-2 pr-3 text-right">Перегляди</th>
                  <th className="py-2 pr-3 text-right">Кліки</th>
                  <th className="py-2 pr-3 text-right">Унікальні сесії</th>
                  <th className="py-2 pr-3 text-right">Усього</th>
                  <th className="py-2 text-right">Звіт</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {data.countries.map((c, idx) => (
                  <tr key={c.country_id} className="hover:bg-sand-50/50">
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/countries/${c.country_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {c.country_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.clicks}</td>
                    <td className="py-2 pr-3 text-right tabular-nums text-stone-500">{c.unique_sessions}</td>
                    <td className="py-2 pr-3 text-right font-semibold tabular-nums">{c.total_actions}</td>
                    <td className="py-2 text-right">
                      <button
                        type="button"
                        onClick={() => openDrillDown({ label: `Країна: ${c.country_name}`, country_id: c.country_id })}
                        className="rounded-lg border border-border px-2.5 py-1 text-xs font-medium text-teal hover:border-teal hover:bg-teal/5"
                      >
                        Детальніше
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {data && rankTab === 'cities' && (
        data.cities.length === 0 ? (
          <p className="text-sm text-stone-500">За обраний період ще немає даних по містах.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-divider text-xs text-stone-500">
                  <th className="py-2 pr-3">#</th>
                  <th className="py-2 pr-3">Місто</th>
                  <th className="py-2 pr-3">Країна</th>
                  <th className="py-2 pr-3 text-right">Перегляди</th>
                  <th className="py-2 pr-3 text-right">Кліки</th>
                  <th className="py-2 pr-3 text-right">Усього</th>
                  <th className="py-2 text-right">Звіт</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {data.cities.map((c, idx) => (
                  <tr key={c.city_id} className="hover:bg-sand-50/50">
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/city/${c.city_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {c.city_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-stone-600">{c.country_name}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.clicks}</td>
                    <td className="py-2 pr-3 text-right font-semibold tabular-nums">{c.total_actions}</td>
                    <td className="py-2 text-right">
                      <button
                        type="button"
                        onClick={() => openDrillDown({ label: `Місто: ${c.city_name}`, city_id: c.city_id })}
                        className="rounded-lg border border-border px-2.5 py-1 text-xs font-medium text-teal hover:border-teal hover:bg-teal/5"
                      >
                        Детальніше
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {data && rankTab === 'guides' && (
        sortedGuides.length === 0 ? (
          <p className="text-sm text-stone-500">За обраний період ще немає даних по гідах.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-divider text-xs text-stone-500">
                  <th className="py-2 pr-3">#</th>
                  <th className="py-2 pr-3">Гід</th>
                  <th className="py-2 pr-3">Локація</th>
                  <th className="py-2 pr-3 text-right">Профіль</th>
                  <th className="py-2 pr-3 text-right">Екскурсії</th>
                  <th className="py-2 pr-3 text-right">Кліки картки</th>
                  <th className="py-2 pr-3 text-right">Контакти</th>
                  <th className="py-2 pr-3 text-right">Заявки</th>
                  <th className="py-2 text-right">Звіт</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {sortedGuides.map((g, idx) => (
                  <tr key={g.guide_id} className="hover:bg-sand-50/50">
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/guide/${g.slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {g.display_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-xs text-stone-500">
                      {[g.city_name, g.country_name].filter(Boolean).join(', ') || '—'}
                    </td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.profile_views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.excursion_views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.card_clicks}</td>
                    <td className="py-2 pr-3 text-right font-semibold tabular-nums text-teal">{g.contact_clicks}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.inquiries}</td>
                    <td className="py-2 text-right">
                      <button
                        type="button"
                        onClick={() => openDrillDown({ label: `Гід: ${g.display_name}`, guide_id: g.guide_id })}
                        className="rounded-lg border border-border px-2.5 py-1 text-xs font-medium text-teal hover:border-teal hover:bg-teal/5"
                      >
                        Детальніше
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {rankTab === 'events' && (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            {drillFilter ? (
              <div className="flex items-center gap-2 rounded-xl bg-teal/10 px-3 py-1.5 text-xs font-medium text-teal-dark">
                <span>Фільтр: {drillFilter.label}</span>
                <button
                  type="button"
                  onClick={() => setDrillFilter(null)}
                  className="rounded-md bg-white px-2 py-0.5 text-[11px] text-ink shadow-sm hover:bg-stone-100"
                >
                  Скинути ✕
                </button>
              </div>
            ) : (
              <div className="flex flex-wrap gap-1.5">
                {(
                  [
                    ['all', 'Усі події'],
                    ['countries', 'По країнах'],
                    ['cities', 'По містах'],
                    ['guides', 'По гідах'],
                    ['clicks', 'Лише кліки'],
                  ] as const
                ).map(([id, label]) => (
                  <button
                    key={id}
                    type="button"
                    onClick={() => setEventScope(id)}
                    className={eventScope === id ? 'rounded-lg bg-teal px-2.5 py-1 text-xs font-medium text-white' : 'rounded-lg border border-border px-2.5 py-1 text-xs text-stone-600'}
                  >
                    {label}
                  </button>
                ))}
              </div>
            )}
            <p className="text-xs text-stone-500">
              Останні {eventsQuery.data?.items.length ?? 0} подій · геолокація фіксується для нових візитів
            </p>
          </div>

          {eventsQuery.isLoading && <p className="text-sm text-stone-500">Завантаження детального журналу…</p>}
          {eventsQuery.isError && <p className="text-sm text-red-600">Не вдалося завантажити журнал подій.</p>}

          {eventsQuery.data && (
            eventsQuery.data.items.length === 0 ? (
              <p className="text-sm text-stone-500">За обраним фільтром подій поки немає.</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead>
                    <tr className="border-b border-divider text-xs text-stone-500">
                      <th className="py-2 pr-3">Час</th>
                      <th className="py-2 pr-3">Подія</th>
                      <th className="py-2 pr-3">Країна / Місто</th>
                      <th className="py-2 pr-3">Гід / Екскурсія</th>
                      <th className="py-2">Звідки відвідувач</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-divider/60">
                    {eventsQuery.data.items.map((ev) => (
                      <tr key={`${ev.source}-${ev.id}`} className="hover:bg-sand-50/50">
                        <td className="whitespace-nowrap py-2 pr-3 text-xs tabular-nums text-stone-500">
                          {formatEventTime(ev.created_at)}
                        </td>
                        <td className="py-2 pr-3 text-xs font-medium text-ink">
                          {formatEventLabel(ev)}
                        </td>
                        <td className="py-2 pr-3 text-xs">
                          <div className="flex flex-wrap items-center gap-1">
                            {ev.country_name && ev.country_slug ? (
                              <a href={guidesUrl(`/countries/${ev.country_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                                {ev.country_name}
                              </a>
                            ) : ev.country_name ? (
                              <span>{ev.country_name}</span>
                            ) : null}
                            {ev.country_name && ev.city_name && <span className="text-stone-400">·</span>}
                            {ev.city_name && ev.city_slug ? (
                              <a href={guidesUrl(`/city/${ev.city_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                                {ev.city_name}
                              </a>
                            ) : ev.city_name ? (
                              <span>{ev.city_name}</span>
                            ) : null}
                            {!ev.country_name && !ev.city_name && <span className="text-stone-400">—</span>}
                          </div>
                        </td>
                        <td className="py-2 pr-3 text-xs">
                          {ev.guide_name && ev.guide_slug ? (
                            <a href={guidesUrl(`/guide/${ev.guide_slug}`)} target="_blank" rel="noreferrer" className="font-medium text-teal hover:underline">
                              {ev.guide_name}
                            </a>
                          ) : (
                            <span className="text-stone-400">—</span>
                          )}
                          {ev.excursion_title && (
                            <div className="text-[11px] text-stone-500 line-clamp-1">{ev.excursion_title}</div>
                          )}
                        </td>
                        <td className="whitespace-nowrap py-2 text-xs text-stone-600">
                          {formatVisitorLocation(ev)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )
          )}
        </div>
      )}
    </section>
  )
}
