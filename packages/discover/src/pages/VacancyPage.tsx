import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useLocation, useParams } from 'react-router-dom'
import { CheckBadgeIcon, MapPinIcon } from '@heroicons/react/24/solid'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { jobsApi } from '@gaido/api-client/api/jobs'
import { seoApi } from '@gaido/api-client/api/seo'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesUrl } from '@gaido/site-urls/site'
import { cn } from '@gaido/ui-primitives/cn'
import Breadcrumbs from '../components/Breadcrumbs'
import { FOCUS_RING } from '../components/catalog/focusRing'
import JobApply from '../components/jobs/JobApply'
import { jobDate, jobIdFromRef, jobListHref, jobPath, jobPlace, jobRef, languageLabel } from '../lib/jobs'
import { parseJsonLd, Seo } from '../lib/seo'

const PANEL = 'rounded-[28px] border border-divider bg-surface p-5 md:p-6'

function Missing() {
  return (
    <>
      <Seo title={pageTitle('Вакансію не знайдено')} noIndex />
      <div className="container-site py-16 text-center md:py-24">
        <h1 className="section-title">Вакансію не знайдено</h1>
        <p className="mx-auto mt-3 max-w-md text-muted">Можливо, її вже закрили або термін публікації минув.</p>
        <Link to="/vakansii" className={cn('btn-primary mt-8 px-5', FOCUS_RING)}>Усі вакансії</Link>
      </div>
    </>
  )
}

export default function VacancyPage() {
  const { ref = '' } = useParams()
  const { search, hash } = useLocation()
  const id = jobIdFromRef(ref)
  const query = useQuery({
    queryKey: ['job', id],
    queryFn: ({ signal }) => jobsApi.get(id, signal),
    enabled: id > 0,
    retry: false,
    refetchOnMount: 'always',
  })

  // Заголовок, опис, canonical і розмітка ті самі, що в серверному HTML.
  const metaPath = servicesUrl(query.data ? jobPath(query.data) : '/vakansii')
  const metaQuery = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    enabled: Boolean(query.data),
    refetchOnMount: 'always',
  })
  const meta = metaQuery.data

  if (!id || getApiErrorCode(query.error) === 'NOT_FOUND') return <Missing />

  const job = query.data
  if (!job) {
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

  if (ref !== jobRef(job)) return <Navigate to={{ pathname: jobPath(job), search, hash }} replace />

  const sections: Array<[string, string]> = [
    ['Опис', job.description],
    ['Вимоги', job.requirements],
    ['Умови', job.conditions],
  ]
  const facts: Array<[string, string]> = [
    ['Графік', job.schedule_text],
    ['Оплата', job.salary_text],
    ['Мова', languageLabel(job.language)],
    ['Опубліковано', jobDate(job.published_at)],
    ['Актуальна до', jobDate(job.expires_at)],
  ]

  return (
    <>
      {meta && meta.found !== false ? (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || jobPath(job)}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      ) : (
        metaQuery.isError && <Seo title={pageTitle(`${job.title} — ${job.company}`)} description={job.description} path={jobPath(job)} />
      )}
      <Breadcrumbs schema={false} items={[{ label: 'Вакансії', to: '/vakansii' }, { label: job.title }]} />

      <article className="container-site space-y-6 py-6 md:py-8">
        <header className="space-y-3">
          {job.category && (
            <Link to={jobListHref({ category: job.category.slug })} className={cn('link-accent inline-flex min-h-11 items-center rounded text-sm', FOCUS_RING)}>
              {job.category.name}
            </Link>
          )}
          <h1 className="section-title wrap-anywhere">{job.title}</h1>
          <p className="flex flex-wrap items-center gap-x-4 gap-y-1 text-ink">
            <Link to={`/provider/${job.business.slug}`} className={cn('link-accent inline-flex min-h-11 items-center rounded wrap-anywhere', FOCUS_RING)}>
              {job.company}
            </Link>
            {job.business.is_verified && (
              <span className="inline-flex items-center gap-1 text-sm">
                <CheckBadgeIcon className="h-4 w-4 text-teal" aria-hidden />
                Перевірено
              </span>
            )}
            <span className="inline-flex items-center gap-1 text-sm">
              <MapPinIcon className="h-4 w-4 text-teal" aria-hidden />
              {jobPlace(job)}
            </span>
          </p>
        </header>

        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
          <dl className={cn(PANEL, 'grid min-w-0 gap-3 sm:grid-cols-2 lg:col-start-1')}>
            {facts.map(([label, value]) =>
              value ? (
                <div key={label}>
                  <dt className="text-sm text-muted">{label}</dt>
                  <dd className="text-ink wrap-anywhere">{value}</dd>
                </div>
              ) : null,
            )}
          </dl>
          <div className="min-w-0 lg:sticky lg:top-24 lg:col-start-2 lg:row-span-2 lg:row-start-1">
            <JobApply key={job.id} job={job} />
          </div>
          <div className="min-w-0 space-y-6 lg:col-start-1">
            {sections.map(([title, text]) =>
              text ? (
                <section key={title} className={PANEL}>
                  <h2 className="section-title-sm mb-3">{title}</h2>
                  <p className="whitespace-pre-wrap text-ink wrap-anywhere">{text}</p>
                </section>
              ) : null,
            )}
          </div>
        </div>
      </article>
    </>
  )
}
