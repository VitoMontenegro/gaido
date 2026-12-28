import { Link, useSearchParams } from 'react-router-dom'
import { useInfiniteQuery } from '@tanstack/react-query'
import { transportApi } from '@gaido/api-client/api/transport'
import { pageTitle } from '@gaido/site-urls/brand'
import ReviewCard from '../components/ReviewCard'
import { Seo } from '../lib/seo'

const PAGE_SIZE = 24

export default function ReviewsPage() {
  const [params] = useSearchParams()
  // ?provider_id= — відгуки лише про одного перевізника.
  const providerId = Number(params.get('provider_id'))
  const carrier = Number.isSafeInteger(providerId) && providerId > 0 ? providerId : undefined

  const { data, isPending, isError, hasNextPage, fetchNextPage, isFetchingNextPage, refetch } = useInfiniteQuery({
    queryKey: ['transport-reviews', 'all', carrier],
    queryFn: ({ pageParam }) => transportApi.reviews({ provider_id: carrier, limit: PAGE_SIZE, offset: pageParam }),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
  })

  // Поки гортають, нові відгуки зсувають сторінки — повтори прибираємо.
  const items = [...new Map(data?.pages.flatMap((page) => page.items).map((r) => [r.id, r])).values()]
  const total = data?.pages.at(-1)?.total ?? 0

  return (
    <>
      <Seo
        title={pageTitle('Відгуки пасажирів')}
        description="Відгуки пасажирів про міжнародні перевезення та перевізників на Gaido UA."
        path="/reviews"
        noIndex={Boolean(data) && total === 0}
      />
      <div className="container-site py-6 min-[651px]:py-8">
        <Link to="/" className="vezu-focus inline-flex min-h-11 items-center gap-1.5 rounded-md font-medium text-teal-deep hover:underline">
          <span aria-hidden>←</span> Перевезення
        </Link>
        <h1 className="section-title mt-2">Відгуки пасажирів</h1>
        {carrier && (
          <p className="mt-2 text-muted">
            Показано відгуки про одного перевізника.{' '}
            <Link to="/reviews" className="vezu-focus inline-flex min-h-11 items-center font-medium text-teal-deep hover:underline">
              Усі відгуки
            </Link>
          </p>
        )}

        {isPending ? (
          <p className="mt-6 text-muted">Завантаження…</p>
        ) : isError && !data ? (
          <div className="mt-6 space-y-3">
            <p className="text-muted">Не вдалося завантажити відгуки.</p>
            <button type="button" className="vezu-btn vezu-btn--outline cursor-pointer" onClick={() => refetch()}>
              Спробувати ще раз
            </button>
          </div>
        ) : items.length === 0 ? (
          <p className="mt-6 text-muted">Відгуків поки немає.</p>
        ) : (
          <>
            <p className="mt-2 text-sm text-muted">Усього відгуків: {total}</p>
            <ul className="mt-5 grid gap-2.5 min-[651px]:grid-cols-2 min-[651px]:gap-4 min-[961px]:grid-cols-3">
              {items.map((review, i) => (
                <li key={review.id} className="min-w-0">
                  <ReviewCard review={review} index={i} />
                </li>
              ))}
            </ul>
            {hasNextPage && (
              <div className="mt-6 flex justify-center">
                <button type="button" className="vezu-btn vezu-btn--outline cursor-pointer" disabled={isFetchingNextPage} onClick={() => fetchNextPage()}>
                  {isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}
                </button>
              </div>
            )}
          </>
        )}
      </div>
    </>
  )
}
