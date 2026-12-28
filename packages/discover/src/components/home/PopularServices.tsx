import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { MapPinIcon, StarIcon } from '@heroicons/react/24/solid'
import { businessesApi } from '@gaido/api-client/api/businesses'
import type { BusinessListItem } from '@gaido/api-client/api/types/businesses'
import FavoriteButton from '@gaido/ui-primitives/FavoriteButton'
import { catalogHref } from '../../lib/catalogUrl'
import { plural } from '../../lib/plural'
import { Cover } from '../catalog/BusinessCard'
import ServiceIcon from './ServiceIcon'

const COUNT = 3
const GRID = 'grid gap-4 md:grid-cols-3'
const CARD = 'rounded-[18px] border border-[#192c35]/6 bg-surface shadow-[0_6px_24px_rgba(19,58,73,0.06)]'
const PANEL = 'rounded-[18px] border border-divider bg-surface px-5 py-8 text-center'

export function usePopularServices() {
  return useQuery({
    queryKey: ['businesses', 'popular'],
    queryFn: ({ signal }) => businessesApi.list({ sort: 'recommended' }, { limit: COUNT }, signal),
    staleTime: 60_000,
  })
}

function ServiceCard({ item }: { item: BusinessListItem }) {
  const place = [item.city_name, item.country_name].filter(Boolean).join(', ')
  const href = `/provider/${encodeURIComponent(item.slug)}`
  return (
    <article className={`${CARD} flex h-full flex-col overflow-hidden`}>
      <div className="relative aspect-16/10 overflow-hidden bg-sand-100">
        <Cover key={item.cover_url} item={item} />
        <FavoriteButton
          targetType="PROVIDER"
          targetId={item.id}
          name={item.name}
          className="vezu-focus absolute right-3 top-3 h-11 w-11 sm:h-11 sm:w-11 [&>svg]:h-5 [&>svg]:w-5"
        />
      </div>
      <div className="flex flex-1 flex-col gap-2 p-4">
        <p className="text-sm text-muted">{item.category.name}</p>
        <h3 className="line-clamp-2 text-lg leading-snug wrap-anywhere">{item.name}</h3>
        {place && (
          <p className="flex items-center gap-1 text-sm text-ink">
            <MapPinIcon className="h-4 w-4 shrink-0 text-[#009d95]" aria-hidden />
            {place}
          </p>
        )}
        {item.rating_count > 0 && (
          <p className="flex items-center gap-1 text-sm text-ink">
            <StarIcon className="h-4 w-4 shrink-0 text-brand-500" aria-hidden />
            <span className="sr-only">Рейтинг</span>
            {item.rating_avg.toLocaleString('uk-UA', { minimumFractionDigits: 1, maximumFractionDigits: 1 })}
            <span className="text-muted">
              · {item.rating_count} {plural(item.rating_count, 'відгук', 'відгуки', 'відгуків')}
            </span>
          </p>
        )}
        {item.description && <p className="line-clamp-2 text-sm text-muted wrap-anywhere">{item.description}</p>}
        <div className="mt-auto pt-2">
          <Link to={href} aria-label={`Переглянути: ${item.name}`} className="vezu-btn vezu-btn--outline w-full no-underline">
            Переглянути
          </Link>
        </div>
      </div>
    </article>
  )
}

type Props = {
  items: BusinessListItem[]
  loading: boolean
  failed: boolean
  onRetry: () => void
}

export default function PopularServices({ items, loading, failed, onRetry }: Props) {
  return (
    <section aria-labelledby="home-popular">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-x-4">
        <h2 id="home-popular" className="vezu-heading">Популярні сервіси</h2>
        <Link
          to={catalogHref({})}
          className="vezu-focus inline-flex min-h-11 items-center gap-2 rounded font-medium text-teal-deep no-underline hover:underline"
        >
          Усі сервіси
          <ServiceIcon name="arrow" className="h-4.5 w-4.5" />
        </Link>
      </div>
      {failed ? (
        <div className={PANEL} role="alert">
          <p className="font-medium">Не вдалося завантажити сервіси</p>
          <button type="button" className="vezu-btn vezu-btn--outline mt-4" onClick={onRetry}>
            Спробувати ще раз
          </button>
        </div>
      ) : loading ? (
        <div role="status">
          <span className="sr-only">Завантаження сервісів…</span>
          <div className={GRID} aria-hidden>
            {Array.from({ length: COUNT }, (_, i) => (
              <div key={i} className="h-96 animate-pulse rounded-[18px] bg-sand-100" />
            ))}
          </div>
        </div>
      ) : items.length === 0 ? (
        <p className={`${PANEL} text-muted`}>Поки що тут немає сервісів.</p>
      ) : (
        <ul className={GRID}>
          {items.map((item) => (
            <li key={item.id}>
              <ServiceCard item={item} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
