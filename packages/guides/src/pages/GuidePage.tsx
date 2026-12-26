import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api, articlesApi, catalogApi, type PublicGuide } from '@gaido/api-client/api/client'
import Breadcrumbs from '../components/Breadcrumbs'
import ExcursionCard from '../components/ExcursionCard'
import GuideAvatar from '../components/GuideAvatar'
import GuideContactReveal from '../components/GuideContactReveal'
import JournalArticleCard from '../components/JournalArticleCard'
import { formatReviewCount, type ExcursionItem } from '../components/excursionUi'
import ReviewsSection from '../components/reviews/ReviewsSection'
import StarRating from '../components/reviews/StarRating'
import { trackRecentView, removeRecentView } from '../hooks/useRecentViews'
import { useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
// import { useTelegramBotURL } from '../hooks/useTelegramBotURL'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import CatalogNotFound from '../components/CatalogNotFound'
import { seoGuideHeading, seoGuideSubtitle, seoGuideTitle } from '../lib/seoTemplates'
import { buildExcursionItemListJsonLd, buildPersonJsonLd } from '../lib/excursionListingSchema'
import { displayGuideAbout } from '../lib/guideAbout'
import { Seo } from '../lib/seo'
import DiscussInquiryDialog from '../components/crm/DiscussInquiryDialog'
import { trackGuideEvent } from '../lib/funnelSession'
import { QRCodeSVG } from 'qrcode.react'

export default function GuidePage() {
  const { slug = '' } = useParams()
  const { data: me } = useMe()
  const isGuideRole = useHasRole('ROLE_GUIDE')
  const { data: guide, isLoading, isError, error } = useQuery({
    queryKey: ['guide', slug],
    queryFn: () => catalogApi.guide(slug),
    retry: (_, err) => getApiErrorCode(err) !== 'NOT_FOUND',
  })
  const { data: myGuide } = useQuery({
    queryKey: ['my-guide-profile'],
    queryFn: () => api<{ id: number }>('/api/v1/account/guide/profile'),
    enabled: isGuideRole,
  })
  const { data: excursions } = useQuery({
    queryKey: ['guide-excursions', slug],
    queryFn: () => api<{ items: ExcursionItem[] }>(`/api/v1/guides/${slug}/excursions`),
    enabled: !!slug,
  })
  const { data: articlesData } = useQuery({
    queryKey: ['guide-articles', slug],
    queryFn: () => articlesApi.byGuide(slug, 12),
    enabled: !!slug,
  })

  const isGuideOwner = !!guide && myGuide?.id === guide.id
  const [discussOpen, setDiscussOpen] = useState(false)

  useEffect(() => {
    if (!guide) return
    void trackGuideEvent({ guide_id: guide.id, event_type: 'profile_view' })
    trackRecentView({
      type: 'guide',
      slug: guide.slug,
      title: guide.display_name,
      subtitle: guide.type_badge,
      cover_url: guide.avatar_url,
    })
  }, [guide])

  useEffect(() => {
    if (isError && getApiErrorCode(error) === 'NOT_FOUND' && slug) {
      removeRecentView('guide', slug)
    }
  }, [isError, error, slug])

  useEffect(() => {
    if (guide && excursions && window.location.hash === '#reviews') {
      document.getElementById('reviews')?.scrollIntoView()
    }
  }, [guide, excursions])

  if (isLoading) return <div className="container-site p-8 text-muted">Завантаження…</div>
  if (isError || !guide) return <CatalogNotFound kind="guide" />

  const excursionItems = excursions?.items ?? []
  const countryFromExcursion = excursionItems.find((e) => e.country_slug && e.country_name)
  const cityFromExcursion = excursionItems.find((e) => e.city_slug && e.city_name)

  const about = displayGuideAbout(guide.about)

  const jsonLd = [
    buildPersonJsonLd({
      display_name: guide.display_name,
      slug: guide.slug,
      about,
      avatar_url: guide.avatar_url,
      rating_avg: guide.rating_avg,
      rating_count: guide.rating_count,
    }),
    ...((): Record<string, unknown>[] => {
      const list = buildExcursionItemListJsonLd(excursionItems, `Екскурсії ${guide.display_name}`)
      return list ? [list] : []
    })(),
  ]

  return (
    <>
      <Seo
        title={seoGuideTitle(guide.display_name, guide.city_name)}
        description={about || seoGuideHeading(guide.display_name, guide.city_name)}
        path={`/guide/${guide.slug}`}
        image={guide.avatar_url}
        jsonLd={jsonLd.length > 0 ? jsonLd : undefined}
      />

      <Breadcrumbs
        currentPath={`/guide/${guide.slug}`}
        items={[
          { label: 'Гіди', to: '/guides' },
          ...(countryFromExcursion
            ? [{
                label: countryFromExcursion.country_name!,
                to: `/countries/${countryFromExcursion.country_slug}`,
              }]
            : []),
          ...(cityFromExcursion
            ? [{
                label: cityFromExcursion.city_name!,
                to: `/city/${cityFromExcursion.city_slug}`,
              }]
            : []),
          { label: guide.display_name },
        ]}
      />

      <div className="bg-linear-to-b from-brand-50/80 to-sand-50 pb-12">
        <div className="container-site py-10">
          <GuideHero guide={guide} excursions={excursionItems} />
        </div>
      </div>

      <div className="container-site grid gap-10 py-10 lg:grid-cols-[1fr_320px]">
        <div className="min-w-0 space-y-10">
          <section>
            <h2 className="font-display mb-4 text-2xl font-bold">Екскурсії гіда</h2>
            {(excursionItems).length === 0 ? (
              <p className="text-stone-600">Поки немає опублікованих екскурсій.</p>
            ) : (
              <div className="grid gap-4 sm:grid-cols-3">
                {excursionItems.map((e, index) => (
                  <ExcursionCard key={e.id} e={e} compact priority={index === 0} />
                ))}
              </div>
            )}
          </section>

          <ReviewsSection
            guideId={guide.id}
            excursions={excursions?.items ?? []}
            canReply={(r) => !!me && (isGuideOwner || me.id === r.author_id)}
            canDispute={() => isGuideOwner}
            invalidateKeys={[['reviews', 'guide', guide.id], ['guide', slug]]}
          />

          {(articlesData?.items ?? []).length > 0 && (
            <section>
              <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
                <div>
                  <p className="section-title-sm mb-1">Журнал</p>
                  <h2 className="font-display text-2xl font-bold">Статті гіда</h2>
                </div>
                <Link to="/journal" className="link-accent text-sm normal-case">
                  Увесь журнал →
                </Link>
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                {(articlesData?.items ?? []).map((article) => (
                  <JournalArticleCard key={article.id} article={article} heading="h3" />
                ))}
              </div>
            </section>
          )}
        </div>

        <aside className="h-fit lg:sticky lg:top-24">
          <ContactBlock guide={guide} onDiscuss={() => setDiscussOpen(true)} />
          <ReviewQrCode guide={guide} />
        </aside>
      </div>
      <DiscussInquiryDialog
        open={discussOpen}
        onClose={() => setDiscussOpen(false)}
        guideId={guide.id}
        guideOwns={isGuideOwner}
      />

      <div className="container-site pb-10">
        <Link to="/guides" className="text-brand-700 hover:underline">← Усі гіди</Link>
      </div>
    </>
  )
}

function ReviewQrCode({ guide }: { guide: PublicGuide }) {
  const [url, setUrl] = useState('')

  useEffect(() => {
    setUrl(`${window.location.origin}${window.location.pathname}#reviews`)
  }, [guide.slug])

  if (!url) return null

  return (
    <div className="card mt-4 border-brand-200 bg-white text-center shadow-md">
      <div id="review-qr-print">
        <p className="font-display text-lg font-bold">Залиште відгук про гіда</p>
        <p className="mt-1 text-sm text-stone-600">{guide.display_name}</p>
        <QRCodeSVG value={url} size={200} marginSize={4} className="mx-auto mt-3 max-w-full" role="img" aria-label="QR-код для переходу до відгуків" />
        <p className="mt-2 text-sm text-stone-600">Відскануйте QR-код, щоб залишити відгук</p>
      </div>
      <button type="button" className="btn-secondary mt-4 w-full" onClick={() => window.print()}>
        Роздрукувати QR-код
      </button>
      <style>{`@media print {
        body { height: 0; overflow: hidden; }
        body * { visibility: hidden !important; }
        #review-qr-print, #review-qr-print * { visibility: visible !important; }
        #review-qr-print { position: fixed; left: 0; top: 0; width: 100%; text-align: center; color: #000; }
      }`}</style>
    </div>
  )
}

function GuideHero({ guide, excursions }: { guide: PublicGuide; excursions: ExcursionItem[] }) {
  const [showAllCities, setShowAllCities] = useState(false)
  const excursionCount = excursions.length

  // Обʼєднуємо міста з профілю (у збереженому порядку) та з опублікованих екскурсій без дублів.
  const cityList: { name: string; slug?: string }[] = []
  const seen = new Set<string>()
  const pushCity = (name?: string, slug?: string) => {
    const clean = (name || '').trim()
    if (!clean) return
    const key = clean.toLocaleLowerCase('uk')
    if (seen.has(key)) {
      if (slug) {
        const existing = cityList.find((c) => c.name.toLocaleLowerCase('uk') === key)
        if (existing && !existing.slug) existing.slug = slug
      }
      return
    }
    seen.add(key)
    cityList.push({ name: clean, slug })
  }
  if (guide.city_name) {
    for (const part of guide.city_name.split(',')) {
      pushCity(part)
    }
  }
  for (const ex of excursions) {
    pushCity(ex.city_name, ex.city_slug)
  }

  const visibleCities = showAllCities ? cityList : cityList.slice(0, 5)
  const hiddenCount = Math.max(0, cityList.length - 5)

  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_280px] lg:items-start lg:gap-8">
      <GuideAvatar
        avatar={guide.avatar_url}
        name={guide.display_name}
        className="aspect-square w-36 rounded-3xl shadow-lg sm:w-48 lg:order-last lg:w-full"
      />
      <div>
        {guide.type_badge && (
          <span className="inline-block rounded-full bg-white/80 px-3 py-1 text-sm font-medium text-teal">
            {guide.type_badge}
          </span>
        )}
        <h1 className="font-display mt-3 text-4xl font-bold text-stone-900 md:text-5xl">{guide.display_name}</h1>
        {cityList.length <= 1 ? (
          <p className="mt-2 text-lg text-stone-600">{seoGuideSubtitle(cityList[0]?.name || guide.city_name)}</p>
        ) : (
          <p className="mt-2 text-base leading-relaxed text-stone-600 sm:text-lg">
            <span>Україномовний гід. Міста: </span>
            {visibleCities.map((c, idx) => (
              <span key={c.name}>
                {idx > 0 ? ', ' : ''}
                {c.slug ? (
                  <Link to={`/city/${c.slug}`} className="text-teal hover:underline">
                    {c.name}
                  </Link>
                ) : (
                  <span>{c.name}</span>
                )}
              </span>
            ))}
            {hiddenCount > 0 && !showAllCities && (
              <>
                {' '}
                <button
                  type="button"
                  className="text-sm font-medium text-teal underline hover:text-teal-dark"
                  onClick={() => setShowAllCities(true)}
                >
                  Показати всі (+{hiddenCount})
                </button>
              </>
            )}
          </p>
        )}
        <p className="mt-3 flex flex-wrap items-center gap-2 text-lg text-stone-600">
          {guide.rating_count > 0 && <StarRating value={guide.rating_avg} size="md" />}
          <span>
            {guide.rating_count > 0 && `${guide.rating_avg.toFixed(1)} · ${formatReviewCount(guide.rating_count)} · `}
            {excursionCount} екскурсій
          </span>
        </p>
        <p className="mt-6 max-w-3xl whitespace-pre-wrap leading-relaxed text-stone-700">
          {displayGuideAbout(guide.about) || 'Опис профілю поки не заповнено.'}
        </p>
      </div>
    </div>
  )
}

function ContactBlock({
  guide,
  onDiscuss,
}: {
  guide: PublicGuide
  onDiscuss?: () => void
}) {
  // const telegramBotURL = useTelegramBotURL()
  return (
    <div className="card border-brand-200 bg-white shadow-md">
      <p className="font-display text-lg font-bold">Зв&apos;язатися з гідом</p>
      <div className="mt-4 space-y-3">
        <GuideContactReveal
          guideId={guide.id}
          contacts={guide.contacts}
          onContactClick={(key) => {
            void trackGuideEvent({ guide_id: guide.id, event_type: 'contact_click', contact_type: key })
          }}
          empty={
            <p className="text-sm text-stone-600">
              {guide.contacts.visible
                ? 'Гід поки не додав контакти для звʼязку.'
                : 'Контакти доступні після активації розміщення гіда.'}
            </p>
          }
        />
        {guide.contacts.response_hours && (
          <p className="text-sm text-stone-600">{guide.contacts.response_hours}</p>
        )}
      </div>
      {onDiscuss && (
        <button type="button" className="btn-primary mt-4 w-full" onClick={onDiscuss}>
          Обговорити
        </button>
      )}
      {/*{telegramBotURL && (*/}
      {/*  <button*/}
      {/*    type="button"*/}
      {/*    data-telegram*/}
      {/*    className="btn-primary mt-4 w-full sm:w-auto"*/}
      {/*  >*/}
      {/*    Написати в підтримку*/}
      {/*  </button>*/}
      {/*)}*/}
    </div>
  )
}
