import type { HomeBlockData, HomeFeed } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import HomeSection, { HomeCardsSkeleton, homeRowColumns } from './HomeSection'

type Props = {
  id?: string
  data: HomeBlockData['reviews']
  reviews?: HomeFeed['reviews']
  loading?: boolean
}

function Rating({ value }: { value: number }) {
  const stars = Math.max(0, Math.min(5, Math.round(value)))
  if (!stars) return null
  return (
    <p className="mt-2.5 text-base tracking-[0.2em] text-amber-700" role="img" aria-label={`Оцінка ${stars} з 5`}>
      {'★'.repeat(stars)}
      <span className="text-border">{'★'.repeat(5 - stars)}</span>
    </p>
  )
}

export default function HomeReviewsBlock({ id, data, reviews, loading = false }: Props) {
  // failed при непорожньому списку — не відповів лише один із розділів: решту показуємо.
  const items = reviews?.items ?? []
  if (!loading && items.length === 0) return null
  const count = loading ? Math.min(data.limit, 3) : items.length
  return (
    <HomeSection id={id} title={data.title} background={data.background} busy={loading}>
      {loading ? (
        <HomeCardsSkeleton count={count} className="h-60" />
      ) : (
        <ul className={cn('grid gap-3 md:gap-6', homeRowColumns(count))}>
          {items.map((review) => (
            <li key={review.id} className="card-flat min-w-0 p-5 md:p-6 [overflow-wrap:anywhere]">
              <p className="text-[13px] font-semibold text-teal-deep">{review.section_label}</p>
              <h3 className="mt-3 font-sans text-lg font-semibold normal-case leading-tight">{review.author_name}</h3>
              <Rating value={review.rating} />
              <blockquote className="mt-3">
                <p className="line-clamp-6 text-base leading-normal">«{review.text}»</p>
              </blockquote>
            </li>
          ))}
        </ul>
      )}
    </HomeSection>
  )
}
