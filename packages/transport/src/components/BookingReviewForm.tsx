import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  REVIEW_BODY_MAX,
  REVIEW_BODY_MIN,
  transportBookingApi,
  type TransportBooking,
  type TransportReviewStatus,
} from '@gaido/api-client/api/transportBooking'
import { formatApiError } from '@gaido/api-client/api/http'

const RATINGS = [1, 2, 3, 4, 5]

const STATUS_TEXT: Record<TransportReviewStatus, string> = {
  PENDING: 'На модерації',
  PUBLISHED: 'Опубліковано',
  REJECTED: 'Відхилено',
}

/** Відгук пасажира під бронюванням: текст зі статусом і форма, якщо поїздка вже відбулася. */
export default function BookingReview({ booking }: { booking: TransportBooking }) {
  const [open, setOpen] = useState(false)
  const { review } = booking

  if (!review && !booking.can_review) return null
  if (open && booking.can_review) return <ReviewForm booking={booking} onClose={() => setOpen(false)} />

  return (
    <div className="space-y-2 border-t border-divider pt-3 text-sm">
      {review && (
        <>
          <p className="font-medium text-ink">
            Ваш відгук · {review.rating} з 5 · {STATUS_TEXT[review.status]}
          </p>
          <p className="whitespace-pre-wrap text-muted [overflow-wrap:anywhere]">{review.body}</p>
          {review.status === 'REJECTED' && review.reject_reason && (
            <p className="text-red-700 [overflow-wrap:anywhere]">Причина відмови: {review.reject_reason}</p>
          )}
        </>
      )}
      {booking.can_review && (
        <button type="button" className="btn-secondary" onClick={() => setOpen(true)}>
          {review ? 'Змінити відгук' : 'Залишити відгук'}
        </button>
      )}
    </div>
  )
}

function ReviewForm({ booking, onClose }: { booking: TransportBooking; onClose: () => void }) {
  const qc = useQueryClient()
  const [rating, setRating] = useState(booking.review?.rating ?? 0)
  const [body, setBody] = useState(booking.review?.body ?? '')
  const fieldId = `review-body-${booking.id}`

  const save = useMutation({
    mutationFn: () => transportBookingApi.saveReview(booking.id, { rating, body: body.trim() }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['my-bookings'] })
      onClose()
    },
  })

  return (
    <form
      className="space-y-3 border-t border-divider pt-3 text-sm"
      onSubmit={(e) => {
        e.preventDefault()
        if (!save.isPending) save.mutate()
      }}
    >
      <fieldset>
        <legend className="mb-1 font-medium text-ink">Оцінка</legend>
        <div className="flex flex-wrap gap-2">
          {RATINGS.map((n) => (
            <label
              key={n}
              className="flex min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-xl border border-border px-3 has-[:checked]:border-ink has-[:checked]:bg-ink has-[:checked]:text-white has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2"
            >
              <input
                type="radio"
                className="sr-only"
                name={`review-rating-${booking.id}`}
                value={n}
                checked={rating === n}
                onChange={() => setRating(n)}
                aria-label={`${n} з 5`}
                required
              />
              <span aria-hidden="true">{n} ★</span>
            </label>
          ))}
        </div>
      </fieldset>
      <div className="space-y-1">
        <label htmlFor={fieldId} className="font-medium text-ink">Відгук про поїздку</label>
        <textarea
          id={fieldId}
          className="input min-h-28"
          value={body}
          minLength={REVIEW_BODY_MIN}
          maxLength={REVIEW_BODY_MAX}
          required
          onChange={(e) => setBody(e.target.value)}
        />
        <p className="text-xs text-muted">
          Від {REVIEW_BODY_MIN} до {REVIEW_BODY_MAX} символів. Відгук зʼявиться на сайті після перевірки модератором, прізвище буде скорочено.
        </p>
      </div>
      {save.isError && <p role="alert" className="text-red-700">{formatApiError(save.error)}</p>}
      <div className="flex flex-wrap gap-2">
        <button type="submit" className="btn-accent" disabled={save.isPending || !rating || body.trim().length < REVIEW_BODY_MIN}>
          {save.isPending ? 'Надсилання…' : 'Надіслати відгук'}
        </button>
        <button type="button" className="btn-secondary" onClick={onClose}>Скасувати</button>
      </div>
    </form>
  )
}
