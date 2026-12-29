import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { BriefcaseIcon, CheckBadgeIcon, GlobeAltIcon, MapPinIcon, StarIcon } from '@heroicons/react/24/solid'
import type { BusinessListItem } from '@gaido/api-client/api/types/businesses'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import { cn } from '@gaido/ui-primitives/cn'
import FavoriteButton from '@gaido/ui-primitives/FavoriteButton'
import { CONTACT_LABELS } from '../../lib/contactLinks'
import { plural } from '../../lib/plural'
import ContactIcon from '../ContactIcon'
import ContactList from '../ContactList'
import { FOCUS_RING } from './focusRing'

export function Cover({ item, icon }: { item: BusinessListItem; icon?: string }) {
  const [failed, setFailed] = useState(false)
  const src = resolveMediaUrl(item.cover_url)
  if (!src || failed) {
    return (
      <div className="flex h-full items-center justify-center bg-linear-to-br from-brand-50 to-brand-100 text-5xl" aria-hidden>
        {icon || '📌'}
      </div>
    )
  }
  return (
    <img
      src={src}
      alt={item.name}
      loading="lazy"
      decoding="async"
      className="h-full w-full object-cover"
      onError={() => setFailed(true)}
    />
  )
}

function Badge({ children }: { children: React.ReactNode }) {
  return (
    <span className="inline-flex items-center gap-1 rounded-md bg-surface px-2 py-1 text-xs font-medium text-ink shadow-[0_2px_10px_rgba(0,0,0,0.04)]">
      {children}
    </span>
  )
}

export default function BusinessCard({ item, icon }: { item: BusinessListItem; icon?: string }) {
  const { contacts, loading, error, reveal } = useRevealContacts('provider', item.id)
  const contactsRef = useRef<HTMLUListElement>(null)
  const clicked = useRef(false)
  const href = `/provider/${encodeURIComponent(item.slug)}`

  // Кнопка «Написати» зникає після розкриття — переносимо фокус на контакти.
  useEffect(() => {
    if (contacts && clicked.current) {
      clicked.current = false
      contactsRef.current?.focus()
    }
  }, [contacts])

  return (
    <article className="flex h-full flex-col overflow-hidden rounded-[28px] border border-divider bg-surface shadow-[0_2px_10px_rgba(0,0,0,0.04)] transition hover:-translate-y-0.5 hover:shadow-[0_12px_32px_rgba(0,0,0,0.08)]">
      <div className="relative aspect-16/10 overflow-hidden bg-sand-100">
        <Cover key={item.cover_url} item={item} icon={icon} />
        <FavoriteButton
          targetType="PROVIDER"
          targetId={item.id}
          name={item.name}
          className="vezu-focus absolute right-3 top-3 h-11 w-11 sm:h-11 sm:w-11 [&>svg]:h-5 [&>svg]:w-5"
        />
        {(item.is_verified || item.is_online || item.jobs_count > 0) && (
          <div className="absolute left-3 right-16 top-3 flex flex-wrap gap-1.5">
            {item.is_verified && (
              <Badge>
                <CheckBadgeIcon className="h-4 w-4 text-teal" aria-hidden />
                Перевірено
              </Badge>
            )}
            {item.is_online && (
              <Badge>
                <GlobeAltIcon className="h-4 w-4 text-teal" aria-hidden />
                Онлайн
              </Badge>
            )}
            {item.jobs_count > 0 && (
              <Link
                to={`${href}?tab=vakansii`}
                aria-label={`Є вакансії: ${item.jobs_count}, ${item.name}`}
                /* Позначка невелика, тож зону натискання розширює ::after. */
                className={cn('relative rounded-md no-underline after:absolute after:-inset-x-1 after:-inset-y-2.5', FOCUS_RING)}
              >
                <Badge>
                  <BriefcaseIcon className="h-4 w-4 text-teal" aria-hidden />
                  Є вакансії · {item.jobs_count}
                </Badge>
              </Link>
            )}
          </div>
        )}
      </div>

      <div className="flex flex-1 flex-col gap-2 p-4">
        <p className="text-sm text-muted">{item.category.name}</p>
        <h3 className="line-clamp-2 text-base leading-snug">
          <Link to={href} className={cn('rounded text-ink no-underline transition hover:text-muted', FOCUS_RING)}>
            {item.name}
          </Link>
        </h3>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-ink">
          {item.city_name && (
            <span className="inline-flex items-center gap-1">
              <MapPinIcon className="h-4 w-4 text-teal" aria-hidden />
              {item.city_name}
              {item.distance_km !== null && ` · ${item.distance_km.toLocaleString('uk-UA')} км`}
            </span>
          )}
          {item.rating_count > 0 && (
            <span className="inline-flex items-center gap-1">
              <StarIcon className="h-4 w-4 text-brand-500" aria-hidden />
              <span className="sr-only">Рейтинг</span>
              {item.rating_avg.toLocaleString('uk-UA', { minimumFractionDigits: 1, maximumFractionDigits: 1 })}
              <span className="text-muted">
                ({item.rating_count}
                <span className="sr-only"> {plural(item.rating_count, 'відгук', 'відгуки', 'відгуків')}</span>)
              </span>
            </span>
          )}
        </div>
        {item.description && <p className="line-clamp-2 text-sm text-muted">{item.description}</p>}

        <div className="mt-auto space-y-3 pt-2">
          {contacts ? (
            <ContactList ref={contactsRef} contacts={contacts} label={`Контакти: ${item.name}`} />
          ) : (
            item.contact_channels.length > 0 && (
              <ul className="flex flex-wrap gap-2 text-muted" aria-label="Способи звʼязку">
                {item.contact_channels.map((channel) => (
                  <li key={channel} title={CONTACT_LABELS[channel]}>
                    <ContactIcon channel={channel} />
                    <span className="sr-only">{CONTACT_LABELS[channel]}</span>
                  </li>
                ))}
              </ul>
            )
          )}
          {error && <p className="text-sm text-red-700" role="alert">{error}</p>}
          <div className="flex flex-wrap gap-2">
            <Link to={href} aria-label={`Детальніше: ${item.name}`} className={cn('btn-secondary flex-1', FOCUS_RING)}>
              Детальніше
            </Link>
            {!contacts && item.contact_channels.length > 0 && (
              <button
                type="button"
                aria-label={`Написати: ${item.name}`}
                className={cn('btn-primary flex-1', FOCUS_RING)}
                disabled={loading}
                onClick={() => {
                  clicked.current = true
                  reveal()
                }}
              >
                {loading ? 'Зачекайте…' : 'Написати'}
              </button>
            )}
          </div>
        </div>
      </div>
    </article>
  )
}
