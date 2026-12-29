import { Link, useParams } from 'react-router-dom'
import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { catalogApi, placePagesApi } from '@gaido/api-client/api/client'
import { infoApi } from '@gaido/api-client/api/info'
import Breadcrumbs from '../components/Breadcrumbs'
import CountriesDirectory from '../components/countries/CountriesDirectory'
import ExcursionCard from '../components/ExcursionCard'
import JournalArticleCard from '../components/JournalArticleCard'
import { PlaceBody, PlaceExcerpt } from '../components/PlacePageBlocks'
import SeoFaqSection from '../components/SeoFaqSection'
import { buildCountriesIndexJsonLd, buildExcursionListingJsonLd, buildPlaceJsonLd } from '../lib/excursionListingSchema'
import { resolveCountryCatalog } from '../lib/countryCatalog'
import GuideCard, { GuideCardGrid } from '../components/GuideCard'
import { Seo } from '../lib/seo'
import {
  buildFaqPageJsonLd,
  cityExcursionFaq,
  defaultCityIntro,
  placeFaqOrDefault,
  placeHeading,
  placeSeoDescription,
  placeSeoTitle,
  seoCityExcursionsDescription,
  seoCityExcursionsHeading,
  SEO_COUNTRIES_DESCRIPTION,
  SEO_COUNTRIES_HEADING,
} from '../lib/seoTemplates'
import { pageTitle } from '@gaido/site-urls/brand'
import { rankGuidesByExcursions } from '../lib/rankGuides'
import { trackCatalogEvent } from '../lib/funnelSession'

const CITY_EXCURSIONS_PAGE = 12

function BreadcrumbSkeleton() {
  return (
    <div className="border-b border-divider">
      <div className="container-site py-4">
        <div className="h-5 w-48 max-w-full animate-pulse rounded bg-sand-100" aria-hidden />
      </div>
    </div>
  )
}

function GuideGridSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {Array.from({ length: 4 }, (_, i) => (
        <div key={i} className="card h-[72px] animate-pulse bg-sand-100" aria-hidden />
      ))}
    </div>
  )
}

function ExcursionGridSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {Array.from({ length: 4 }, (_, i) => (
        <div key={i} className="overflow-hidden rounded-2xl bg-surface" aria-hidden>
          <div className="aspect-[16/10] animate-pulse bg-sand-100" />
          <div className="space-y-2 p-3">
            <div className="h-4 w-3/4 animate-pulse rounded bg-sand-100" />
            <div className="h-3 w-1/2 animate-pulse rounded bg-sand-100" />
          </div>
        </div>
      ))}
    </div>
  )
}

export default function CityPage() {
  const { slug = '' } = useParams()
  const { data: city, isLoading: cityLoading, isError: cityError } = useQuery({
    queryKey: ['city', slug],
    queryFn: () => catalogApi.city(slug),
  })
  const { data: guides, isLoading: guidesLoading } = useQuery({
    queryKey: ['guides', city?.id],
    queryFn: async () => {
      const pageSize = 50
      const items = []
      let offset = 0
      for (;;) {
        const page = await catalogApi.guides({
          city_id: String(city?.id),
          limit: String(pageSize),
          offset: String(offset),
        })
        items.push(...page.items)
        offset += page.items.length
        if (page.items.length < pageSize) break
      }
      return { items }
    },
    enabled: !!city?.id,
  })
  const { data: excursions, isLoading: excursionsLoading } = useQuery({
    queryKey: ['excursions', city?.id],
    queryFn: async () => {
      // API віддає максимум одну сторінку (типово 20) — догружаємо всі, як на сторінці країни.
      const pageSize = 50
      const items: Awaited<ReturnType<typeof catalogApi.excursions>>["items"] = []
      let offset = 0
      for (;;) {
        const page = await catalogApi.excursions({
          city_id: String(city?.id),
          limit: String(pageSize),
          offset: String(offset),
        })
        const batch = page.items ?? []
        items.push(...batch)
        offset += batch.length
        if (batch.length < pageSize) break
      }
      return { items }
    },
    enabled: !!city?.id,
  })
  const [shownExcursions, setShownExcursions] = useState(CITY_EXCURSIONS_PAGE)
  useEffect(() => {
    setShownExcursions(CITY_EXCURSIONS_PAGE)
  }, [slug])
  useEffect(() => {
    if (city?.id) {
      void trackCatalogEvent({ event_type: 'city_view', city_id: city.id, country_id: city.country_id })
    }
  }, [city?.id, city?.country_id])
  const { data: placePage } = useQuery({
    queryKey: ['place-page', 'city', slug],
    queryFn: () => placePagesApi.public('city', slug),
    enabled: !!slug,
    retry: false,
  })
  const { data: cityArticlesData } = useQuery({
    queryKey: ['city-articles', slug],
    queryFn: () => infoApi.cityArticles(slug, 6),
    enabled: !!slug,
    staleTime: 5 * 60_000,
  })
  const cityArticles = cityArticlesData?.items ?? []

  const { data: countries } = useQuery({
    queryKey: ['countries'],
    queryFn: () => catalogApi.countries(),
  })
  const countryName = (countries?.items ?? []).find((c) => c.slug === city?.country_slug)?.name

  const guideItems = useMemo(
    () => rankGuidesByExcursions(guides?.items ?? []),
    [guides?.items],
  )
  const excursionItems = excursions?.items ?? []
  const faqItems = placeFaqOrDefault(
    placePage?.faq,
    city && !excursionsLoading && excursionItems.length > 0 ? cityExcursionFaq(city.name, countryName) : [],
  )
  const seoDescription = city
    ? placeSeoDescription(placePage?.seo_description, seoCityExcursionsDescription(city.name, countryName))
    : undefined
  const excerptFallback = city && !guidesLoading && !excursionsLoading && (guideItems.length > 0 || excursionItems.length > 0)
    ? defaultCityIntro(city.name, countryName)
    : ''
  const pageHeading = city
    ? placeHeading(placePage?.heading, seoCityExcursionsHeading(city.name))
    : ''

  const jsonLd = useMemo(() => {
    if (!city) return []
    const schemas = buildExcursionListingJsonLd(excursionItems, {
      name: pageHeading,
      description: seoDescription ?? '',
    })
    schemas.push(buildPlaceJsonLd({
      name: city.name,
      path: `/city/${slug}`,
      countryName,
    }))
    if (faqItems.length > 0) schemas.push(buildFaqPageJsonLd(faqItems))
    return schemas
  }, [city, excursionItems, slug, countryName, seoDescription, faqItems, pageHeading])

  const breadcrumbItems = city
    ? [
        ...(countryName && city.country_slug
          ? [
              { label: 'Країни', to: '/countries' },
              { label: countryName, to: `/countries/${city.country_slug}` },
            ]
          : [{ label: 'Країни', to: '/countries' }]),
        { label: city.name },
      ]
    : []

  return (
    <>
      <Seo
        title={city ? placeSeoTitle(placePage?.seo_title, pageTitle(pageHeading)) : pageTitle('Місто')}
        description={seoDescription}
        path={city ? `/city/${slug}` : undefined}
        image={placePage?.seo_image_url || undefined}
        jsonLd={jsonLd.length > 0 ? jsonLd : undefined}
      />
      {city ? (
        <Breadcrumbs items={breadcrumbItems} currentPath={`/city/${slug}`} />
      ) : (
        <BreadcrumbSkeleton />
      )}
      <div className="container-site py-8">
        {city ? (
          <h1 className="font-display text-3xl font-bold">{pageHeading}</h1>
        ) : cityLoading ? (
          <div className="h-9 w-64 max-w-full animate-pulse rounded bg-sand-100" aria-label="Завантаження" />
        ) : (
          <p className="text-muted">Місто не знайдено.</p>
        )}

        {city && (
          <>
            <PlaceExcerpt value={placePage?.excerpt} fallback={excerptFallback} />

            <section className="mt-8 min-h-[280px]">
              <h2 className="mb-4 text-xl font-semibold">Екскурсії</h2>
              {excursionsLoading ? (
                <ExcursionGridSkeleton />
              ) : excursionItems.length === 0 ? (
                <p className="text-sm text-muted">Поки немає екскурсій у цьому місті.</p>
              ) : (
                <>
                  <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {excursionItems.slice(0, shownExcursions).map((e, index) => (
                      <ExcursionCard key={e.id} e={e} priority={index === 0} />
                    ))}
                  </div>
                  {shownExcursions < excursionItems.length && (
                    <div className="pt-6 text-center">
                      <button
                        type="button"
                        className="btn-secondary px-6"
                        onClick={() => setShownExcursions((n) => n + CITY_EXCURSIONS_PAGE)}
                      >
                        Показати ще
                        <span className="ml-1.5 text-muted">
                          ({excursionItems.length - shownExcursions})
                        </span>
                      </button>
                    </div>
                  )}
                </>
              )}
            </section>

            {cityArticles.length > 0 && (
              <section className="mt-10" aria-labelledby="city-articles-title">
                <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                  <h2 id="city-articles-title" className="text-xl font-semibold">
                    Читайте про {city.name}
                  </h2>
                  <Link to="/journal" className="text-sm font-medium text-teal-deep hover:underline">
                    Усі статті журналу →
                  </Link>
                </div>
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                  {cityArticles.map((article) => (
                    <JournalArticleCard key={article.id} article={article} heading="h3" />
                  ))}
                </div>
              </section>
            )}

            <section className="mt-10 min-h-[120px]">
              <h2 className="mb-4 text-xl font-semibold">Україномовні гіди</h2>
              {guidesLoading ? (
                <GuideGridSkeleton />
              ) : guideItems.length === 0 ? (
                <p className="text-sm text-muted">Поки немає гідів у цьому місті.</p>
              ) : (
                <GuideCardGrid>
                  {guideItems.map((g) => (
                    <GuideCard key={g.id} guide={g} compact />
                  ))}
                </GuideCardGrid>
              )}
            </section>

            <PlaceBody html={placePage?.intro_html} />
            {faqItems.length > 0 && <SeoFaqSection items={faqItems} />}
          </>
        )}

        {!cityLoading && cityError && (
          <p className="mt-4 text-sm text-red-700">Не вдалося завантажити місто. Спробуйте оновити сторінку.</p>
        )}
      </div>
    </>
  )
}

export function CountriesPage() {
  const { data: placePage } = useQuery({
    queryKey: ['place-page', 'countries_index', 'index'],
    queryFn: () => placePagesApi.public('countries_index', 'index'),
    retry: false,
  })
  const { data: pointsData, isLoading: pointsLoading } = useQuery({
    queryKey: ['map-points'],
    queryFn: () => catalogApi.mapPoints(),
  })
  const { data: catalogData, isLoading: catalogLoading } = useQuery({
    queryKey: ['country-catalog'],
    queryFn: () => catalogApi.countryCatalog(),
  })
  const { data: topGuides } = useQuery({
    queryKey: ['guides-top', 'countries', 10],
    queryFn: () => catalogApi.topGuides(10),
  })
  const { data: excursions } = useQuery({
    queryKey: ['excursions', 'countries-preview'],
    queryFn: () => catalogApi.excursions({ limit: '8' }),
  })

  const points = pointsData?.items ?? []
  const countries = useMemo(
    () => resolveCountryCatalog(catalogData?.items, points, catalogLoading),
    [catalogData?.items, points, catalogLoading],
  )
  const pageHeading = (placePage?.heading ?? '').trim() || SEO_COUNTRIES_HEADING
  const seoDescription = placeSeoDescription(placePage?.seo_description, SEO_COUNTRIES_DESCRIPTION)
  const faqItems = (placePage?.faq ?? []).filter((item) => item.question.trim() && item.answer.trim())
  const jsonLd = useMemo(() => {
    const schemas: Record<string, unknown>[] = []
    const index = buildCountriesIndexJsonLd(countries, seoDescription)
    if (index) schemas.push(...index)
    if (faqItems.length > 0) schemas.push(buildFaqPageJsonLd(faqItems))
    return schemas
  }, [countries, seoDescription, faqItems])
  const guideItems = topGuides?.items ?? []
  const excursionItems = excursions?.items ?? []
  const directoryLoading = countries.length === 0 && (pointsLoading || catalogLoading)

  return (
    <>
      <Seo
        title={placeSeoTitle(placePage?.seo_title, pageTitle(pageHeading))}
        description={seoDescription}
        path="/countries"
        image={placePage?.seo_image_url || undefined}
        jsonLd={jsonLd.length > 0 ? jsonLd : undefined}
      />
      <Breadcrumbs items={[{ label: 'Країни' }]} currentPath="/countries" />
      <div className="countries-page container-site py-5 sm:py-8">
        <CountriesDirectory
          points={points}
          countries={countries}
          loading={directoryLoading}
          heading={pageHeading}
          excerpt={placePage?.excerpt}
        />

        {excursionItems.length > 0 && (
          <section className="mt-10">
            <h2 className="mb-4 text-xl font-semibold">Екскурсії</h2>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {excursionItems.map((excursion, index) => (
                <ExcursionCard key={excursion.id} e={excursion} compact priority={index === 0} />
              ))}
            </div>
          </section>
        )}

        {guideItems.length > 0 && (
          <section className="mt-10">
            <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
              <h2 className="text-xl font-semibold">Гіди</h2>
              <Link to="/guides" className="link-more text-sm normal-case">
                Усі гіди →
              </Link>
            </div>
            <GuideCardGrid>
              {guideItems.map((guide) => (
                <GuideCard key={guide.id} guide={guide} compact />
              ))}
            </GuideCardGrid>
          </section>
        )}

        <div className="mt-10">
          <PlaceBody html={placePage?.intro_html} />
          {faqItems.length > 0 && <SeoFaqSection items={faqItems} />}
        </div>
      </div>
    </>
  )
}
