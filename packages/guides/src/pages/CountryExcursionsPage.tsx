import { Link, useParams } from 'react-router-dom'
import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { catalogApi, placePagesApi } from '@gaido/api-client/api/client'
import Breadcrumbs from '../components/Breadcrumbs'
import ExcursionCard, { ExcursionCardGrid } from '../components/ExcursionCard'
import GuideCard, { GuideCardGrid } from '../components/GuideCard'
import { PlaceBody, PlaceExcerpt } from '../components/PlacePageBlocks'
import SeoFaqSection from '../components/SeoFaqSection'
import type { ExcursionItem } from '../components/excursionUi'
import { formatPrice } from '../components/excursionUi'
import { buildExcursionItemListJsonLd, buildPlaceJsonLd, buildWebPageJsonLd } from '../lib/excursionListingSchema'
import { Seo } from '../lib/seo'
import {
  buildFaqPageJsonLd,
  countryExcursionFaq,
  defaultCountryIntro,
  placeFaqOrDefault,
  placeHeading,
  placeSeoDescription,
  placeSeoTitle,
  seoCountryExcursionsDescription,
  seoCountryExcursionsHeading,
  seoCountryPriceLine,
} from '../lib/seoTemplates'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { rankGuidesByExcursions } from '../lib/rankGuides'
import { trackCatalogEvent } from '../lib/funnelSession'

function lowestOffer(items: ExcursionItem[]) {
  let price = 0
  let currency = 'EUR'
  for (const item of items) {
    if (item.price_from <= 0) continue
    if (price === 0 || item.price_from < price) {
      price = item.price_from
      if (item.currency) currency = item.currency
    }
  }
  return price > 0 ? { price, currency } : null
}

const EXCURSIONS_PAGE = 8

function excursionWord(n: number) {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return 'екскурсія'
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return 'екскурсії'
  return 'екскурсій'
}

export default function CountryExcursionsPage() {
  const { countrySlug = '' } = useParams()
  const { data: countries } = useQuery({
    queryKey: ['countries'],
    queryFn: () => catalogApi.countries(),
  })
  const country = (countries?.items ?? []).find((c) => c.slug === countrySlug)
  const [shown, setShown] = useState(EXCURSIONS_PAGE)
  useEffect(() => {
    setShown(EXCURSIONS_PAGE)
  }, [countrySlug])
  useEffect(() => {
    if (country?.id) {
      void trackCatalogEvent({ event_type: 'country_view', country_id: country.id })
    }
  }, [country?.id])
  const { data: excursions, isLoading } = useQuery({
    queryKey: ['excursions', 'country', countrySlug],
    queryFn: async () => {
      const pageSize = 50
      const items: ExcursionItem[] = []
      let offset = 0
      for (;;) {
        const page = (await catalogApi.excursions({
          country_slug: countrySlug,
          limit: String(pageSize),
          offset: String(offset),
        })) as { items: ExcursionItem[]; total?: number }
        items.push(...(page.items ?? []))
        offset += page.items?.length ?? 0
        if (!page.items?.length || page.items.length < pageSize) break
        if (typeof page.total === 'number' && offset >= page.total) break
      }
      return { items }
    },
    enabled: !!countrySlug,
  })
  const { data: guides, isLoading: guidesLoading } = useQuery({
    queryKey: ['guides', 'country', countrySlug],
    queryFn: async () => {
      const pageSize = 50
      const items = []
      let offset = 0
      for (;;) {
        const page = await catalogApi.guides({
          country_slug: countrySlug,
          limit: String(pageSize),
          offset: String(offset),
        })
        items.push(...page.items)
        offset += page.items.length
        if (page.items.length < pageSize) break
        if (typeof page.total === 'number' && offset >= page.total) break
      }
      return { items }
    },
    enabled: !!countrySlug,
  })
  const { data: placePage } = useQuery({
    queryKey: ['place-page', 'country', countrySlug],
    queryFn: () => placePagesApi.public('country', countrySlug),
    enabled: !!countrySlug,
    retry: false,
  })

  const title = country?.name ?? countrySlug
  const items = excursions?.items ?? []
  const guideItems = useMemo(
    () => rankGuidesByExcursions(guides?.items ?? []),
    [guides?.items],
  )
  const cities = useMemo(() => {
    const bySlug = new Map<string, { slug: string; name: string }>()
    for (const item of items) {
      if (!item.city_slug || !item.city_name) continue
      if (!bySlug.has(item.city_slug)) bySlug.set(item.city_slug, { slug: item.city_slug, name: item.city_name })
    }
    return [...bySlug.values()].sort((a, b) => a.name.localeCompare(b.name, 'uk'))
  }, [items])
  const offer = useMemo(() => lowestOffer(items), [items])
  const priceLabel = offer ? formatPrice(offer.price, offer.currency) : undefined
  const coverImage = items.find((item) => item.cover_image_url)?.cover_image_url
  const faqItems = placeFaqOrDefault(
    placePage?.faq,
    !isLoading && items.length > 0 ? countryExcursionFaq(title) : [],
  )
  const generatedDescription = seoCountryExcursionsDescription(title, items.length, priceLabel)
  let seoDescription = placeSeoDescription(placePage?.seo_description, generatedDescription)
  if (priceLabel && !seoDescription.includes(priceLabel) && !/від\s+\d/.test(seoDescription)) {
    seoDescription = `${seoDescription.replace(/[.\s]+$/, '')} ${priceLabel}`
  }
  const excerptFallback = !isLoading && items.length > 0 ? defaultCountryIntro(title) : ''
  const priceLine = seoCountryPriceLine(title, priceLabel)
  const pageHeading = placeHeading(placePage?.heading, seoCountryExcursionsHeading(title))

  const jsonLd = useMemo(() => {
    const schemas: Record<string, unknown>[] = []
    const list = buildExcursionItemListJsonLd(items, pageHeading)
    if (list) schemas.push(list)
    schemas.push(buildWebPageJsonLd({
      name: pageHeading,
      path: `/countries/${countrySlug}`,
      description: seoDescription,
      image: coverImage,
    }))
    schemas.push(buildPlaceJsonLd({ name: title, path: `/countries/${countrySlug}` }))
    if (faqItems.length > 0) schemas.push(buildFaqPageJsonLd(faqItems))
    return schemas
  }, [items, title, countrySlug, seoDescription, faqItems, pageHeading, coverImage])

  return (
    <>
      <Seo
        title={placeSeoTitle(placePage?.seo_title, pageTitle(pageHeading))}
        description={seoDescription}
        path={`/countries/${countrySlug}`}
        image={coverImage || placePage?.seo_image_url || undefined}
        largeImagePreview
        jsonLd={jsonLd.length > 0 ? jsonLd : undefined}
      />
      <Breadcrumbs
        currentPath={`/countries/${countrySlug}`}
        items={[
          { label: 'Країни', to: '/countries' },
          { label: title },
        ]}
      />
      <div className="container-site py-5 md:py-8">
        <Link to="/countries" className="mb-4 inline-block text-sm text-teal hover:underline md:hidden">
          ← Усі країни
        </Link>
        <h1 className={cn('section-title mb-1 text-2xl md:text-[28px]', !country && 'capitalize')}>
          {pageHeading}
        </h1>
        <p className="mb-4 text-sm text-muted md:mb-6 md:text-base">
          {isLoading
            ? 'Екскурсії за країною'
            : priceLine
              ? priceLine
              : items.length > 0
                ? `${items.length} ${excursionWord(items.length)}`
                : 'Екскурсії за країною'}
        </p>

        <PlaceExcerpt value={placePage?.excerpt} fallback={excerptFallback} />

        {!isLoading && cities.length > 0 && (
          <section>
            <h2 className="mb-4 text-xl font-semibold">Міста</h2>
            <div className="c-city flex flex-wrap gap-2.5 sm:gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {cities.map((city) => (
                <Link key={city.slug} to={`/city/${city.slug}`} className="card hover:shadow-md">
                  {city.name}
                </Link>
              ))}
            </div>
          </section>
        )}

        <section className="mt-10 min-h-30">
          <h2 className="mb-4 text-xl font-semibold">Екскурсії</h2>
          {isLoading ? (
            <p className="text-sm text-muted">Завантаження…</p>
          ) : items.length === 0 ? (
            <p className="text-sm text-muted">У цій країні поки немає опублікованих екскурсій.</p>
          ) : (
            <>
              <ExcursionCardGrid>
                {items.slice(0, shown).map((e, index) => (
                  <ExcursionCard key={e.id} e={e} compact priority={index === 0} />
                ))}
              </ExcursionCardGrid>
              {shown < items.length && (
                <div className="pt-4 text-center">
                  <button type="button" className="btn-secondary px-6" onClick={() => setShown((n) => n + EXCURSIONS_PAGE)}>
                    Показати ще
                  </button>
                </div>
              )}
            </>
          )}
        </section>

        <section className="mt-10 min-h-30">
          <h2 className="mb-4 text-xl font-semibold">Україномовні гіди</h2>
          {guidesLoading ? (
            <p className="text-sm text-muted">Завантаження…</p>
          ) : guideItems.length === 0 ? (
            <p className="text-sm text-muted">У цій країні поки немає опублікованих гідів.</p>
          ) : (
            <GuideCardGrid>
              {guideItems.map((guide) => (
                <GuideCard key={guide.id} guide={guide} compact />
              ))}
            </GuideCardGrid>
          )}
        </section>

        <PlaceBody html={placePage?.intro_html} />
        {faqItems.length > 0 && <SeoFaqSection items={faqItems} />}
      </div>
    </>
  )
}
