import { Link } from 'react-router-dom'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import type { ServiceReview } from '@gaido/api-client/api/types/discover'
import ReviewCardFrame from '@gaido/ui-primitives/ReviewCardFrame'

type Props = {
  review: ServiceReview
  index: number
  /** На сторінці самого бізнесу посилання на нього не потрібне: лише послуга. */
  onBusinessPage?: boolean
}

export default function ServiceReviewCard({ review, index, onBusinessPage }: Props) {
  return (
    <ReviewCardFrame
      rating={review.rating}
      body={review.body}
      initials={review.initials}
      avatarUrl={resolveMediaUrl(review.avatar_url)}
      index={index}
    >
      <p className="font-medium text-ink">{review.author_name}</p>
      <p className="text-sm text-[#586569]">
        <time dateTime={review.created_at}>{new Date(review.created_at).toLocaleDateString('uk-UA')}</time>
        {onBusinessPage && review.offering_title && ` · ${review.offering_title}`}
      </p>
      {!onBusinessPage && (
        <p className="text-sm text-[#586569]">
          {/* Місто — бізнесу, тому стоїть біля його назви. */}
          <Link
            to={`/provider/${encodeURIComponent(review.service_slug)}`}
            className="vezu-focus inline-flex min-h-11 items-center rounded font-medium text-teal-deep hover:underline"
          >
            {review.service_name}
          </Link>
          {review.city_name && ` · ${review.city_name}`}
        </p>
      )}
    </ReviewCardFrame>
  )
}
