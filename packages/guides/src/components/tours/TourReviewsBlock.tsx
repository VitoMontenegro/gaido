import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { reviewsApi } from '@gaido/api-client/api/reviews'
import type { Review } from '@gaido/api-client/api/types/reviews'
import { openImageGallery } from '../../lib/fancybox'
import AllReviewPhotos from '../reviews/AllReviewPhotos'
import StarRating from '../reviews/StarRating'
import { formatReviewDate } from '../reviews/types'

function TourReviewQuote({ review }: { review: Review }) {
  const [expanded, setExpanded] = useState(false)
  const text = review.text?.trim() || ''
  const photos = (review.photos ?? []).map(resolveMediaUrl).filter(Boolean)
  const date = formatReviewDate(review.created_at)
  const long = text.split('\n').length > 4 || text.length > 280
  const tourUrl = review.tour_slug ? `/tour/${review.tour_slug}` : ''
  const organizerUrl = review.guide_slug ? `/guide/${review.guide_slug}` : ''
  const logo = review.organizer_logo_url || review.guide_avatar_url

  return (
    <article className="flex h-full flex-col rounded-[20px] bg-white p-[18px] shadow-[0_3px_24px_rgba(0,0,0,0.07)] md:p-5">
      <div className="flex items-start justify-between gap-2">
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <span className="font-bold text-stone-900">{review.author_name?.trim() || 'Мандрівник'}</span>
          {date && (
            <time className="text-xs text-stone-500" dateTime={review.created_at}>
              {date.replace(/ р\.?$/, '')} р.
            </time>
          )}
        </div>
        {photos.length > 0 && (
          <button type="button" onClick={() => openImageGallery(photos)} className="shrink-0 rounded-full bg-teal px-2 py-1 text-xs font-semibold text-white">
            {photos.length} фото
          </button>
        )}
      </div>
      <div className="mt-3">
        <StarRating value={review.rating} size="sm" ariaLabel={`Оцінка ${review.rating} з 5`} />
      </div>
      <p className={`mt-3 whitespace-pre-wrap text-sm leading-relaxed text-stone-700 ${long && !expanded ? 'line-clamp-4' : ''}`}>
        {text || 'Без коментаря'}
      </p>
      {long && (
        <button type="button" onClick={() => setExpanded((v) => !v)} className="mt-2 min-h-11 self-start text-sm font-medium text-teal hover:underline">
          {expanded ? 'Згорнути' : 'Читати повністю'}
        </button>
      )}
      <div className="mt-auto border-t border-stone-100 pt-3">
        {tourUrl && review.tour_title && (
          <Link to={tourUrl} className="block min-h-11 text-sm font-medium text-ink hover:text-teal">
            {review.tour_title} →
          </Link>
        )}
        {(review.organizer_name || review.guide_name) && (
          <p className="mt-1 flex min-h-11 items-center gap-2 text-sm text-stone-600">
            {logo ? (
              <img src={resolveMediaUrl(logo)} alt="" className="h-7 w-7 rounded-full object-cover" />
            ) : (
              <span className="h-7 w-7 rounded-full bg-stone-200" aria-hidden />
            )}
            <span>
              Організатор:{' '}
              {organizerUrl ? (
                <Link to={organizerUrl} className="font-medium text-teal hover:underline">
                  {review.organizer_name || review.guide_name}
                </Link>
              ) : (
                <span className="font-medium">{review.organizer_name || review.guide_name}</span>
              )}
            </span>
          </p>
        )}
      </div>
    </article>
  )
}

export default function TourReviewsBlock() {
  const { data } = useQuery({
    queryKey: ['reviews', 'tours', 3],
    queryFn: () => reviewsApi.list({ type: 'tours', limit: 3, offset: 0 }),
    staleTime: 60_000,
  })
  const items = data?.items ?? []
  if (!items.length) return null
  const avg = data?.rating_avg ?? 0
  const count = data?.rating_count ?? data?.total ?? 0

  return (
    <section className="mt-12" aria-labelledby="tour-reviews-title">
      <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="tour-reviews-title" className="font-display text-2xl font-bold text-ink md:text-[28px]">
            ВІДГУКИ ПРО ТУРИ
          </h2>
          {count > 0 && (
            <p className="mt-1 text-sm text-stone-500">
              <span className="text-[#ffe72f]" aria-hidden>
                ★
              </span>{' '}
              {avg.toFixed(1)} · {count} відгуків про тури та організаторів
            </p>
          )}
        </div>
        <Link
          to="/reviews?type=tours"
          className="inline-flex min-h-11 w-full items-center justify-center rounded-full bg-teal px-5 py-3 text-sm font-semibold text-white transition hover:bg-teal-dark md:w-auto"
        >
          Усі відгуки про тури →
        </Link>
      </div>
      <AllReviewPhotos compact type="tours" title="ФОТОГРАФІЇ З ТУРІВ" />
      <div className="grid items-stretch gap-4 md:grid-cols-3">{items.slice(0, 3).map((review) => <TourReviewQuote key={review.id} review={review} />)}</div>
    </section>
  )
}
