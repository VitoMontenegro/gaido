import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { serviceReviewsApi } from '@gaido/api-client/api/discover'
import { formatApiError, getApiErrorCode } from '@gaido/api-client/api/http'
import { REVIEW_BODY_MAX, REVIEW_BODY_MIN } from '@gaido/api-client/api/transportBooking'
import type { ServiceReviewInput } from '@gaido/api-client/api/types/discover'
import { cn } from '@gaido/ui-primitives/cn'
import RatingField from '@gaido/ui-primitives/RatingField'
import { FOCUS_RING } from '../catalog/focusRing'

export const REVIEW_ERRORS = {
  UNAUTHORIZED: 'Увійдіть ще раз, щоб надіслати відгук.',
  OWN_TARGET: 'Не можна залишити відгук про власний бізнес.',
  NOT_FOUND: 'Цей бізнес або послугу вже не видно в каталозі, тому відгук надіслати не можна.',
  SERVICE_REVIEW_EXISTS: 'Ваш відгук уже опубліковано, змінити його не можна.',
  RATE_LIMITED: 'Забагато спроб надіслати відгук: не більше 5 за хвилину і 20 за добу. Спробуйте пізніше.',
}

type Props = {
  target: Pick<ServiceReviewInput, 'target_type' | 'target_id'>
  initial?: Pick<ServiceReviewInput, 'rating' | 'body'>
  onSaved: () => void
  onCancel?: () => void
}

export default function ServiceReviewForm({ target, initial, onSaved, onCancel }: Props) {
  const qc = useQueryClient()
  const [rating, setRating] = useState(initial?.rating ?? 0)
  const [body, setBody] = useState(initial?.body ?? '')
  const id = `service-review-${target.target_type}-${target.target_id}`
  const length = [...body.trim()].length

  const save = useMutation({
    mutationFn: () => serviceReviewsApi.save({ ...target, rating, body: body.trim() }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['service-reviews', 'mine'] })
      onSaved()
    },
    // Відгук тим часом опублікували: список власних має це показати.
    onError: (error) => {
      if (getApiErrorCode(error) === 'SERVICE_REVIEW_EXISTS') void qc.invalidateQueries({ queryKey: ['service-reviews'] })
    },
  })

  return (
    <form
      className="space-y-3 text-sm"
      onSubmit={(e) => {
        e.preventDefault()
        if (!save.isPending) save.mutate()
      }}
    >
      <RatingField name={`${id}-rating`} value={rating} onChange={setRating} />
      <div className="space-y-1">
        <label htmlFor={id} className="font-medium text-ink">Ваш відгук</label>
        <textarea
          id={id}
          className="input min-h-32"
          value={body}
          minLength={REVIEW_BODY_MIN}
          maxLength={REVIEW_BODY_MAX}
          required
          aria-describedby={`${id}-hint`}
          onChange={(e) => setBody(e.target.value)}
        />
        <p id={`${id}-hint`} className="text-muted">
          Від {REVIEW_BODY_MIN} до {REVIEW_BODY_MAX} символів. Відгук зʼявиться на сайті після перевірки модератором, прізвище буде скорочено.
        </p>
      </div>
      {save.isError && <p role="alert" className="text-red-700">{formatApiError(save.error, REVIEW_ERRORS)}</p>}
      <div className="flex flex-wrap gap-2">
        <button type="submit" className={cn('btn-primary min-h-11 px-5', FOCUS_RING)} disabled={save.isPending || !rating || length < REVIEW_BODY_MIN}>
          {save.isPending ? 'Надсилання…' : 'Надіслати відгук'}
        </button>
        {onCancel && (
          <button type="button" className={cn('btn-secondary min-h-11 px-5', FOCUS_RING)} onClick={onCancel}>Скасувати</button>
        )}
      </div>
    </form>
  )
}
