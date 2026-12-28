import { Link } from 'react-router-dom'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import type { FavoriteItem } from '@gaido/api-client/api/types/catalog'
import FavoriteButton from './FavoriteButton'

type Props = {
  item: FavoriteItem
} & (
  /** Маршрут свого розділу. */
  | { to: string; href?: never }
  /** Повна адреса, коли сторінка бізнесу в іншому розділі. */
  | { href: string; to?: never }
)

/** Бізнес у списку «Обране». */
export default function FavoriteBusinessCard({ item, to, href }: Props) {
  const cover = resolveMediaUrl(item.cover_image_url ?? '')
  const place = [item.city_name, item.country_name].filter(Boolean).join(', ')
  const rating = item.rating_count ?? 0
  // Посилання розтягнуте на всю картку, а сердечко лежить поверх і не вкладене в нього.
  const link = 'rounded text-ink no-underline after:absolute after:inset-0 focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#e99f07]'

  return (
    <article className="card relative flex items-start gap-3 transition hover:shadow-[0_10px_30px_rgba(0,0,0,0.08)]">
      {cover && <img src={cover} alt="" loading="lazy" decoding="async" className="h-16 w-16 shrink-0 rounded-2xl object-cover" />}
      <div className="min-w-0 flex-1">
        <p className="text-xs text-stone-500">{item.category_name ?? 'Сервіс'}</p>
        <h3 className="font-display font-semibold wrap-anywhere">
          {to !== undefined ? (
            <Link to={to} className={link}>{item.title}</Link>
          ) : (
            <a href={href} className={link}>{item.title}</a>
          )}
        </h3>
        {place && <p className="text-sm text-muted">{place}</p>}
        {rating > 0 && (
          <p className="text-sm text-muted">
            Рейтинг {(item.rating_avg ?? 0).toLocaleString('uk-UA', { minimumFractionDigits: 1, maximumFractionDigits: 1 })} ({rating})
          </p>
        )}
      </div>
      <FavoriteButton
        targetType="PROVIDER"
        targetId={item.target_id}
        name={item.title}
        className="vezu-focus relative z-10 h-11 w-11 shrink-0 border border-divider sm:h-11 sm:w-11 [&>svg]:h-5 [&>svg]:w-5"
      />
    </article>
  )
}
