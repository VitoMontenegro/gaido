import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { providerApi, serviceReviewsApi } from '@gaido/api-client/api/discover'
import { getAccessToken } from '@gaido/api-client/api/http'
import type { OwnServiceReview, ServiceReviewStatus } from '@gaido/api-client/api/types/discover'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { cn } from '@gaido/ui-primitives/cn'
import { ReviewStars } from '@gaido/ui-primitives/ReviewCardFrame'
import { useServiceReviews } from '../../hooks/useServiceReviews'
import { rememberReturn, REVIEW_PARAM } from '../../lib/returnTo'
import { FOCUS_RING } from '../catalog/focusRing'
import ServiceReviewCard from './ServiceReviewCard'
import ServiceReviewForm from './ServiceReviewForm'

const PANEL = 'rounded-[28px] border border-divider bg-surface p-5 md:p-6'
const PAGE_SIZE = 6

const STATUS_TEXT: Record<ServiceReviewStatus, string> = {
  PENDING: 'На перевірці',
  PUBLISHED: 'Опубліковано',
  REJECTED: 'Відхилено',
}

const SENT = 'Дякуємо! Відгук зʼявиться на сайті після перевірки модератором.'

function PublishedReviews({ businessId }: { businessId: number }) {
  const { items, data, isPending, isError, hasNextPage, fetchNextPage, isFetchingNextPage, isFetchNextPageError, refetch } =
    useServiceReviews(PAGE_SIZE, businessId)

  if (isPending) return <div className="h-40 animate-pulse rounded-[18px] bg-sand-100" role="status" aria-label="Завантаження відгуків" />
  if (isError && !data) {
    return (
      <div className={cn(PANEL, 'space-y-3')} role="alert">
        <p className="text-muted">Не вдалося завантажити відгуки.</p>
        <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void refetch()}>Спробувати ще раз</button>
      </div>
    )
  }
  if (items.length === 0) return <p className={cn(PANEL, 'text-muted')}>Відгуків поки немає.</p>

  return (
    <>
      <ul className="grid gap-4 sm:grid-cols-2">
        {items.map((review, i) => (
          <li key={review.id} className="min-w-0">
            <ServiceReviewCard review={review} index={i} onBusinessPage />
          </li>
        ))}
      </ul>
      {isFetchNextPageError && <p className="text-sm text-red-700" role="alert">Не вдалося завантажити наступні відгуки.</p>}
      {hasNextPage && (
        <button type="button" className={cn('btn-secondary min-h-11 px-5', FOCUS_RING)} disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
          {isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}
        </button>
      )}
    </>
  )
}

/** Власний відгук: статус, причина відхилення та виправлення, доки його не опубліковано. */
function OwnReview({ review, onSaved }: { review: OwnServiceReview; onSaved: () => void }) {
  const [editing, setEditing] = useState(false)

  return (
    <div className={cn(PANEL, 'space-y-3 text-sm')}>
      <h3 className="text-base wrap-anywhere">
        Ваш відгук{review.offering_title && ` про «${review.offering_title}»`} · {STATUS_TEXT[review.status]}
      </h3>
      {editing && review.status !== 'PUBLISHED' ? (
        <ServiceReviewForm
          target={{ target_type: review.target_type, target_id: review.target_id }}
          initial={review}
          onSaved={() => {
            setEditing(false)
            onSaved()
          }}
          onCancel={() => setEditing(false)}
        />
      ) : (
        <>
          <ReviewStars rating={review.rating} />
          <p className="whitespace-pre-wrap text-ink wrap-anywhere">{review.body}</p>
          {review.status === 'REJECTED' && review.reject_reason && (
            <p className="text-red-700 wrap-anywhere">Причина відхилення: {review.reject_reason}</p>
          )}
          {review.status !== 'PUBLISHED' && (
            <button type="button" className={cn('btn-secondary min-h-11 px-5', FOCUS_RING)} onClick={() => setEditing(true)}>
              Змінити відгук
            </button>
          )}
        </>
      )}
    </div>
  )
}

/** Власні відгуки та форма для того, хто увійшов. Власникові бізнесу форму не показуємо. */
function MemberReview({ businessId, userId }: { businessId: number; userId: number }) {
  const [sent, setSent] = useState(false)
  const account = useQuery({ queryKey: ['provider-account', userId], queryFn: () => providerApi.account(), staleTime: 60_000 })
  const mine = useQuery({
    queryKey: ['service-reviews', 'mine', userId, businessId],
    queryFn: () => serviceReviewsApi.mine({ provider_id: businessId, limit: 100 }),
  })

  if (account.isPending || mine.isPending) {
    return <div className="h-40 animate-pulse rounded-[28px] bg-sand-100" role="status" aria-label="Завантаження" />
  }
  // Якщо кабінет не відповів, власника однаково зупинить сервер.
  const ownId = account.data?.profile?.id ?? account.data?.draft?.profile.id
  if (ownId === businessId) return null
  if (mine.isError) {
    return (
      <div className={cn(PANEL, 'space-y-3')} role="alert">
        <p className="text-muted">Не вдалося перевірити, чи ви вже залишали відгук.</p>
        <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void mine.refetch()}>Спробувати ще раз</button>
      </div>
    )
  }

  const own = mine.data.items
  return (
    <>
      {/* Область присутня завжди, інакше повідомлення не озвучиться. */}
      <p role="status" className={cn(sent ? 'rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink' : 'sr-only')}>{sent ? SENT : ''}</p>
      {own.map((review) => (
        <OwnReview key={`${review.id}-${review.status}`} review={review} onSaved={() => setSent(true)} />
      ))}
      {!own.some((r) => r.target_type === 'provider') && (
        <div className={cn(PANEL, 'space-y-3')}>
          <h3 className="text-base">Залишити відгук</h3>
          <ServiceReviewForm target={{ target_type: 'provider', target_id: businessId }} onSaved={() => setSent(true)} />
        </div>
      )}
    </>
  )
}

function GuestPrompt() {
  const [params] = useSearchParams()
  const remember = () => {
    const next = new URLSearchParams(params)
    next.set(REVIEW_PARAM, '1')
    rememberReturn(`${window.location.pathname.replace(/^\/servis/, '')}?${next}`)
  }
  return (
    <div className={cn(PANEL, 'space-y-3')}>
      <p className="text-muted">Щоб залишити відгук, увійдіть або зареєструйтесь. Після входу повернемо вас до форми.</p>
      <div className="flex flex-wrap gap-3">
        <Link to="/login" className={cn('btn-primary px-5 max-sm:w-full', FOCUS_RING)} onClick={remember}>Увійти</Link>
        <Link to="/register" className={cn('btn-secondary px-5 max-sm:w-full', FOCUS_RING)} onClick={remember}>Зареєструватися</Link>
      </div>
    </div>
  )
}

export default function BusinessReviews({ businessId }: { businessId: number }) {
  const [params] = useSearchParams()
  const me = useMe()
  const loggedIn = Boolean(getAccessToken())
  const ref = useRef<HTMLElement>(null)
  const returned = params.has(REVIEW_PARAM)
  const ready = !loggedIn || !me.isPending

  // Після входу ведемо одразу до форми.
  useEffect(() => {
    if (!returned || !ready) return
    const frame = requestAnimationFrame(() => {
      ref.current?.scrollIntoView({ block: 'start', behavior: 'instant' })
      ref.current?.focus({ preventScroll: true })
    })
    return () => cancelAnimationFrame(frame)
  }, [returned, ready])

  return (
    <section ref={ref} tabIndex={-1} aria-labelledby="business-reviews" className="scroll-mt-24 space-y-4 outline-none">
      <h2 id="business-reviews" className="section-title-sm">Відгуки</h2>
      <PublishedReviews businessId={businessId} />
      {!loggedIn ? <GuestPrompt /> : me.data ? <MemberReview businessId={businessId} userId={me.data.id} /> : null}
    </section>
  )
}
