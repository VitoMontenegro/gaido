import { useQuery } from '@tanstack/react-query'
import { pageEditorApi } from '@gaido/api-client/api/home'
import { formatApiError } from '@gaido/api-client/api/client'
import { queryKeys } from '@gaido/api-client/api/queryKeys'
import type { BannerPage, HomeVersion } from '@gaido/api-client/api/types/home'

const format = new Intl.DateTimeFormat('uk-UA', { dateStyle: 'medium', timeStyle: 'short' })
export const formatMoment = (iso: string) => format.format(new Date(iso))

/** Опубліковані версії. Відновлення копіює версію в чернетку, сайт від цього не змінюється. */
export default function HomeVersions({ page, busy, onRestore }: { page: BannerPage; busy: boolean; onRestore: (version: HomeVersion) => void }) {
  const { data, error, isPending } = useQuery({ queryKey: queryKeys.adminHomeVersions(page), queryFn: pageEditorApi(page).versions, staleTime: 0 })
  const items = data?.items ?? []
  return (
    <section className="space-y-3" aria-label="Версії">
      <p className="text-sm text-muted">Відновлена версія стає чернеткою. На сайті вона зʼявиться після публікації.</p>
      {isPending && <p className="text-muted">Завантаження…</p>}
      {error && <p role="alert" className="text-red-700">{formatApiError(error)}</p>}
      {data && items.length === 0 && <p className="text-muted">Ще нічого не опубліковано: на сайті стандартний вміст.</p>}
      <ul className="space-y-2">
        {items.map((v) => (
          <li key={v.id} className="card-flat flex flex-wrap items-center justify-between gap-3 p-3">
            <div>
              <p className="font-medium">
                {formatMoment(v.published_at)}
                {v.status === 'published' && <span className="badge-teal ml-2">Зараз на сайті</span>}
              </p>
              <p className="text-sm text-muted">Автор: {v.author || 'невідомо'}</p>
            </div>
            <button type="button" className="btn-secondary" disabled={busy} onClick={() => onRestore(v)}>
              Відновити<span className="sr-only"> версію від {formatMoment(v.published_at)}</span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}
