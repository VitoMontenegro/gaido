import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { catalogApi, resolveMediaUrl } from '@gaido/api-client/api/client'
import { infoApi } from '@gaido/api-client/api/info'
import { pageTitle } from '@gaido/site-urls/brand'
import Breadcrumbs from '../components/Breadcrumbs'
import { sanitizeHtml } from '../lib/html'
import { Seo } from '../lib/seo'

const DEFAULT_CATEGORIES = [
  { slug: 'visas', title: 'Візи й правила в’їзду', description: 'Безвіз, шенгенські правила, терміни перебування та вимоги на кордоні.' },
  { slug: 'temporary_protection', title: 'Тимчасовий захист', description: 'Умови продовження, права, реєстрація та актуальні зміни в країнах ЄС.' },
  { slug: 'transport', title: 'Транспорт з/до України', description: 'Потяги Укрзалізниці, міжнародні автобуси, пересадки та аеропорти.' },
  { slug: 'tourism_news', title: 'Новини туризму', description: 'Ключові оновлення авіакомпаній, кордонів та туристичних напрямків.' },
  { slug: 'tips', title: 'Поради мандрівникам', description: 'Страхування, зв’язок, документи та практичні пам’ятки для поїздок.' },
]

function fmtDate(s?: string | null) {
  if (!s) return ''
  return new Date(s).toLocaleDateString('uk-UA', { day: 'numeric', month: 'long', year: 'numeric' })
}

export function InfoHubPage() {
  const { category = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const country = params.get('country') ?? ''
  const q = params.get('q') ?? ''

  const { data, isLoading } = useQuery({
    queryKey: ['info-articles', category, country, q],
    queryFn: () => infoApi.list({ category: category || undefined, country: country || undefined, q: q || undefined, limit: 30 }),
    staleTime: 60_000,
  })
  const { data: countriesData } = useQuery({
    queryKey: ['geo-countries'],
    queryFn: () => catalogApi.countries(),
    staleTime: 10 * 60_000,
  })

  const categories = data?.categories?.length ? data.categories : DEFAULT_CATEGORIES
  const activeCat = categories.find((c) => c.slug === category)
  const items = data?.items ?? []
  const heading = activeCat ? activeCat.title : 'Корисна інформація для мандрівників'
  const description = activeCat
    ? activeCat.description
    : 'Візові правила, тимчасовий захист, потяги й автобуси з/до України, новини туризму та практичні поради.'
  const path = category ? `/info/${category}` : '/info'

  return (
    <>
      <Seo title={pageTitle(heading)} description={description} path={path} />
      <Breadcrumbs
        items={activeCat ? [{ label: 'Корисна інформація', to: '/info' }, { label: activeCat.title }] : [{ label: 'Корисна інформація' }]}
        currentPath={path}
      />
      <div className="container-site py-6 md:py-10">
        <h1 className="section-title mb-2 text-2xl md:text-3xl">{heading}</h1>
        <p className="mb-6 max-w-3xl text-sm text-muted md:text-base">{description}</p>

        <div className="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
          {categories.map((c) => {
            const on = c.slug === category
            return (
              <Link
                key={c.slug}
                to={on ? '/info' : `/info/${c.slug}`}
                className={`rounded-2xl border p-3.5 transition ${
                  on ? 'border-teal bg-teal text-white' : 'border-border bg-surface text-ink hover:border-teal'
                }`}
              >
                <p className="font-semibold">{c.title}</p>
                <p className={`mt-1 line-clamp-2 text-xs ${on ? 'text-white/85' : 'text-muted'}`}>{c.description}</p>
              </Link>
            )
          })}
        </div>

        <div className="mb-6 flex flex-wrap items-center gap-3">
          <input
            className="input max-w-sm"
            placeholder="Пошук за темою…"
            value={q}
            onChange={(e) => {
              const next = new URLSearchParams(params)
              if (e.target.value) next.set('q', e.target.value)
              else next.delete('q')
              setParams(next, { replace: true })
            }}
          />
          <select
            className="input w-auto min-w-44"
            value={country}
            aria-label="Країна"
            onChange={(e) => {
              const next = new URLSearchParams(params)
              if (e.target.value) next.set('country', e.target.value)
              else next.delete('country')
              setParams(next, { replace: true })
            }}
          >
            <option value="">Усі країни</option>
            {(countriesData?.items ?? []).map((c) => (
              <option key={c.id} value={c.slug}>
                {c.name}
              </option>
            ))}
          </select>
        </div>

        {isLoading ? (
          <p className="text-sm text-muted">Завантаження матеріалів…</p>
        ) : items.length === 0 ? (
          <div className="card text-sm text-stone-600">
            У цьому розділі поки немає опублікованих матеріалів. Редакція Gaido регулярно додає перевірені памʼятки та оновлення.
          </div>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((it) => {
              const cover = it.cover_image_url ? resolveMediaUrl(it.cover_image_url) : ''
              const catSlug = it.info_category || 'tips'
              return (
                <Link
                  key={it.id}
                  to={`/info/${catSlug}/${it.slug}`}
                  className="group card flex h-full flex-col overflow-hidden p-0 transition hover:shadow-md"
                >
                  {cover && (
                    <div className="aspect-16/9 w-full overflow-hidden bg-sand-100">
                      <img src={cover} alt={it.title} loading="lazy" className="h-full w-full object-cover transition group-hover:scale-105" />
                    </div>
                  )}
                  <div className="flex flex-1 flex-col p-4">
                    <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
                      {it.country_name && <span className="font-medium text-teal">{it.country_name}</span>}
                      {it.verified_at && <span>Перевірено: {fmtDate(it.verified_at)}</span>}
                    </div>
                    <h2 className="mt-1.5 font-display text-lg font-bold text-ink group-hover:text-teal">{it.title}</h2>
                    {it.excerpt && <p className="mt-1.5 line-clamp-3 text-sm text-muted">{it.excerpt}</p>}
                    {it.source_name && <p className="mt-auto pt-3 text-xs text-muted-light">Джерело: {it.source_name}</p>}
                  </div>
                </Link>
              )
            })}
          </div>
        )}

        <div className="mt-10 rounded-2xl border border-amber-200 bg-amber-50/70 p-4 text-xs text-amber-950">
          <p className="font-semibold">Важливо щодо актуальності правил</p>
          <p className="mt-1">
            Інформація носить довідковий характер. Перед поїздкою обовʼязково перевіряйте чинні вимоги вʼїзду та тимчасового захисту на
            офіційних сайтах МЗС України, ДПСУ та міграційних служб країни призначення.
          </p>
        </div>
      </div>
    </>
  )
}

export function InfoArticlePage() {
  const { category = 'tips', slug = '' } = useParams()
  const { data: article, isLoading, isError } = useQuery({
    queryKey: ['info-article', slug],
    queryFn: () => infoApi.get(slug),
    enabled: !!slug,
  })

  if (isLoading) return <div className="container-site py-10 text-muted">Завантаження…</div>
  if (isError || !article) {
    return (
      <div className="container-site py-10">
        <p className="text-red-600">Матеріал не знайдено.</p>
        <Link to="/info" className="mt-3 inline-block text-teal hover:underline">
          ← До розділу «Корисна інформація»
        </Link>
      </div>
    )
  }

  const catInfo = DEFAULT_CATEGORIES.find((c) => c.slug === (article.info_category || category))
  const path = `/info/${article.info_category || category}/${article.slug}`
  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': article.info_category === 'tourism_news' ? 'NewsArticle' : 'Article',
    headline: article.title,
    description: article.excerpt,
    datePublished: article.published_at || article.updated_at,
    dateModified: article.verified_at || article.updated_at,
  }

  return (
    <>
      <Seo
        title={pageTitle(article.title)}
        description={article.excerpt || article.title}
        path={path}
        image={article.cover_image_url}
        jsonLd={[jsonLd]}
      />
      <Breadcrumbs
        items={[
          { label: 'Корисна інформація', to: '/info' },
          ...(catInfo ? [{ label: catInfo.title, to: `/info/${catInfo.slug}` }] : []),
          { label: article.title },
        ]}
        currentPath={path}
      />
      <article className="container-site max-w-3xl py-8">
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
          {article.country_name && (
            <Link to={`/countries/${article.country_slug}`} className="rounded-full bg-teal/10 px-2.5 py-0.5 font-medium text-teal hover:underline">
              {article.country_name}
            </Link>
          )}
          {article.verified_at && <span>Перевірено: {fmtDate(article.verified_at)}</span>}
        </div>
        <h1 className="mt-3 font-display text-3xl font-bold text-ink">{article.title}</h1>
        {article.excerpt && <p className="mt-3 text-base text-muted">{article.excerpt}</p>}

        {article.requires_official_check && (
          <div className="mt-5 rounded-2xl border border-amber-300 bg-amber-50 p-4 text-sm text-amber-950" role="note">
            <p className="font-semibold">Перевірте на офіційному сайті</p>
            <p className="mt-1">
              Правила вʼїзду, віз і тимчасового захисту можуть змінюватися. Обовʼязково уточнюйте актуальні вимоги в офіційному джерелі
              перед поїздкою.
            </p>
          </div>
        )}

        {article.cover_image_url && (
          <img
            src={resolveMediaUrl(article.cover_image_url)}
            alt={article.title}
            className="mt-6 aspect-16/9 w-full rounded-2xl object-cover"
          />
        )}

        {article.body_html && (
          <div
            className="excursion-body mt-6"
            dangerouslySetInnerHTML={{ __html: sanitizeHtml(article.body_html) }}
          />
        )}

        {article.source_url && (
          <div className="mt-8 rounded-2xl border border-border bg-sand-50 p-4 text-sm">
            <p className="font-medium text-ink">Офіційне джерело</p>
            <a
              href={article.source_url}
              target="_blank"
              rel="noopener noreferrer nofollow"
              className="mt-1 inline-block break-all text-teal hover:underline"
            >
              {article.source_name || article.source_url} ↗
            </a>
          </div>
        )}
      </article>
    </>
  )
}
