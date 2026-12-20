import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { normalizeTourContent, toursApi, type TourDeparture, type TourDetail } from '@gaido/api-client/api/tours'
import { getApiErrorCode, resolveMediaUrl } from '@gaido/api-client/api/http'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import Breadcrumbs from '../../components/Breadcrumbs'
import CatalogNotFound from '../../components/CatalogNotFound'
import ExcursionCover from '../../components/ExcursionCover'
import ExcursionHeroGallery from '../../components/ExcursionHeroGallery'
import GuideContactPills from '../../components/GuideContactPills'
import TourInquiryDialog from '../../components/tours/TourInquiryDialog'
import { guideContactLinks } from '../../lib/guideContactLinks'
import { sanitizeHtml } from '../../lib/html'
import { Seo } from '../../lib/seo'
import { formatDate, formatDateRange, nightsLabel, tourDays, tourPrice } from '../../lib/tours'

function Section({ title, children, id }: { title: string; children: ReactNode; id?: string }) {
  return (
    <section id={id} className="excursion-parus-section scroll-mt-28 p-4">
      <h2 className="excursion-parus-section__title">{title}</h2>
      <div className="excursion-parus-text space-y-2">{children}</div>
    </section>
  )
}

function Paragraphs({ text }: { text: string }) {
  if (!text.trim()) return null
  return (
    <>
      {text
        .split(/\n{2,}/)
        .map((p) => p.trim())
        .filter(Boolean)
        .map((p, i) => (
          <p key={i} className="whitespace-pre-line">
            {p}
          </p>
        ))}
    </>
  )
}

function Bullets({ items, tone = 'plain' }: { items: string[]; tone?: 'plus' | 'minus' | 'plain' }) {
  if (!items.length) return null
  const mark = tone === 'plus' ? '✓' : tone === 'minus' ? '✕' : '•'
  const color = tone === 'plus' ? 'text-teal' : tone === 'minus' ? 'text-red-600' : 'text-stone-500'
  return (
    <ul className="space-y-1.5">
      {items.map((it, i) => (
        <li key={i} className="flex gap-2">
          <span className={`shrink-0 ${color}`} aria-hidden>
            {mark}
          </span>
          <span>{it}</span>
        </li>
      ))}
    </ul>
  )
}

function DepartureRow({ d, onPick }: { d: TourDeparture; onPick?: () => void }) {
  const full = d.seats_available <= 0
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-white px-3 py-2.5">
      <div>
        <p className="font-medium">{formatDateRange(d.start_date, d.end_date)}</p>
        <p className={`text-xs ${full ? 'text-red-600' : 'text-stone-500'}`}>
          {full ? 'Місць немає' : `Вільних місць: ${d.seats_available}`}
          {d.status && d.status !== 'approved' ? ' · ще не погоджено' : ''}
        </p>
      </div>
      {onPick && !full && (
        <button type="button" className="btn-secondary px-3 py-1.5 text-sm" onClick={onPick}>
          Обрати
        </button>
      )}
    </li>
  )
}

export default function TourPage() {
  const { slug = '' } = useParams()
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const { data: me } = useMe()
  const preview = search.get('preview') === '1'
  const [inquiryOpen, setInquiryOpen] = useState(false)
  const [pickedDeparture, setPickedDeparture] = useState<number | undefined>()

  const { data: tour, isLoading, isError } = useQuery({
    queryKey: ['tour', slug, preview],
    queryFn: () => toursApi.get(slug, preview),
    retry: (_, err) => getApiErrorCode(err) !== 'NOT_FOUND',
  })

  useEffect(() => {
    if (!tour?.slug || tour.slug === slug) return
    navigate(`/tour/${tour.slug}${preview ? '?preview=1' : ''}`, { replace: true })
  }, [tour?.slug, slug, preview, navigate])

  const content = useMemo(() => normalizeTourContent(tour?.content), [tour?.content])

  if (isLoading) return <div className="container-site p-8 text-muted">Завантаження…</div>
  if (isError || !tour) return <CatalogNotFound kind="excursion" />

  const isPreview = !!tour.preview
  const departures = tour.departures ?? []
  const gallery = content.gallery.filter(Boolean)
  const where = [tour.destination, tour.country_name].filter(Boolean).join(', ')
  const ownTour = !!me && !!tour.organizer && (tour.can_edit || isPreview)
  const contacts = tour.organizer?.contacts ?? {}
  const contactLinks = guideContactLinks({ visible: true, ...contacts })
  const path = `/tour/${tour.slug || tour.id}`
  const breadcrumbs = [
    { label: 'Тури', to: '/tours' },
    ...(tour.categories[0] ? [{ label: tour.categories[0].name, to: `/tours/${tour.categories[0].slug}` }] : []),
    { label: tour.title },
  ]

  const openInquiry = (depId?: number) => {
    setPickedDeparture(depId)
    setInquiryOpen(true)
  }

  const booking = (
    <BookingPanel
      tour={tour}
      departures={departures}
      onInquiry={() => openInquiry()}
      contacts={
        <>
          {contactLinks.length > 0 && <GuideContactPills links={contactLinks} className="mt-2" />}
          <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {contacts.phone && (
              <a href={`tel:${contacts.phone.replace(/[^\d+]/g, '')}`} className="text-teal hover:underline">
                {contacts.phone}
              </a>
            )}
            {contacts.website && (
              <a href={contacts.website} target="_blank" rel="noopener noreferrer nofollow" className="text-teal hover:underline">
                Сайт організатора
              </a>
            )}
          </div>
        </>
      }
    />
  )

  return (
    <div className="excursion-parus pb-28 lg:pb-10">
      <Seo
        title={pageTitle(where ? `${tour.title} — тур, ${where}` : tour.title)}
        description={content.summary || `${tour.title}: ${tourDays(tour.duration_days)}, ${tourPrice(tour.price, tour.currency)}.`}
        path={path}
        image={tour.cover_image_url}
        noIndex={isPreview}
      />
      <Breadcrumbs items={breadcrumbs} currentPath={path} />

      {isPreview && (
        <div className="container-site pt-4">
          <div className="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-950">
            <p className="font-medium">Попередній перегляд — бачите лише ви</p>
            <p className="mt-1">
              {tour.status === 'PUBLISHED' && tour.has_unpublished_changes
                ? 'Показано вашу робочу версію. Відвідувачі бачать попередню опубліковану, доки адміністратор не погодить зміни.'
                : 'Тур ще не опубліковано. Він зʼявиться в каталозі після погодження адміністратором.'}
            </p>
            <Link to={`/account/tours/${tour.id}/edit`} className="mt-2 inline-block font-medium text-teal hover:underline">
              Повернутися до редагування →
            </Link>
          </div>
        </div>
      )}

      <header className="container-site pt-8">
        <h1 className="font-display text-3xl font-bold normal-case tracking-normal md:text-4xl">{tour.title}</h1>
        <p className="mt-2 excursion-parus-text text-stone-600">
          {[where, tourDays(tour.duration_days) + ' / ' + nightsLabel(tour.duration_days)].filter(Boolean).join(' · ')}
        </p>
        {tour.categories.length > 0 && (
          <div className="mt-3 flex flex-wrap gap-1.5">
            {tour.categories.map((c) => (
              <Link
                key={c.slug}
                to={`/tours/${c.slug}`}
                className="rounded-full border border-border bg-surface px-3 py-1 text-xs text-ink hover:border-teal hover:text-teal"
              >
                {c.name}
              </Link>
            ))}
          </div>
        )}
      </header>

      <div className="container-site grid gap-8 py-8 lg:grid-cols-[1fr_340px]">
        <div className="min-w-0 space-y-8">
          {gallery.length > 0 ? (
            <ExcursionHeroGallery images={gallery} title={tour.title} />
          ) : (
            <ExcursionCover cover={tour.cover_image_url} title={tour.title} priority className="aspect-video w-full max-h-105" />
          )}

          <div className="rounded-3xl bg-white p-4 shadow-lg sm:p-6">
            <dl className="grid grid-cols-2 gap-4 text-sm sm:grid-cols-4">
              <Fact label="Тривалість" value={`${tourDays(tour.duration_days)} / ${nightsLabel(tour.duration_days)}`} />
              <Fact label="Група" value={`до ${tour.max_participants} учасників`} />
              <Fact label="Старт" value={content.start_city || tour.start_city_name || '—'} />
              <Fact label="Закінчення" value={content.end_city || '—'} />
              <Fact label="Заїздів" value={String(departures.length)} />
              <Fact label="Найближчий заїзд" value={departures[0] ? formatDate(departures[0].start_date, { day: 'numeric', month: 'long', year: 'numeric' }) : '—'} />
              {content.difficulty && <Fact label="Складність" value={content.difficulty} />}
              {content.age_info && <Fact label="Вік" value={content.age_info} />}
            </dl>
          </div>

          {content.summary && <p className="excursion-parus-text text-lg">{content.summary}</p>}

          {content.description_html && (
            <Section title="Про тур">
              <div className="excursion-body" dangerouslySetInnerHTML={{ __html: sanitizeHtml(content.description_html) }} />
            </Section>
          )}

          <Section title="Дати заїздів" id="dates">
            {departures.length === 0 ? (
              <p>Найближчих дат немає.</p>
            ) : (
              <ul className="space-y-2">
                {departures.map((d) => (
                  <DepartureRow key={d.id} d={d} onPick={isPreview ? undefined : () => openInquiry(d.id)} />
                ))}
              </ul>
            )}
          </Section>

          {(content.route_points.length > 0 || content.route || content.start_city || content.end_city) && (
            <Section title="Маршрут">
              {content.route_points.length > 0 ? (
                <p className="font-medium">{content.route_points.join(' → ')}</p>
              ) : content.route ? (
                <Paragraphs text={content.route} />
              ) : (
                <p className="font-medium">
                  {content.start_city || '—'} → {content.end_city || '—'}
                </p>
              )}
            </Section>
          )}

          {content.program.length > 0 && (
            <Section title="Програма по днях">
              <ol className="space-y-2">
                {content.program.map((d, i) => (
                  <li key={i}>
                    <details className="rounded-xl border border-border bg-white px-3 py-2" open={i === 0}>
                      <summary className="cursor-pointer font-medium">
                        День {d.day}
                        {d.title ? `. ${d.title}` : ''}
                      </summary>
                      {d.description && <p className="mt-2 whitespace-pre-line text-stone-700">{d.description}</p>}
                    </details>
                  </li>
                ))}
              </ol>
            </Section>
          )}

          {content.accommodation && (
            <Section title="Проживання">
              <Paragraphs text={content.accommodation} />
            </Section>
          )}
          {content.meals && (
            <Section title="Харчування">
              <Paragraphs text={content.meals} />
            </Section>
          )}

          <Section title="Вартість">
            <p className="font-display text-2xl font-bold text-teal">{tourPrice(tour.price, tour.currency)}</p>
            <p className="text-sm text-stone-500">за одного учасника</p>
            {content.price_includes.length > 0 && (
              <div>
                <h3 className="mt-3 font-medium">Входить у вартість</h3>
                <Bullets items={content.price_includes} tone="plus" />
              </div>
            )}
            {content.price_excludes.length > 0 && (
              <div>
                <h3 className="mt-3 font-medium">Оплачується додатково</h3>
                <Bullets items={content.price_excludes} tone="plain" />
              </div>
            )}
            {content.not_included.length > 0 && (
              <div>
                <h3 className="mt-3 font-medium">Не входить у вартість</h3>
                <Bullets items={content.not_included} tone="minus" />
              </div>
            )}
            <Paragraphs text={content.price_notes} />
          </Section>

          {content.booking_terms && (
            <Section title="Умови бронювання та оплати">
              <Paragraphs text={content.booking_terms} />
            </Section>
          )}

          {content.transfer && (
            <Section title="Трансфер">
              <Paragraphs text={content.transfer} />
            </Section>
          )}
          {content.documents && (
            <Section title="Документи">
              <Paragraphs text={content.documents} />
            </Section>
          )}
          {content.packing_list.length > 0 && (
            <Section title="Що взяти з собою">
              <Bullets items={content.packing_list} />
            </Section>
          )}
          {content.extra_sections.map((x, i) => (
            <Section key={i} title={x.title || 'Додатково'}>
              <Paragraphs text={x.body} />
            </Section>
          ))}

          {tour.organizer && (
            <Section title="Організатор">
              <div className="flex items-start gap-3">
                {tour.organizer.logo_url && (
                  <img src={resolveMediaUrl(tour.organizer.logo_url)} alt="" className="h-14 w-14 shrink-0 rounded-full object-cover" />
                )}
                <div className="min-w-0">
                  <p className="font-medium">{tour.organizer.name}</p>
                  <p className="text-xs text-stone-500">
                    {tour.organizer.kind === 'organization' ? 'Організація · організатор туру' : 'Приватний організатор туру'}
                  </p>
                  {tour.organizer.is_guide && tour.organizer.guide_slug && (
                    <Link to={`/guide/${tour.organizer.guide_slug}`} className="text-sm text-teal hover:underline">
                      Профіль гіда →
                    </Link>
                  )}
                </div>
              </div>
              <Paragraphs text={tour.organizer.about} />
            </Section>
          )}
        </div>

        <aside className="hidden h-fit lg:sticky lg:top-26.25 lg:block">
          <div className="card space-y-4 border-brand-200 shadow-lg">{booking}</div>
        </aside>
      </div>

      <div
        className="fixed inset-x-0 bottom-0 z-40 border-t border-divider bg-page/95 px-5 py-3 backdrop-blur-sm lg:hidden"
        style={{ paddingBottom: 'max(0.75rem, env(safe-area-inset-bottom))' }}
      >
        <div className="mx-auto flex max-w-365 items-center gap-3">
          <div className="min-w-0 flex-1">
            <p className="font-display text-xl font-bold leading-tight text-teal">{tourPrice(tour.price, tour.currency)}</p>
            <p className="truncate text-xs text-stone-500">
              {departures[0] ? formatDateRange(departures[0].start_date, departures[0].end_date) : 'за особу'}
            </p>
          </div>
          {!isPreview && (
            <button type="button" className="btn-primary shrink-0 px-4 py-2.5 text-sm" onClick={() => openInquiry()}>
              Залишити заявку
            </button>
          )}
          <button
            type="button"
            className="btn-secondary shrink-0 px-3 py-2.5 text-sm"
            onClick={() => document.getElementById('organizer-contacts-mobile')?.scrollIntoView({ behavior: 'smooth' })}
          >
            Контакти
          </button>
        </div>
      </div>

      <div id="organizer-contacts-mobile" className="container-site pb-6 lg:hidden">
        <div className="card space-y-3">
          <p className="text-sm font-medium text-stone-800">Контакти організатора</p>
          {contactLinks.length > 0 && <GuideContactPills links={contactLinks} />}
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {contacts.phone && (
              <a href={`tel:${contacts.phone.replace(/[^\d+]/g, '')}`} className="text-teal hover:underline">
                {contacts.phone}
              </a>
            )}
            {contacts.website && (
              <a href={contacts.website} target="_blank" rel="noopener noreferrer nofollow" className="text-teal hover:underline">
                Сайт організатора
              </a>
            )}
          </div>
        </div>
      </div>

      <div className="container-site pb-10">
        <Link to="/tours" className="text-brand-700 hover:underline">
          ← Усі тури
        </Link>
      </div>

      <TourInquiryDialog
        open={inquiryOpen}
        onClose={() => setInquiryOpen(false)}
        tourId={tour.id}
        departures={departures}
        initialDepartureId={pickedDeparture}
        ownTour={ownTour}
      />
    </div>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-xs text-stone-500">{label}</dt>
      <dd className="mt-0.5 font-medium">{value}</dd>
    </div>
  )
}

function BookingPanel({
  tour,
  departures,
  onInquiry,
  contacts,
}: {
  tour: TourDetail
  departures: TourDeparture[]
  onInquiry: () => void
  contacts: ReactNode
}) {
  const next = departures[0]
  const anySeats = departures.some((d) => d.seats_available > 0)
  return (
    <>
      <div>
        <p className="font-display text-3xl font-bold text-teal">{tourPrice(tour.price, tour.currency)}</p>
        <p className="excursion-parus-muted">за одного учасника · {tourDays(tour.duration_days)}</p>
      </div>
      {next && (
        <p className="text-sm">
          Найближчий заїзд: <span className="font-medium">{formatDate(next.start_date, { day: 'numeric', month: 'long', year: 'numeric' })}</span>
          {departures.length > 1 && (
            <>
              {' · '}
              <a href="#dates" className="text-teal hover:underline">
                усі дати ({departures.length})
              </a>
            </>
          )}
        </p>
      )}
      <div className="rounded-xl border border-sand-200 bg-sand-50/70 p-3 text-xs text-stone-700">
        <p className="font-semibold text-ink">Оплата туру — напряму організатору</p>
        <p className="mt-1">
          Онлайн-оплати на сайті немає. Заявка відкриває чат з організатором для узгодження передоплати, способів та строків оплати.
        </p>
      </div>
      {!tour.preview && (
        <button type="button" className="btn-primary w-full" onClick={onInquiry} disabled={!anySeats}>
          {anySeats ? 'Залишити заявку' : 'Місць немає'}
        </button>
      )}
      <div className="border-t border-stone-100 pt-3">
        <p className="text-sm font-medium text-stone-800">Контакти організатора</p>
        {contacts}
      </div>
    </>
  )
}
