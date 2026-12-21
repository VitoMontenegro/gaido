import { Link, useSearchParams } from 'react-router-dom'
import { useInfiniteQuery } from '@tanstack/react-query'
import { reviewsApi } from '@gaido/api-client/api/reviews'
import { ReviewQuote } from '../components/HomeReviews'
import AllReviewPhotos from '../components/reviews/AllReviewPhotos'
import { Seo } from '../lib/seo'
import { reviewsSchema } from '../lib/reviewsSchema'

export default function AllReviewsPage() {
  const [params] = useSearchParams()
  const tours = params.get('type') === 'tours'
  const { data, isLoading, isError, hasNextPage, fetchNextPage, isFetchingNextPage } = useInfiniteQuery({
    queryKey: ['reviews', tours ? 'tours' : 'all'], queryFn: ({ pageParam }) => reviewsApi.list({ type: tours ? 'tours' : undefined, limit: 12, offset: pageParam }),
    initialPageParam: 0, getNextPageParam: (page) => page.offset + page.items.length < page.total && page.items.length ? page.offset + page.items.length : undefined,
  })
  const items = data?.pages.flatMap(page => page.items) ?? []
  const first = data?.pages[0]
  const title = tours ? 'Відгуки про тури | Gaido UA' : 'Відгуки мандрівників про екскурсії | Gaido UA'
  const path = tours ? '/reviews?type=tours' : '/reviews'
  return <>
    <Seo title={title} description={tours ? 'Відгуки та фото мандрівників про тури українською на Gaido UA.' : 'Відгуки та фото мандрівників про екскурсії українською на Gaido UA.'} path={path} jsonLd={reviewsSchema(items, path)} />
    <main className="container-site py-10">
      <Link to={tours ? '/tours' : '/'} className="text-brand-700 hover:underline">{tours ? '← До турів' : '← На головну'}</Link>
      <h1 className="font-display mt-5 text-3xl font-bold text-stone-900 md:text-4xl">{tours ? 'Відгуки про тури' : 'Відгуки мандрівників'}</h1>
      <p className="mt-2 text-stone-500">{tours ? 'Фото та враження від турів та організаторів' : 'Фото та враження від екскурсій'}</p>
      {first && <p className="mt-2 text-muted">{first.total} відгуків{first.rating_count ? <> · <span className="text-[#ffe72f]" aria-hidden="true">★</span> {first.rating_avg?.toFixed(1)}</> : null}</p>}
      <div className="mt-8"><AllReviewPhotos type={tours ? 'tours' : undefined} title={tours ? 'ФОТОГРАФІЇ З ТУРІВ' : undefined} /></div>
      <h2 className="font-display mb-5 text-2xl font-bold text-stone-900">{tours ? 'Відгуки про тури' : 'Відгуки мандрівників'}</h2>
      {isLoading ? <p className="mt-8">Завантаження відгуків…</p> : isError ? <p className="mt-8">Не вдалося завантажити відгуки. Спробуйте пізніше.</p> : items.length === 0 ? <p className="mt-8">Поки немає відгуків.</p> : <div className="space-y-4">{items.map(review => <ReviewQuote key={review.id} review={review} full />)}</div>}
      {hasNextPage && <div className="mt-8 text-center"><button type="button" className="btn-secondary" disabled={isFetchingNextPage} onClick={() => fetchNextPage()}>{isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}</button></div>}
    </main>
  </>
}
