import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { CheckBadgeIcon, GlobeAltIcon, MapPinIcon, StarIcon } from '@heroicons/react/24/solid'
import { discoverApi } from '@gaido/api-client/api/discover'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { jobsApi } from '@gaido/api-client/api/jobs'
import { seoApi } from '@gaido/api-client/api/seo'
import { FORMAT_LABELS, LANG_LABELS, RESPONSE_LABELS, type PublicProvider } from '@gaido/api-client/api/types/discover'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesUrl } from '@gaido/site-urls/site'
import { cn } from '@gaido/ui-primitives/cn'
import FavoriteButton from '@gaido/ui-primitives/FavoriteButton'
import Breadcrumbs, { type BreadcrumbItem } from '../components/Breadcrumbs'
import { FOCUS_RING } from '../components/catalog/focusRing'
import JobCard from '../components/jobs/JobCard'
import BusinessContacts from '../components/provider/BusinessContacts'
import BusinessGallery from '../components/provider/BusinessGallery'
import BusinessTabs from '../components/provider/BusinessTabs'
import BusinessReviews from '../components/reviews/BusinessReviews'
import { CATALOG_PATH, catalogPath } from '../lib/catalogUrl'
import { plural } from '../lib/plural'
import { parseJsonLd, Seo } from '../lib/seo'

const PANEL = 'rounded-[28px] border border-divider bg-surface p-5 md:p-6'

function crumbs(data: PublicProvider): BreadcrumbItem[] {
  const out: BreadcrumbItem[] = []
  if (data.category) {
    out.push({ label: data.category.name, to: catalogPath(data.category.slug, '') })
    if (data.city_slug && data.city_name) out.push({ label: data.city_name, to: catalogPath(data.category.slug, data.city_slug) })
  }
  return [...out, { label: data.display_name }]
}

/** Опис бізнесу, а якщо є вакансії — дві вкладки. Вибрана вкладка живе в адресі. */
function BusinessBody({ businessId, about }: { businessId: number; about: ReactNode }) {
  const [params, setParams] = useSearchParams()
  const jobs = useQuery({
    queryKey: ['jobs', 'provider', businessId],
    queryFn: ({ signal }) => jobsApi.list({ provider: businessId }, { limit: 60 }, signal),
    staleTime: 60_000,
  })
  const items = jobs.data?.items ?? []
  const requested = params.get('tab') === 'vakansii'
  if (items.length === 0 && !requested) return <div className="space-y-6">{about}</div>

  return (
    <BusinessTabs
      active={requested ? 'vakansii' : 'about'}
      onSelect={(id) => {
        const next = new URLSearchParams(params)
        if (id === 'vakansii') next.set('tab', id)
        else next.delete('tab')
        setParams(next, { replace: true, preventScrollReset: true })
      }}
      tabs={[
        { id: 'about', label: 'Про бізнес', content: about },
        {
          id: 'vakansii',
          label: items.length > 0 ? `Вакансії (${jobs.data?.total})` : 'Вакансії',
          content: jobs.isPending ? (
            <div className="h-40 animate-pulse rounded-[28px] bg-sand-100" role="status" aria-label="Завантаження" />
          ) : jobs.isError ? (
            <div className={cn(PANEL, 'space-y-3')} role="alert">
              <p className="text-muted">Не вдалося завантажити вакансії.</p>
              <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void jobs.refetch()}>Спробувати ще раз</button>
            </div>
          ) : items.length === 0 ? (
            <p className={cn(PANEL, 'text-muted')}>Відкритих вакансій зараз немає.</p>
          ) : (
            <ul className="grid gap-4 sm:grid-cols-2">
              {items.map((job) => (
                <li key={job.id}>
                  <JobCard job={job} showCompany={false} />
                </li>
              ))}
            </ul>
          ),
        },
      ]}
    />
  )
}

export default function ProviderPage() {
  const { slug = '' } = useParams()
  const business = useQuery({
    queryKey: ['provider', slug],
    queryFn: () => discoverApi.provider(slug),
    enabled: Boolean(slug),
    retry: false,
  })
  // Заголовок, опис і noindex ті самі, що в серверному HTML.
  const metaPath = servicesUrl(`/provider/${slug}`)
  const meta = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    enabled: Boolean(slug),
    staleTime: 300_000,
  }).data

  if (business.isPending) {
    return (
      <div className="container-site py-8">
        <div className="h-96 animate-pulse rounded-[28px] bg-sand-100" role="status" aria-label="Завантаження" />
      </div>
    )
  }

  const data = business.data
  if (!data) {
    const missing = getApiErrorCode(business.error) === 'NOT_FOUND'
    return (
      <div className="container-site space-y-4 py-16 text-center" role="alert">
        {missing && <Seo title={pageTitle('Бізнес не знайдено')} noIndex />}
        <h1 className="section-title">{missing ? 'Бізнес не знайдено' : 'Не вдалося завантажити сторінку'}</h1>
        <div className="flex flex-wrap justify-center gap-3">
          {!missing && (
            <button type="button" className={cn('btn-primary px-5', FOCUS_RING)} onClick={() => void business.refetch()}>
              Спробувати ще раз
            </button>
          )}
          <Link to={CATALOG_PATH} className={cn('btn-secondary px-5', FOCUS_RING)}>До каталогу</Link>
        </div>
      </div>
    )
  }

  const points = data.points ?? []
  const photos = data.photos?.length ? data.photos : data.avatar_url ? [data.avatar_url] : []
  // Основна послуга повторює назву й опис бізнесу — окремо її не показуємо.
  const offerings = (data.offerings ?? []).filter(
    (o) => o.title !== data.display_name || (o.description && o.description !== data.about),
  )
  const formats = (data.formats ?? []).filter((f) => f !== 'online')
  const online = data.formats?.includes('online')
  const langs = (data.languages ?? []).map((l) => LANG_LABELS[l] ?? l).join(', ')
  const about = (
    <>
    {data.about && (
      <section className={PANEL}>
        <h2 className="section-title-sm mb-3">Опис</h2>
        <p className="whitespace-pre-wrap text-ink wrap-anywhere">{data.about}</p>
      </section>
    )}

    {offerings.length > 0 && (
      <section aria-labelledby="business-services">
        <h2 id="business-services" className="section-title-sm mb-4">Послуги</h2>
        <ul className="grid gap-4 sm:grid-cols-2">
          {offerings.map((o) => (
            <li key={o.id} className={PANEL}>
              <h3 className="text-base wrap-anywhere">{o.title}</h3>
              {o.description && o.description !== data.about && (
                <p className="mt-2 whitespace-pre-wrap text-sm text-muted wrap-anywhere">{o.description}</p>
              )}
            </li>
          ))}
        </ul>
      </section>
    )}

    {points.length > 0 && (
      <section aria-labelledby="business-addresses">
        <h2 id="business-addresses" className="section-title-sm mb-4">Адреси</h2>
        <ul className="space-y-3">
          {points.map((p) => (
            <li key={p.id} className={cn(PANEL, 'text-sm wrap-anywhere')}>
              <p className="font-medium text-ink">{p.address_text || p.label}</p>
              {p.district && p.district !== p.label && <p className="text-muted">{p.district}</p>}
              {p.hours_text && <p className="text-muted">{p.hours_text}</p>}
              {/* Текст неточної адреси приходить лише власникові. */}
              {p.address_text && p.address_visibility && p.address_visibility !== 'exact' && (
                <p className="mt-1 text-muted">Цю адресу бачите лише ви: відвідувачам вона не показується.</p>
              )}
            </li>
          ))}
        </ul>
      </section>
    )}
    </>
  )

  return (
    <>
      {meta && (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || `/provider/${slug}`}
          image={meta.og_image}
          noIndex={meta.no_index || meta.found === false || data.preview}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      )}
      <Breadcrumbs schema={false} items={crumbs(data)} />

      <article className="container-site space-y-6 py-6 md:py-8">
        {data.preview && (
          <p className="rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink">
            Це попередній перегляд: сторінку бачите лише ви, бізнес ще не в каталозі.
          </p>
        )}

        <header className="space-y-3">
          {(data.is_verified || online) && (
            <ul className="flex flex-wrap gap-2">
              {data.is_verified && (
                <li className="inline-flex items-center gap-1 rounded-md border border-divider bg-surface px-2 py-1 text-xs font-medium text-ink">
                  <CheckBadgeIcon className="h-4 w-4 text-teal" aria-hidden />
                  Перевірено
                </li>
              )}
              {online && (
                <li className="inline-flex items-center gap-1 rounded-md border border-divider bg-surface px-2 py-1 text-xs font-medium text-ink">
                  <GlobeAltIcon className="h-4 w-4 text-teal" aria-hidden />
                  Онлайн
                </li>
              )}
            </ul>
          )}
          <div className="flex items-start justify-between gap-3">
            <h1 className="section-title min-w-0 wrap-anywhere">{data.display_name}</h1>
            {!data.preview && (
              <FavoriteButton
                targetType="PROVIDER"
                targetId={data.id}
                name={data.display_name}
                className="vezu-focus h-11 w-11 shrink-0 border border-divider sm:h-11 sm:w-11 [&>svg]:h-5 [&>svg]:w-5"
              />
            )}
          </div>
          {data.profession && <p className="text-ink">{data.profession}</p>}
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted">
            {data.category && <span>{data.category.name}</span>}
            {data.city_name && (
              <span className="inline-flex items-center gap-1">
                <MapPinIcon className="h-4 w-4 text-teal" aria-hidden />
                {data.city_name}
              </span>
            )}
            {data.rating_count > 0 && (
              <span className="inline-flex items-center gap-1">
                <StarIcon className="h-4 w-4 text-brand-500" aria-hidden />
                <span className="sr-only">Рейтинг</span>
                {data.rating_avg.toLocaleString('uk-UA', { minimumFractionDigits: 1, maximumFractionDigits: 1 })} · {data.rating_count}{' '}
                {plural(data.rating_count, 'відгук', 'відгуки', 'відгуків')}
              </span>
            )}
            {formats.length > 0 && <span>{formats.map((f) => FORMAT_LABELS[f] ?? f).join(' · ')}</span>}
            {langs && <span>Мови: {langs}</span>}
            {data.response_hours && <span>Відповідає {RESPONSE_LABELS[data.response_hours] ?? data.response_hours}</span>}
          </div>
        </header>

        {/* На телефоні контакти йдуть одразу після фото, на широкому екрані — праворуч. */}
        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
          {photos.length > 0 && (
            <div className="min-w-0 lg:col-start-1">
              <BusinessGallery key={data.id} photos={photos} name={data.display_name} />
            </div>
          )}
          <div className="min-w-0 lg:sticky lg:top-24 lg:col-start-2 lg:row-span-2 lg:row-start-1">
            <BusinessContacts key={data.id} business={data} />
          </div>
          <div className="min-w-0 lg:col-start-1">
            <BusinessBody key={data.id} businessId={data.id} about={about} />
            {!data.preview && (
              <div className="mt-8">
                <BusinessReviews key={data.id} businessId={data.id} />
              </div>
            )}
          </div>
        </div>
      </article>
    </>
  )
}
