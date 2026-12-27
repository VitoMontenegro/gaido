import { Link } from 'react-router-dom'
import { MapPinIcon } from '@heroicons/react/24/solid'
import { PhotoIcon } from '@heroicons/react/24/outline'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import type { Classified } from '@gaido/api-client/api/types/classifieds'
import { cn } from '@gaido/ui-primitives/cn'
import { classifiedDate, classifiedPath, MY_CLASSIFIEDS_PATH, priceLabel, rubricLabel } from '../../lib/classifieds'
import { FOCUS_RING } from '../catalog/focusRing'
import ClassifiedContacts from './ClassifiedContacts'
import ComplaintButton from './ComplaintButton'
import RecommendButton from './RecommendButton'

type Props = {
  item: Classified
  heading?: 'h2' | 'h3'
  /** Коротка картка без дій — для блоку на каталозі. */
  compact?: boolean
}

export default function ClassifiedCard({ item, heading: Heading = 'h3', compact = false }: Props) {
  const path = classifiedPath(item)
  const price = priceLabel(item)
  const photo = item.photos[0]

  return (
    <article className="flex h-full flex-col overflow-hidden rounded-[28px] border border-divider bg-surface shadow-[0_2px_10px_rgba(0,0,0,0.04)] transition hover:-translate-y-0.5 hover:shadow-[0_12px_32px_rgba(0,0,0,0.08)]">
      {/* Те саме посилання, що й заголовок: з клавіатури й для читача екрана досить одного. */}
      <Link to={path} tabIndex={-1} aria-hidden className="relative block aspect-4/3 bg-sand-100">
        {photo ? (
          <img src={resolveMediaUrl(photo)} alt={item.title} loading="lazy" decoding="async" className="h-full w-full object-cover" />
        ) : (
          <span className="flex h-full items-center justify-center text-muted">
            <PhotoIcon className="h-10 w-10" aria-hidden />
          </span>
        )}
        <span className="absolute left-3 top-3 rounded-md bg-surface px-2 py-1 text-xs font-medium text-ink">{rubricLabel(item.rubric)}</span>
      </Link>
      <div className="flex flex-1 flex-col gap-2 p-4 md:p-5">
        <p className="text-sm text-muted">
          <span className="sr-only">{rubricLabel(item.rubric)} · </span>
          {item.category.name}
        </p>
        <Heading className="text-base leading-snug wrap-anywhere">
          <Link to={path} className={cn('rounded text-ink no-underline transition hover:text-muted', FOCUS_RING)}>
            {item.title}
          </Link>
        </Heading>
        {price && <p className="text-lg font-medium text-ink">{price}</p>}
        <p className="flex items-center gap-1 text-sm text-ink">
          <MapPinIcon className="h-4 w-4 shrink-0 text-teal" aria-hidden />
          <span className="min-w-0 wrap-anywhere">{item.city_name || 'Місто не вказане'}</span>
        </p>
        <p className="text-sm text-muted">
          {[item.author.name, item.published_at && classifiedDate(item.published_at)].filter(Boolean).join(' · ')}
        </p>
        {!compact && (
          <div className="mt-auto space-y-2 pt-2">
            <ClassifiedContacts item={item} />
            <RecommendButton item={item} />
            {item.is_own ? (
              <p className="text-sm text-muted">
                Ваше оголошення ·{' '}
                <Link to={MY_CLASSIFIEDS_PATH} className={cn('link-accent rounded text-sm', FOCUS_RING)}>Керувати</Link>
              </p>
            ) : (
              <div className="text-center">
                <ComplaintButton item={item} />
              </div>
            )}
          </div>
        )}
      </div>
    </article>
  )
}
