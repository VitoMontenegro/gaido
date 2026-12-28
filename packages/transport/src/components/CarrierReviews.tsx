import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { transportApi } from '@gaido/api-client/api/transport'
import ReviewCard from './ReviewCard'

export default function CarrierReviews({ providerId, name }: { providerId: number; name: string }) {
  const { data, isError, refetch } = useQuery({
    queryKey: ['transport-reviews', 'carrier', providerId],
    queryFn: () => transportApi.reviews({ provider_id: providerId, limit: 4 }),
  })

  return (
    <section aria-labelledby="carrier-reviews" className="space-y-4 rounded-3xl bg-surface p-5 shadow-[0_4px_24px_rgba(0,0,0,0.05)] md:p-6">
      <h2 id="carrier-reviews" className="font-display text-xl font-bold uppercase text-ink [overflow-wrap:anywhere]">Відгуки про {name}</h2>
      {isError ? (
        <p className="text-muted">
          Не вдалося завантажити відгуки.{' '}
          <button type="button" className="link-accent min-h-11" onClick={() => void refetch()}>Спробувати ще раз</button>
        </p>
      ) : !data ? (
        <p className="text-muted">Завантаження…</p>
      ) : data.items.length === 0 ? (
        <p className="text-muted">Про цього перевізника ще немає відгуків</p>
      ) : (
        <>
          <ul className="grid gap-4 md:grid-cols-2">
            {data.items.map((review, i) => (
              <li key={review.id} className="min-w-0">
                <ReviewCard review={review} index={i} showDate />
              </li>
            ))}
          </ul>
          <Link to={`/reviews?provider_id=${providerId}`} className="inline-flex min-h-11 items-center font-medium text-teal-deep hover:underline">
            Усі відгуки про перевізника ({data.total}) →
          </Link>
        </>
      )}
    </section>
  )
}
