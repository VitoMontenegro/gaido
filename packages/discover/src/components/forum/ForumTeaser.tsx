import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { classifiedsApi } from '@gaido/api-client/api/classifieds'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { cn } from '@gaido/ui-primitives/cn'
import { FORUM_PATH, NEW_CLASSIFIED_PATH, RUBRICS, rubricLabel, rubricPath } from '../../lib/classifieds'
import { FOCUS_RING } from '../catalog/focusRing'
import ClassifiedCard from './ClassifiedCard'

/** Блок форуму на каталозі: рубрики та кілька нових оголошень. */
export default function ForumTeaser() {
  const { data: me } = useMe()
  const latest = useQuery({
    queryKey: ['classifieds', me?.id ?? 0, 'latest'],
    queryFn: ({ signal }) => classifiedsApi.list({}, { limit: 4 }, signal),
    staleTime: 60_000,
  })
  const items = latest.data?.items ?? []

  return (
    <section aria-labelledby="forum-teaser" className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="forum-teaser" className="section-title-sm">Шукаю / Дарую / Продам</h2>
        <Link to={FORUM_PATH} className={cn('link-accent rounded', FOCUS_RING)}>Усі оголошення</Link>
      </div>
      <p className="max-w-2xl text-muted">Оголошення українців поруч: знайти потрібне, віддати зайве або продати свої речі.</p>
      <div className="flex flex-wrap gap-2">
        {RUBRICS.map((rubric) => (
          <Link key={rubric} to={rubricPath(rubric)} className={cn('btn-secondary px-4 no-underline', FOCUS_RING)}>
            {rubricLabel(rubric)}
          </Link>
        ))}
        <Link to={NEW_CLASSIFIED_PATH} className={cn('btn-primary px-4', FOCUS_RING)}>Додати оголошення</Link>
      </div>
      {items.length > 0 && (
        <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {items.map((item) => (
            <li key={item.id}>
              <ClassifiedCard item={item} compact />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
