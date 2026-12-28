import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { seoApi } from '@gaido/api-client/api/seo'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesUrl } from '@gaido/site-urls/site'
import AddBusinessCta from '../components/catalog/AddBusinessCta'
import CatalogFaq from '../components/catalog/CatalogFaq'
import ServiceSearch, { type ServiceSearchValue } from '../components/catalog/ServiceSearch'
import CategoryGroupGrid from '../components/home/CategoryGroupGrid'
import CommunityReviews from '../components/home/CommunityReviews'
import HomeActionCards from '../components/home/HomeActionCards'
import PopularServices, { usePopularServices } from '../components/home/PopularServices'
import HomeHero from '../components/HomeHero'
import { useLocation as useSavedLocation } from '../contexts/LocationContext'
import { useCategoryGroups } from '../hooks/useCatalogOptions'
import { useScrollMemory } from '../hooks/useScrollMemory'
import { useHomeReviews } from '../hooks/useServiceReviews'
import { catalogHref } from '../lib/catalogUrl'
import { parseJsonLd, Seo } from '../lib/seo'

const SUBTITLE =
  'Знаходьте україномовних спеціалістів, бізнеси та послуги за кордоном — від житла й краси до освіти, транспорту та підтримки бізнесу.'

const TITLE = (
  <>
    Свої люди та корисні сервіси — <span className="whitespace-nowrap">у будь-якому</span> місті світу
  </>
)

export default function HomePage() {
  const navigate = useNavigate()
  const saved = useSavedLocation()
  const groups = useCategoryGroups()
  const popular = usePopularServices()
  const reviews = useHomeReviews()

  const metaPath = servicesUrl('/').replace(/\/$/, '')
  const { data: meta } = useQuery({
    queryKey: ['seo-page-meta', metaPath],
    queryFn: () => seoApi.pageMeta(metaPath, window.location.hostname),
    staleTime: 300_000,
  })
  const paragraphs = meta?.crawl_body?.paragraphs ?? []

  useScrollMemory({ ready: !groups.isPending && !popular.isPending && !reviews.isPending })

  const search = ({ picked, ...value }: ServiceSearchValue) => {
    if (picked) saved.setCity(picked)
    navigate(catalogHref(value))
  }

  return (
    <>
      <Seo
        title={meta?.title ?? pageTitle('Сервіси')}
        description={meta?.description ?? SUBTITLE}
        path={meta?.canonical || '/'}
        image={meta?.og_image}
        noIndex={meta?.no_index}
        jsonLd={parseJsonLd(meta?.json_ld)}
      />

      <HomeHero title={TITLE} subtitle={SUBTITLE}>
        <ServiceSearch onSearch={search} />
      </HomeHero>

      <div className="container-site relative z-10 -mt-[4vw] space-y-10 pb-10 min-[851px]:-mt-[3vw] md:space-y-12">
        <HomeActionCards />
        <CategoryGroupGrid
          groups={groups.data?.items ?? []}
          loading={groups.isPending}
          failed={groups.isError}
          onRetry={() => void groups.refetch()}
        />
        <PopularServices
          items={popular.data?.items ?? []}
          loading={popular.isPending}
          failed={popular.isError}
          onRetry={() => void popular.refetch()}
        />
        <CommunityReviews items={reviews.data?.items ?? []} />
        {/* Крок 8: новий CTA замість AddBusinessCta. */}
        <AddBusinessCta />
        {paragraphs.length > 0 && (
          <section className="max-w-3xl space-y-3 text-base text-muted">
            {paragraphs.map((p) => (
              <p key={p}>{p}</p>
            ))}
          </section>
        )}
        <CatalogFaq items={meta?.crawl_body?.faq ?? []} />
      </div>
    </>
  )
}
