import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toursApi, type OwnerTour, type TourInquiry, type TourOrganizerInput } from '@gaido/api-client/api/tours'
import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import { useHasRole } from '@gaido/api-client/hooks/useAuth'
import GalleryField from '../../components/GalleryField'
import { Field } from '../../components/tours/TourFormFields'
import TourInquiryThread from '../../components/tours/TourInquiryThread'
import { OWNER_STATE_LABELS, TOUR_INQUIRY_STATUS_LABELS, TOUR_INQUIRY_STATUS_TONE, formatDateRange, tourDays, tourPrice } from '../../lib/tours'
import { useOrganizerAccount } from './OrganizerLayout'

export function fieldErrors(error: unknown): Record<string, string> {
  if (!(error instanceof ApiClientError)) return {}
  const details = error.details as { fields?: { field: string; message: string }[] } | undefined
  const out: Record<string, string> = {}
  for (const f of details?.fields ?? []) if (!out[f.field]) out[f.field] = f.message
  return out
}

// ================================ Тарифи ================================

/** Інформаційний блок про платне розміщення. Тарифна сітка і ціни — пізніше. */
export function TariffsInfo({ compact = false }: { compact?: boolean }) {
  return (
    <section className="card space-y-2 border-amber-200 bg-amber-50/50">
      <h2 className="font-display text-lg font-bold">Розміщення турів — платне</h2>
      <p className="text-sm text-stone-700">
        Тарифна сітка та ціни розміщення зараз узгоджуються і будуть опубліковані пізніше. Поки що оплата й умови
        обговорюються з адміністрацією Gaido напряму, поза сайтом.
      </p>
      {!compact && (
        <ol className="list-decimal space-y-1 pl-5 text-sm text-stone-700">
          <li>Заповніть профіль організатора і створіть тур із датами заїздів.</li>
          <li>Надішліть тур на погодження — адміністратор звʼяжеться з вами щодо умов розміщення.</li>
          <li>Після домовленості адміністратор вручну погоджує тур, і він зʼявляється в каталозі.</li>
        </ol>
      )}
      <p className="text-xs text-stone-500">Онлайн-оплати та автоматичної перевірки оплати на сайті поки немає.</p>
    </section>
  )
}

export function OrganizerTariffsPage() {
  return <TariffsInfo />
}

// ================================ Огляд ================================

export function OrganizerOverviewPage() {
  const account = useOrganizerAccount()
  const isGuide = useHasRole('ROLE_GUIDE')
  const organizer = account.data?.organizer
  const tours = useQuery({ queryKey: ['organizer-tours'], queryFn: () => toursApi.myTours(), enabled: !!organizer })

  if (!organizer) {
    return (
      <div className="space-y-4">
        <div className="card space-y-3">
          <h2 className="font-display text-xl font-bold">Розміщуйте багатоденні тури на Gaido</h2>
          <p className="text-sm text-stone-600">
            Тур — це збірна поїздка від 2 днів з конкретними датами заїздів. Одноденні поїздки додавайте як екскурсії
            {isGuide ? ' у кабінеті гіда' : ''}.
          </p>
          <ul className="list-disc space-y-1 pl-5 text-sm text-stone-700">
            <li>Кілька заїздів з однаковими умовами, повторення щотижня чи щомісяця</li>
            <li>Облік вільних місць окремо для кожного заїзду</li>
            <li>Заявки та чат з мандрівниками в одному кабінеті</li>
          </ul>
          <Link to="/account/tours/profile" className="btn-primary inline-flex">
            {isGuide ? 'Створити профіль організатора з даних гіда' : 'Заповнити профіль організатора'}
          </Link>
        </div>
        <TariffsInfo compact />
      </div>
    )
  }

  const items = tours.data?.items ?? []
  const count = (states: string[]) => items.filter((t) => states.includes(t.state)).length
  const counts = account.data?.inquiry_counts ?? {}
  return (
    <div className="space-y-4">
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="У каталозі" value={count(['published'])} to="/account/tours/list" />
        <Stat label="На погодженні" value={count(['pending']) + items.filter((t) => t.state === 'published' && (t.changes_status === 'pending' || t.pending_departures > 0)).length} to="/account/tours/list" />
        <Stat label="Чернетки" value={count(['draft', 'rejected', 'no_dates'])} to="/account/tours/list" />
        <Stat label="Нові заявки" value={counts.new ?? 0} to="/account/tours/inquiries?status=new" />
      </div>
      <div className="flex flex-wrap gap-2">
        <Link to="/account/tours/new" className="btn-primary">
          Створити тур
        </Link>
        <Link to="/account/tours/inquiries" className="btn-secondary">
          Заявки
        </Link>
      </div>
      <TariffsInfo compact />
    </div>
  )
}

function Stat({ label, value, to }: { label: string; value: number; to: string }) {
  return (
    <Link to={to} className="card hover:bg-tint">
      <p className="text-sm text-stone-500">{label}</p>
      <p className="font-display text-2xl font-bold">{value}</p>
    </Link>
  )
}

// ================================ Профіль ================================

const EMPTY_PROFILE: TourOrganizerInput = {
  kind: 'individual',
  name: '',
  about: '',
  logo_url: '',
  phone: '',
  email: '',
  telegram: '',
  viber: '',
  whatsapp: '',
  website: '',
}

export function OrganizerProfilePage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const account = useOrganizerAccount()
  const [form, setForm] = useState<TourOrganizerInput>(EMPTY_PROFILE)
  const [saved, setSaved] = useState(false)
  const existing = account.data?.organizer
  const guide = account.data?.guide

  useEffect(() => {
    if (existing) {
      setForm({
        kind: existing.kind, name: existing.name, about: existing.about, logo_url: existing.logo_url, phone: existing.phone,
        email: existing.email, telegram: existing.telegram, viber: existing.viber, whatsapp: existing.whatsapp, website: existing.website,
      })
    } else if (guide) {
      setForm({
        ...EMPTY_PROFILE,
        name: guide.display_name, about: guide.about, logo_url: guide.avatar_url ?? '', phone: guide.phone,
        email: guide.email, telegram: guide.telegram, viber: guide.viber, whatsapp: guide.whatsapp,
      })
    }
  }, [existing, guide])

  const save = useMutation({
    mutationFn: () => toursApi.saveProfile(form),
    onSuccess: async () => {
      setSaved(true)
      await qc.invalidateQueries({ queryKey: ['organizer-account'] })
      if (!existing) navigate('/account/tours')
    },
  })
  const errs = fieldErrors(save.error)
  const set = (patch: Partial<TourOrganizerInput>) => {
    setSaved(false)
    setForm((f) => ({ ...f, ...patch }))
  }

  return (
    <form
      className="card max-w-2xl space-y-4"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <h2 className="font-display text-xl font-bold">Профіль організатора</h2>
      {!existing && guide && (
        <p className="rounded-xl bg-sand-50 p-3 text-sm text-stone-700">
          Ми підставили дані з вашого профілю гіда. Профіль організатора привʼязаний до того самого акаунта.
        </p>
      )}
      <fieldset className="space-y-2 text-sm">
        <legend className="font-medium">Хто організовує тури *</legend>
        <div className="flex flex-wrap gap-2">
          {(
            [
              ['individual', 'Приватна особа'],
              ['organization', 'Організація / компанія'],
            ] as const
          ).map(([value, label]) => (
            <label key={value} className={`cursor-pointer rounded-xl border px-4 py-2 ${form.kind === value ? 'border-teal bg-teal/5' : 'border-border'}`}>
              <input type="radio" className="sr-only" name="kind" value={value} checked={form.kind === value} onChange={() => set({ kind: value })} />
              {label}
            </label>
          ))}
        </div>
      </fieldset>
      <Field label={form.kind === 'organization' ? 'Назва організації' : 'Імʼя та прізвище'} required error={errs.name}>
        <input className="input" value={form.name} onChange={(e) => set({ name: e.target.value })} maxLength={200} aria-invalid={!!errs.name} />
      </Field>
      <Field label="Про організатора" hint="Досвід, які тури проводите, чим відрізняєтеся">
        <textarea className="input min-h-28" value={form.about} onChange={(e) => set({ about: e.target.value })} maxLength={3000} />
      </Field>
      <GalleryField
        label="Логотип або фото"
        value={form.logo_url ? [form.logo_url] : []}
        onChange={(v) => set({ logo_url: v[v.length - 1] ?? '' })}
        cropAspect={1}
        uploader={toursApi.uploadMedia}
      />
      <div className="space-y-1">
        <p className="text-sm font-medium">Контакти *</p>
        <p className="text-xs text-stone-500">Хоча б один спосіб звʼязку. Контакти показуються на сторінках ваших турів.</p>
        {errs.phone && <p className="text-sm text-red-600">{errs.phone}</p>}
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="Телефон">
          <input className="input" type="tel" value={form.phone} onChange={(e) => set({ phone: e.target.value })} />
        </Field>
        <Field label="E-mail" error={errs.email}>
          <input className="input" type="email" value={form.email} onChange={(e) => set({ email: e.target.value })} />
        </Field>
        <Field label="Telegram">
          <input className="input" value={form.telegram} onChange={(e) => set({ telegram: e.target.value })} placeholder="@username" />
        </Field>
        <Field label="Viber">
          <input className="input" value={form.viber} onChange={(e) => set({ viber: e.target.value })} />
        </Field>
        <Field label="WhatsApp">
          <input className="input" value={form.whatsapp} onChange={(e) => set({ whatsapp: e.target.value })} />
        </Field>
        <Field label="Сайт">
          <input className="input" value={form.website} onChange={(e) => set({ website: e.target.value })} placeholder="https://" />
        </Field>
      </div>
      {save.isError && !Object.keys(errs).length && <p className="text-sm text-red-600">{formatApiError(save.error)}</p>}
      {saved && <p className="text-sm text-teal">Профіль збережено.</p>}
      <button type="submit" className="btn-primary" disabled={save.isPending}>
        {save.isPending ? 'Зберігаємо…' : existing ? 'Зберегти профіль' : 'Створити профіль організатора'}
      </button>
    </form>
  )
}

// ================================ Тури ================================

function stateTone(state: string) {
  switch (state) {
    case 'published':
      return 'bg-teal/10 text-teal'
    case 'pending':
      return 'bg-amber-100 text-amber-900'
    case 'rejected':
      return 'bg-red-50 text-red-700'
    default:
      return 'bg-sand-100 text-stone-700'
  }
}

function TourRow({ t }: { t: OwnerTour }) {
  const reviewHint =
    t.state === 'published' && t.changes_status === 'pending'
      ? 'Зміни на погодженні — відвідувачі бачать попередню версію'
      : t.state === 'published' && t.changes_status === 'rejected'
        ? 'Зміни відхилено — відвідувачі бачать попередню версію'
        : t.state === 'published' && t.has_unpublished_changes
          ? 'Є неопубліковані зміни — надішліть на погодження'
          : t.draft_departures > 0
            ? `Нових дат не надіслано: ${t.draft_departures}`
            : t.pending_departures > 0
              ? `Дат на погодженні: ${t.pending_departures}`
              : ''
  return (
    <article className="card flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-2">
          <h3 className="font-display text-lg font-bold">{t.title}</h3>
          <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${stateTone(t.state)}`}>{OWNER_STATE_LABELS[t.state]}</span>
        </div>
        <p className="mt-1 text-sm text-stone-600">
          {[t.country_name, tourDays(t.duration_days), tourPrice(t.price, t.currency)].filter(Boolean).join(' · ')}
        </p>
        <p className="mt-1 text-sm text-stone-600">
          {t.next_departure ? `Найближчий заїзд: ${formatDateRange(t.next_departure.start_date, t.next_departure.end_date)}` : 'Майбутніх заїздів немає'}
        </p>
        {reviewHint && <p className="mt-1 text-sm text-amber-800">{reviewHint}</p>}
        {t.review_note && (t.state === 'rejected' || t.changes_status === 'rejected') && (
          <p className="mt-1 text-sm text-red-700">Коментар адміністратора: {t.review_note}</p>
        )}
      </div>
      <div className="flex flex-wrap gap-2">
        <Link to={`/account/tours/${t.id}/edit`} className="btn-secondary py-1.5 text-sm">
          Редагувати
        </Link>
        <Link to={`/tour/${t.slug || t.id}${t.state === 'published' && !t.has_unpublished_changes ? '' : '?preview=1'}`} className="btn-secondary py-1.5 text-sm">
          {t.state === 'published' ? 'У каталозі' : 'Перегляд'}
        </Link>
      </div>
    </article>
  )
}

export function OrganizerToursPage() {
  const { data, isLoading, isError, error } = useQuery({ queryKey: ['organizer-tours'], queryFn: () => toursApi.myTours() })
  const items = data?.items ?? []
  const groups = [
    { title: 'У каталозі', items: items.filter((t) => t.state === 'published') },
    { title: 'На погодженні', items: items.filter((t) => t.state === 'pending') },
    { title: 'Чернетки', hint: 'Не видно відвідувачам: чернетки, відхилені і тури без майбутніх дат', items: items.filter((t) => ['draft', 'rejected', 'no_dates'].includes(t.state)) },
  ]
  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="font-display text-xl font-bold">Мої тури</h2>
        <Link to="/account/tours/new" className="btn-primary">
          Створити тур
        </Link>
      </div>
      {isLoading && <div className="card text-sm text-stone-500">Завантаження…</div>}
      {isError && <div className="card text-sm text-red-600">{formatApiError(error)}</div>}
      {!isLoading && items.length === 0 && <div className="card text-sm text-stone-500">Турів поки немає. Створіть перший.</div>}
      {groups.map(
        (g) =>
          g.items.length > 0 && (
            <section key={g.title} className="space-y-2">
              <h3 className="font-medium">
                {g.title} <span className="text-stone-500">({g.items.length})</span>
              </h3>
              {g.hint && <p className="text-xs text-stone-500">{g.hint}</p>}
              {g.items.map((t) => (
                <TourRow key={t.id} t={t} />
              ))}
            </section>
          ),
      )}
    </div>
  )
}

// ================================ Заявки ================================

const INQUIRY_FILTERS = [
  { id: 'new', label: 'Нові' },
  { id: 'discussing', label: 'В роботі' },
  { id: 'pending', label: 'Очікують' },
  { id: 'booked', label: 'Підтверджені' },
  { id: 'archive', label: 'Архів' },
] as const

export function TourInquiryList({ items, hrefFor, viewer }: { items: TourInquiry[]; hrefFor: (i: TourInquiry) => string; viewer: 'tourist' | 'organizer' }) {
  return (
    <ul className="space-y-2">
      {items.map((inq) => (
        <li key={inq.id} className="card clickable space-y-2">
          <div className="flex items-start justify-between gap-3">
            <Link to={hrefFor(inq)} className="clickable-link min-w-0 flex-1">
              <p className="font-medium text-ink">{inq.tour_title}</p>
              <p className="mt-0.5 text-sm text-stone-600">
                {viewer === 'organizer' ? inq.tourist_name || 'Мандрівник' : `Організатор: ${inq.organizer_name}`}
              </p>
              <p className="mt-1 text-xs text-stone-500">
                Заїзд: {formatDateRange(inq.start_date, inq.end_date)} · учасників: {inq.party_size}
                {inq.tour_price ? ` · ${tourPrice(inq.tour_price, inq.tour_currency || 'EUR')} за особу` : ''}
              </p>
              <p className="mt-0.5 text-xs text-stone-400">
                Подано: {new Date(inq.created_at).toLocaleDateString('uk-UA')}
                {inq.last_preview ? ` · ${inq.last_preview}` : ''}
              </p>
            </Link>
            <div className="shrink-0 text-right">
              <span className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-medium ${TOUR_INQUIRY_STATUS_TONE[inq.status]}`}>
                {TOUR_INQUIRY_STATUS_LABELS[inq.status]}
              </span>
              {inq.unread > 0 && (
                <div>
                  <span className="mt-1 inline-block rounded-full bg-teal px-2 py-0.5 text-xs text-white">{inq.unread}</span>
                </div>
              )}
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-3 border-t border-divider/60 pt-2 text-xs">
            <Link to={hrefFor(inq)} className="relative z-10 font-medium text-teal-deep hover:underline">
              Відкрити чат заявки →
            </Link>
            {inq.tour_slug && (
              <Link to={`/tour/${inq.tour_slug}`} className="relative z-10 text-stone-600 hover:text-teal-deep hover:underline">
                Сторінка туру
              </Link>
            )}
          </div>
        </li>
      ))}
    </ul>
  )
}

export function OrganizerInquiriesPage() {
  const [params, setParams] = useSearchParams()
  const status = params.get('status') || 'new'
  const departureId = Number(params.get('departure_id')) || undefined
  const { data, isLoading } = useQuery({
    queryKey: ['organizer-inquiries', status, departureId],
    queryFn: () => toursApi.organizerInquiries(departureId ? '' : status, departureId),
    placeholderData: keepPreviousData,
    refetchInterval: 30_000,
  })
  const counts = data?.counts ?? {}
  const items = data?.items ?? []
  return (
    <div className="space-y-4">
      {departureId ? (
        <p className="text-sm">
          Заявки на обраний заїзд ·{' '}
          <button type="button" className="text-teal hover:underline" onClick={() => setParams({})}>
            усі заявки
          </button>
        </p>
      ) : (
        <div className="flex flex-wrap gap-2">
          {INQUIRY_FILTERS.map((f) => (
            <button key={f.id} type="button" className={status === f.id ? 'btn-primary text-sm' : 'btn-secondary text-sm'} onClick={() => setParams({ status: f.id })}>
              {f.label}
              {f.id !== 'archive' ? ` (${counts[f.id] ?? 0})` : ''}
            </button>
          ))}
        </div>
      )}
      {isLoading && <div className="card text-sm text-stone-500">Завантаження…</div>}
      {!isLoading && items.length === 0 && (
        <div className="card text-sm text-stone-600">Тут зʼявляться заявки мандрівників на заїзди ваших турів.</div>
      )}
      <TourInquiryList items={items} viewer="organizer" hrefFor={(i) => `/account/tours/inquiries/${i.id}`} />
    </div>
  )
}

export function OrganizerInquiryThreadPage() {
  const id = Number(useParams().id)
  return id ? <TourInquiryThread inquiryId={id} viewer="organizer" /> : <p>Невірний запит.</p>
}
