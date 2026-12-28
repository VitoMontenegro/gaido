import ReviewCardFrame from '@gaido/ui-primitives/ReviewCardFrame'
import type { TransportReview } from '@gaido/api-client/api/types/transport'

export default function ReviewCard({ review, index, showDate }: { review: TransportReview; index: number; showDate?: boolean }) {
  const { rating, route, body } = review
  return (
    <ReviewCardFrame rating={rating} body={body} initials={review.initials} index={index}>
      <p className="font-medium text-ink">{review.author_name}</p>
      {showDate && (
        <p className="mt-0.5 text-sm text-[#586569]">
          <time dateTime={review.created_at}>{new Date(review.created_at).toLocaleDateString('uk-UA')}</time>
        </p>
      )}
      {route && (
        <p className="mt-0.5 text-sm text-[#586569]">
          {route.from.name} <span aria-hidden>→</span>
          <span className="sr-only"> до </span> {route.to.name}
        </p>
      )}
    </ReviewCardFrame>
  )
}
