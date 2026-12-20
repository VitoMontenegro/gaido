import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { adminApi } from '@gaido/api-client/api/admin'
import { guidesUrl } from '@gaido/site-urls/site'

const PERIODS = [
  { days: 7, label: '7 днів' },
  { days: 28, label: '28 днів' },
  { days: 90, label: '90 днів' },
  { days: 365, label: 'Рік' },
] as const

type RankTab = 'countries' | 'cities' | 'guides'

export default function AdminAnalyticsRankings() {
  const [days, setDays] = useState<number>(28)
  const [rankTab, setRankTab] = useState<RankTab>('countries')

  const { data, isLoading, isError } = useQuery({
    queryKey: ['admin-analytics-rankings', days],
    queryFn: () => adminApi.analyticsRankings(days),
    staleTime: 60_000,
  })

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
          <div className="rounded-xl border border-border bg-sand-50/60 p-3">
            <p className="text-xs text-stone-500">Перегляди країн</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.country_views}</p>
          </div>
          <div className="rounded-xl border border-border bg-sand-50/60 p-3">
            <p className="text-xs text-stone-500">Перегляди міст</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.city_views}</p>
          </div>
          <div className="rounded-xl border border-border bg-sand-50/60 p-3">
            <p className="text-xs text-stone-500">Візити гідів/екскурсій</p>
            <p className="mt-1 font-display text-2xl font-bold text-ink">{data.summary.guide_profile_views}</p>
          </div>
          <div className="rounded-xl border border-border bg-teal/10 p-3">
            <p className="text-xs text-teal-dark">Кліки по гідах</p>
            <p className="mt-1 font-display text-2xl font-bold text-teal">{data.summary.guide_clicks}</p>
          </div>
        </div>
      )}

      <div className="flex flex-wrap gap-2 border-b border-divider pb-3">
        {(
          [
            ['countries', `Країни (${data?.countries.length ?? 0})`],
            ['cities', `Міста (${data?.cities.length ?? 0})`],
            ['guides', `Гіди (${data?.guides.length ?? 0})`],
          ] as const
        ).map(([id, label]) => (
          <button
            key={id}
            type="button"
            className={rankTab === id ? 'rounded-xl bg-ink px-3 py-1.5 text-sm font-medium text-white' : 'rounded-xl border border-border px-3 py-1.5 text-sm text-ink'}
            onClick={() => setRankTab(id)}
          >
            {label}
          </button>
        ))}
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
                  <th className="py-2 text-right">Усього</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {data.countries.map((c, idx) => (
                  <tr key={c.country_id}>
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/countries/${c.country_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {c.country_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.clicks}</td>
                    <td className="py-2 pr-3 text-right tabular-nums text-stone-500">{c.unique_sessions}</td>
                    <td className="py-2 text-right font-semibold tabular-nums">{c.total_actions}</td>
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
                  <th className="py-2 text-right">Усього</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {data.cities.map((c, idx) => (
                  <tr key={c.city_id}>
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/city/${c.city_slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {c.city_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-stone-600">{c.country_name}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{c.clicks}</td>
                    <td className="py-2 text-right font-semibold tabular-nums">{c.total_actions}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {data && rankTab === 'guides' && (
        data.guides.length === 0 ? (
          <p className="text-sm text-stone-500">За обраний період ще немає даних по гідах.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-divider text-xs text-stone-500">
                  <th className="py-2 pr-3">#</th>
                  <th className="py-2 pr-3">Гід</th>
                  <th className="py-2 pr-3 text-right">Профіль</th>
                  <th className="py-2 pr-3 text-right">Екскурсії</th>
                  <th className="py-2 pr-3 text-right">Кліки картки</th>
                  <th className="py-2 pr-3 text-right">Кліки контактів</th>
                  <th className="py-2 text-right">Заявки</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-divider/60">
                {data.guides.map((g, idx) => (
                  <tr key={g.guide_id}>
                    <td className="py-2 pr-3 text-stone-400">{idx + 1}</td>
                    <td className="py-2 pr-3 font-medium">
                      <a href={guidesUrl(`/guide/${g.slug}`)} target="_blank" rel="noreferrer" className="text-teal hover:underline">
                        {g.display_name}
                      </a>
                    </td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.profile_views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.excursion_views}</td>
                    <td className="py-2 pr-3 text-right tabular-nums">{g.card_clicks}</td>
                    <td className="py-2 pr-3 text-right font-semibold tabular-nums text-teal">{g.contact_clicks}</td>
                    <td className="py-2 text-right tabular-nums">{g.inquiries}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}
    </section>
  )
}
