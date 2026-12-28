import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { seoApi } from '@gaido/api-client/api/seo'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesUrl } from '@gaido/site-urls/site'
import ServiceReviewCard from '../components/reviews/ServiceReviewCard'
import { useServiceReviews } from '../hooks/useServiceReviews'
import { parseJsonLd, Seo } from '../lib/seo'

const PAGE_SIZE = 24

export default function ReviewsPage() {
  const { items, total, data, isPending, isError, hasNextPage, fetchNextPage, isFetchingNextPage, isFetchNextPageError, refetch } =
    useServiceReviews(PAGE_SIZE)
  // Заголовок, опис і noindex ті самі, що в серверному HTML.
  const metaPath = servicesUrl('/vidhuky')
  const meta = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    staleTime: 300_000,
  }).data

  return (
    <>
      <Seo
        title={meta?.title ?? pageTitle('Відгуки про сервіси')}
        description={meta?.description ?? 'Відгуки спільноти про українські бізнеси та послуги за кордоном.'}
        path={meta?.canonical || '/vidhuky'}
        image={meta?.og_image}
        noIndex={meta?.no_index || (Boolean(data) && total === 0)}
        jsonLd={parseJsonLd(meta?.json_ld)}
      />
      <div className="container-site py-6 min-[651px]:py-8">
        <Link to="/" className="vezu-focus inline-flex min-h-11 items-center gap-1.5 rounded-md font-medium text-teal-deep hover:underline">
          <span aria-hidden>←</span> Сервіси
        </Link>
        <h1 className="section-title mt-2">Відгуки спільноти</h1>

        {isPending ? (
          <div className="mt-5 h-60 animate-pulse rounded-[18px] bg-sand-100" role="status" aria-label="Завантаження" />
        ) : isError && !data ? (
          <div className="mt-6 space-y-3" role="alert">
            <p className="text-muted">Не вдалося завантажити відгуки.</p>
            <button type="button" className="vezu-btn vezu-btn--outline cursor-pointer" onClick={() => void refetch()}>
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
                  <ServiceReviewCard review={review} index={i} />
                </li>
              ))}
            </ul>
            {isFetchNextPageError && (
              <p className="mt-4 text-center text-red-700" role="alert">Не вдалося завантажити наступні відгуки.</p>
            )}
            {hasNextPage && (
              <div className="mt-6 flex justify-center">
                <button type="button" className="vezu-btn vezu-btn--outline cursor-pointer" disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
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
