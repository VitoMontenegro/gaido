import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useParams } from 'react-router-dom'
import { MapPinIcon } from '@heroicons/react/24/solid'
import { classifiedsApi } from '@gaido/api-client/api/classifieds'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import Breadcrumbs from '../components/Breadcrumbs'
import { FOCUS_RING } from '../components/catalog/focusRing'
import ClassifiedContacts from '../components/forum/ClassifiedContacts'
import ComplaintButton from '../components/forum/ComplaintButton'
import RecommendButton from '../components/forum/RecommendButton'
import BusinessGallery from '../components/provider/BusinessGallery'
import {
  classifiedDate,
  classifiedIdFromRef,
  classifiedPath,
  classifiedRef,
  FORUM_PATH,
  forumHref,
  MY_CLASSIFIEDS_PATH,
  priceLabel,
  rubricLabel,
  rubricPath,
} from '../lib/classifieds'
import { usePageMeta } from '../hooks/usePageMeta'
import { parseJsonLd, Seo } from '../lib/seo'
import ForumNotFoundPage from './ForumNotFoundPage'

const PANEL = 'rounded-[28px] border border-divider bg-surface p-5 md:p-6'

export default function ClassifiedPage() {
  const { ref = '' } = useParams()
  const { search, hash } = useLocation()
  const { data: me } = useMe()
  const id = classifiedIdFromRef(ref)
  const query = useQuery({
    queryKey: ['classified', id, me?.id ?? 0],
    queryFn: ({ signal }) => classifiedsApi.get(id, signal),
    enabled: id > 0,
    retry: false,
    refetchOnMount: 'always',
  })
  const metaQuery = usePageMeta(query.data ? classifiedPath(query.data) : FORUM_PATH, Boolean(query.data))
  const meta = metaQuery.data

  if (!id || getApiErrorCode(query.error) === 'NOT_FOUND') {
    return <ForumNotFoundPage title="Оголошення не знайдено" text="Можливо, його вже зняли або термін публікації минув." />
  }

  const item = query.data
  if (!item) {
    return (
      <div className="container-site py-8">
        {query.isError ? (
          <div className="space-y-4 py-8 text-center" role="alert">
            <h1 className="section-title">Не вдалося завантажити сторінку</h1>
            <button type="button" className={cn('btn-primary px-5', FOCUS_RING)} onClick={() => void query.refetch()}>
              Спробувати ще раз
            </button>
          </div>
        ) : (
          <div className="h-96 animate-pulse rounded-[28px] bg-sand-100" role="status" aria-label="Завантаження" />
        )}
      </div>
    )
  }

  if (ref !== classifiedRef(item)) return <Navigate to={{ pathname: classifiedPath(item), search, hash }} replace />

  const price = priceLabel(item)

  return (
    <>
      {meta && meta.found !== false ? (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || classifiedPath(item)}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      ) : (
        metaQuery.isError && <Seo title={pageTitle(item.title)} description={item.description} path={classifiedPath(item)} image={item.photos[0]} />
      )}
      <Breadcrumbs
        schema={false}
        items={[{ label: 'Форум', to: FORUM_PATH }, { label: rubricLabel(item.rubric), to: rubricPath(item.rubric) }, { label: item.title }]}
      />

      <article className="container-site space-y-6 py-6 md:py-8">
        <header className="space-y-3">
          <Link to={forumHref({ rubric: item.rubric, category: item.category.slug })} className={cn('link-accent inline-flex min-h-11 items-center rounded text-sm', FOCUS_RING)}>
            {item.category.name}
          </Link>
          <h1 className="section-title wrap-anywhere">{item.title}</h1>
          {price && <p className="text-2xl font-medium text-ink">{price}</p>}
          <p className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-ink">
            {item.city_name && (
              <span className="inline-flex items-center gap-1">
                <MapPinIcon className="h-4 w-4 text-teal" aria-hidden />
                {item.city_name}
              </span>
            )}
            <span className="wrap-anywhere">Автор: {item.author.name}</span>
            {item.published_at && <span className="text-muted">{classifiedDate(item.published_at)}</span>}
          </p>
        </header>

        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
          {item.photos.length > 0 && (
            <div className="min-w-0 lg:col-start-1">
              <BusinessGallery key={item.id} photos={item.photos} name={item.title} />
            </div>
          )}
          <aside className={cn(PANEL, 'min-w-0 space-y-3 lg:sticky lg:top-24 lg:col-start-2 lg:row-span-2 lg:row-start-1')} aria-label="Дії з оголошенням">
            {item.is_own && (
              <p className="rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink">
                Це ваше оголошення.{' '}
                <Link to={MY_CLASSIFIEDS_PATH} className={cn('link-accent rounded text-sm', FOCUS_RING)}>Керувати</Link>
              </p>
            )}
            <ClassifiedContacts key={item.id} item={item} showChannels />
            <RecommendButton key={`r${item.id}`} item={item} />
            <div className="text-center">
              <ComplaintButton item={item} />
            </div>
          </aside>
          <section className={cn(PANEL, 'min-w-0 lg:col-start-1')}>
            <h2 className="section-title-sm mb-3">Опис</h2>
            <p className="whitespace-pre-wrap text-ink wrap-anywhere">{item.description}</p>
          </section>
        </div>
      </article>
    </>
  )
}
