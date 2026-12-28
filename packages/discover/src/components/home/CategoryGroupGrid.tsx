import { Link } from 'react-router-dom'
import type { ServiceCategoryGroup } from '@gaido/api-client/api/types/discover'
import { catalogHref } from '../../lib/catalogUrl'
import ServiceIcon from './ServiceIcon'

const GRID = 'grid grid-cols-2 gap-2.5 min-[640px]:grid-cols-3 md:grid-cols-4 xl:grid-cols-7'
const SKELETON_COUNT = 14

type Props = {
  groups: ServiceCategoryGroup[]
  loading: boolean
  failed: boolean
  onRetry: () => void
}

export default function CategoryGroupGrid({ groups, loading, failed, onRetry }: Props) {
  return (
    <section aria-labelledby="home-categories">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-x-4">
        <h2 id="home-categories" className="vezu-heading">Категорії сервісів</h2>
        <Link
          to={catalogHref({})}
          className="vezu-focus inline-flex min-h-11 items-center gap-2 rounded font-medium text-teal-deep no-underline hover:underline"
        >
          Усі категорії
          <ServiceIcon name="arrow" className="h-4.5 w-4.5" />
        </Link>
      </div>
      {failed ? (
        <div className="rounded-[18px] border border-divider bg-surface px-5 py-8 text-center" role="alert">
          <p className="font-medium">Не вдалося завантажити категорії</p>
          <button type="button" className="vezu-btn vezu-btn--outline mt-4" onClick={onRetry}>
            Спробувати ще раз
          </button>
        </div>
      ) : loading ? (
        <div role="status">
          <span className="sr-only">Завантаження категорій…</span>
          <div className={GRID} aria-hidden>
            {Array.from({ length: SKELETON_COUNT }, (_, i) => (
              <div key={i} className="h-18 animate-pulse rounded-[18px] bg-sand-100" />
            ))}
          </div>
        </div>
      ) : (
        <ul className={GRID}>
          {groups.map((group) => (
            <li key={group.id}>
              <Link
                to={group.path}
                className="vezu-focus flex h-full min-h-18 items-center gap-2 rounded-[18px] border border-[#192c35]/6 bg-surface px-2.5 py-3 text-ink no-underline shadow-[0_6px_24px_rgba(19,58,73,0.06)] transition hover:border-[#0c9991] sm:gap-3 sm:px-3.5 xl:gap-2 xl:px-2.5"
              >
                <ServiceIcon name={group.icon_key} className="h-7 w-7 text-[#009d95]" />
                <span className="min-w-0 text-sm font-medium leading-snug wrap-break-word">{group.name}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
