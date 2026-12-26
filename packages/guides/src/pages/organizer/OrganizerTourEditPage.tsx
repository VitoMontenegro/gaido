import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/client'
import { formatApiError } from '@gaido/api-client/api/http'
import {
  EMPTY_TOUR_CONTENT,
  normalizeTourContent,
  toursApi,
  type OwnerTour,
  type TourFields,
} from '@gaido/api-client/api/tours'
import GalleryField from '../../components/GalleryField'
import DeparturesEditor from '../../components/tours/DeparturesEditor'
import { ExtraSectionsField, Field, ListField, ProgramField } from '../../components/tours/TourFormFields'
import { OWNER_STATE_HINTS, OWNER_STATE_LABELS, TOUR_CURRENCIES, TOUR_MAX_DAYS, TOUR_MAX_PARTICIPANTS, TOUR_MIN_DAYS, TOUR_MIN_PHOTOS, isSameCity, todayKyiv, tourPrice, tourRequirements, type TourRequirement } from '../../lib/tours'
import { fieldErrors } from './OrganizerPages'


const EMPTY: TourFields = {
  title: '',
  country_id: null,
  country_ids: [],
  multi_country: false,
  start_city_id: null,
  destination: '',
  duration_days: 3,
  price: 0,
  currency: 'EUR',
  max_participants: 12,
  cover_image_url: '',
  category_ids: [],
  content: EMPTY_TOUR_CONTENT,
}

/** Межі полів для збереження чернетки (обовʼязкові — лише при надсиланні на погодження). */
export function validateTourFields(f: TourFields): Record<string, string> {
  const e: Record<string, string> = {}
  if (f.title.trim().length > 200) e.title = 'Назва — максимум 200 символів'
  if (f.content.summary.length > 600) e['content.summary'] = 'Короткий опис — максимум 600 символів'
  if (f.duration_days && (f.duration_days < TOUR_MIN_DAYS || f.duration_days > TOUR_MAX_DAYS)) {
    e.duration_days = f.duration_days < TOUR_MIN_DAYS
      ? 'Тур триває щонайменше 2 дні. Одноденні поїздки додавайте як екскурсії'
      : `Тривалість — максимум ${TOUR_MAX_DAYS} днів`
  }
  if (f.max_participants > TOUR_MAX_PARTICIPANTS) e.max_participants = `Учасників — максимум ${TOUR_MAX_PARTICIPANTS}`
  const late = f.content.program.find((d) => d.day > f.duration_days)
  if (late && f.duration_days >= TOUR_MIN_DAYS) e['content.program'] = `День ${late.day} виходить за тривалість тура (${f.duration_days} дн.)`
  return e
}

function Card({ title, children, hint }: { title: string; children: ReactNode; hint?: string }) {
  return (
    <section className="card space-y-4">
      <div>
        <h2 className="font-display text-lg font-bold">{title}</h2>
        {hint && <p className="mt-0.5 text-sm text-stone-500">{hint}</p>}
      </div>
      {children}
    </section>
  )
}

export default function OrganizerTourEditPage() {
  const params = useParams()
  const id = params.id ? Number(params.id) : 0
  const isNew = !id
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [form, setForm] = useState<TourFields>(EMPTY)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [notice, setNotice] = useState('')
  const [toast, setToast] = useState('')
  const [summaryMode, setSummaryMode] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [sameCity, setSameCity] = useState(false)

  useEffect(() => {
    if (!toast) return
    const t = window.setTimeout(() => setToast(''), 4000)
    return () => window.clearTimeout(t)
  }, [toast])

  const tourQ = useQuery({ queryKey: ['organizer-tour', id], queryFn: () => toursApi.myTour(id), enabled: !isNew })
  const tour = tourQ.data
  useEffect(() => {
    if (!tour) return
    const ids = tour.fields.country_ids?.length ? tour.fields.country_ids : tour.fields.country_id ? [tour.fields.country_id] : []
    setForm({
      ...EMPTY,
      ...tour.fields,
      category_ids: tour.fields.category_ids ?? [],
      country_ids: ids,
      multi_country: !!tour.fields.multi_country || ids.length > 1,
      content: normalizeTourContent(tour.fields.content),
    })
    setSameCity(isSameCity(tour.fields.content))
    setDirty(false)
  }, [tour])

  const countriesQ = useQuery({ queryKey: ['geo-countries'], queryFn: () => catalogApi.countries(), staleTime: 10 * 60_000 })
  const countries = countriesQ.data?.items ?? []
  const categoriesQ = useQuery({ queryKey: ['tour-categories'], queryFn: () => toursApi.categories(), staleTime: 5 * 60_000 })

  const set = (patch: Partial<TourFields>) => {
    setDirty(true)
    setNotice('')
    setForm((f) => ({ ...f, ...patch }))
  }
  const toggleCategory = (catId: number) => {
    setDirty(true)
    setNotice('')
    setForm((f) => ({
      ...f,
      category_ids: f.category_ids.includes(catId) ? f.category_ids.filter((x) => x !== catId) : [...f.category_ids, catId],
    }))
  }
  const setContent = (patch: Partial<TourFields['content']>) => {
    setDirty(true)
    setNotice('')
    setForm((f) => ({ ...f, content: { ...f.content, ...patch } }))
  }

  const refresh = (t?: OwnerTour) => {
    if (t) qc.setQueryData(['organizer-tour', t.id], t)
    void qc.invalidateQueries({ queryKey: ['organizer-tour', id] })
    void qc.invalidateQueries({ queryKey: ['organizer-tours'] })
  }

  const save = useMutation({
    mutationFn: () => {
      // Дні програми понад тривалість не зберігаємо (тривалість могли зменшити).
      const ids = form.multi_country ? form.country_ids ?? [] : form.country_id ? [form.country_id] : []
      const payload: TourFields = {
        ...form,
        country_ids: ids,
        country_id: ids[0] ?? null,
        multi_country: !!form.multi_country,
        content: { ...form.content, program: form.content.program.filter((d) => d.day >= 1 && d.day <= form.duration_days) },
      }
      return isNew ? toursApi.create(payload) : toursApi.update(id, payload)
    },
    onSuccess: (t) => {
      setDirty(false)
      setErrors({})
      setToast('Збережено')
      if (isNew) {
        navigate(`/account/tours/${t.id}/edit`, { replace: true })
        setSummaryMode(true)
        setNotice('Чернетку збережено. Додайте дату заїзду та натисніть «Відправити на модерацію».')
      } else {
        setSummaryMode(true)
        setNotice(
          t.status === 'PUBLISHED'
            ? 'Зміни збережено. Перевірте підсумок і надішліть на модерацію, щоб оновити тур у каталозі.'
            : 'Збережено. Перевірте готовність туру нижче та натисніть «Відправити на модерацію».',
        )
      }
      refresh(t)
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },
    onError: (err) => setErrors(fieldErrors(err)),
  })
  const action = useMutation({
    mutationFn: (kind: 'submit' | 'withdraw' | 'discard' | 'unpublish' | 'delete') => {
      switch (kind) {
        case 'submit':
          return toursApi.submit(id)
        case 'withdraw':
          return toursApi.withdraw(id)
        case 'discard':
          return toursApi.discardChanges(id)
        case 'unpublish':
          return toursApi.unpublish(id)
        case 'delete':
          return toursApi.remove(id).then(() => null)
      }
    },
    onSuccess: (t, kind) => {
      if (kind === 'delete') {
        void qc.invalidateQueries({ queryKey: ['organizer-tours'] })
        navigate('/account/tours/list')
        return
      }
      setNotice(
        kind === 'submit'
          ? 'Очікуйте, з вами звʼяжеться адміністрація щодо оплати та публікації.'
          : kind === 'withdraw'
            ? 'Тур відкликано з погодження — можна редагувати.'
            : kind === 'discard'
              ? 'Неопубліковані зміни скасовано.'
              : 'Тур знято з публікації і переведено в чернетки.',
      )
      if (kind === 'submit') {
        setToast('Тур відправлено на модерацію')
        setSummaryMode(false)
      }
      refresh(t ?? undefined)
    },
    onError: (err) => setErrors(fieldErrors(err)),
  })

  const locked = !!tour && (tour.status === 'PENDING' || tour.changes_status === 'pending')
  const grouped = useMemo(() => {
    const groups = categoriesQ.data?.groups ?? []
    const items = categoriesQ.data?.items ?? []
    return groups.map((g) => ({ ...g, items: items.filter((c) => c.group === g.code) })).filter((g) => g.items.length)
  }, [categoriesQ.data])

  if ((!isNew && tourQ.isLoading) || countriesQ.isLoading) {
    return (
      <div className="space-y-4" aria-busy="true">
        <div className="h-8 w-48 animate-pulse rounded-xl bg-sand-100" />
        <div className="card space-y-3">
          <div className="h-5 w-40 animate-pulse rounded bg-sand-100" />
          <div className="h-10 w-full animate-pulse rounded-xl bg-sand-100" />
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="h-10 animate-pulse rounded-xl bg-sand-100" />
            <div className="h-10 animate-pulse rounded-xl bg-sand-100" />
          </div>
        </div>
      </div>
    )
  }
  if (!isNew && (tourQ.isError || !tour)) return <div className="card text-sm text-red-600">Тур не знайдено.</div>

  const onSubmitForm = () => {
    const e = validateTourFields(form)
    setErrors(e)
    if (Object.keys(e).length) {
      const first = Object.keys(e)[0]
      document.querySelector<HTMLElement>(`[data-field="${first}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
      return
    }
    save.mutate()
  }

  const missing = tourRequirements(form).filter((r) => !r.done)
  const today = todayKyiv()
  const upcomingAny = (tour?.departures ?? []).some((d) => d.status !== 'cancelled' && d.start_date >= today)
  const allMissing: TourRequirement[] = [
    ...missing,
    ...(!upcomingAny
      ? [{ field: 'departures', label: 'Дата заїзду', message: 'Додайте хоча б одну майбутню дату заїзду', done: false }]
      : []),
  ]
  const canSubmit =
    !!tour &&
    !locked &&
    !dirty &&
    (tour.status !== 'PUBLISHED' || tour.has_unpublished_changes || tour.draft_departures > 0)

  const trySubmit = () => {
    if (allMissing.length) {
      const e: Record<string, string> = {}
      for (const m of missing) e[m.field] = m.field === 'country_ids' ? m.message : 'Заповніть це поле'
      setErrors(e)
      setNotice('Заповніть усі обовʼязкові поля')
      const first = allMissing[0]?.field ?? 'title'
      const el = document.querySelector<HTMLElement>(`[data-field="${first}"]`)
      el?.scrollIntoView({ behavior: 'smooth', block: 'center' })
      window.setTimeout(() => el?.querySelector<HTMLElement>('input,select,textarea,button')?.focus(), 300)
      return
    }
    if (dirty || isNew) {
      setNotice('Спочатку збережіть зміни у формі, а потім надішліть на погодження.')
      return
    }
    if (!canSubmit) {
      setNotice(tour?.status === 'PUBLISHED' ? 'Немає змін для погодження' : 'Спочатку збережіть тур')
      return
    }
    action.mutate('submit')
  }

  return (
    <div className="space-y-4">
      <Link to="/account/tours/list" className="text-sm text-teal hover:underline">
        ← Мої тури
      </Link>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="font-display text-xl font-bold">{isNew ? 'Новий тур' : form.title || 'Тур'}</h2>
        {tour && (
          <span className="rounded-full bg-sand-100 px-3 py-1 text-sm" title={OWNER_STATE_HINTS[tour.state]}>
            {OWNER_STATE_LABELS[tour.state]}
          </span>
        )}
      </div>

      {toast && (
        <div
          role="status"
          aria-live="polite"
          className="fixed right-4 bottom-20 z-50 rounded-2xl bg-ink px-4 py-2.5 text-sm font-medium text-white shadow-lg"
        >
          ✓ {toast}
        </div>
      )}

      {locked && (
        <div className="rounded-2xl border border-amber-300 bg-amber-50 p-4 text-sm text-amber-950" role="alert">
          <p className="font-semibold">Редагування недоступне, поки тур на погодженні</p>
          <p className="mt-1">
            Поля форми переведено в режим перегляду. Очікуйте, з вами звʼяжеться адміністрація щодо оплати та публікації. Якщо потрібно внести
            правки зараз — відкличте тур на доопрацювання.
          </p>
          <button
            type="button"
            className="btn-secondary mt-3 text-sm"
            disabled={action.isPending}
            onClick={() => action.mutate('withdraw')}
          >
            Відкликати на доопрацювання
          </button>
        </div>
      )}

      {summaryMode && tour && !locked && (
        <div className="card space-y-4 border-teal/40 bg-teal/5">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <p className="text-xs font-semibold uppercase tracking-wide text-teal">Підсумок туру</p>
              <h3 className="font-display text-lg font-bold text-ink">{form.title || 'Тур'}</h3>
              <p className="mt-0.5 text-sm text-stone-600">
                {tourPrice(form.price, form.currency)} · {form.duration_days} дн. · до {form.max_participants} учасників · майбутніх заїздів:{' '}
                {(tour.departures ?? []).filter((d) => d.status !== 'cancelled' && d.start_date >= today).length}
              </p>
            </div>
            <button type="button" className="btn-secondary text-sm" onClick={() => setSummaryMode(false)}>
              Редагувати форму
            </button>
          </div>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              className="btn-primary text-sm"
              disabled={action.isPending || dirty}
              onClick={() => trySubmit()}
            >
              {action.isPending ? 'Надсилаємо…' : 'Відправити на модерацію'}
            </button>
            <Link to={`/tour/${tour.slug || tour.id}?preview=1`} className="btn-secondary text-sm">
              Попередній перегляд
            </Link>
          </div>
          {(missing.length > 0 || !upcomingAny) && (
            <p className="text-xs text-amber-900">
              Щоб кнопка «Відправити на модерацію» стала активною, заповніть відсутні пункти нижче та додайте хоча б одну дату заїзду.
            </p>
          )}
        </div>
      )}

      {tour && (
        <ReviewPanel
          tour={tour}
          locked={locked}
          dirty={dirty}
          hasDates={upcomingAny}
          missing={missing}
          onAction={(k) => (k === 'submit' ? trySubmit() : action.mutate(k))}
          pending={action.isPending}
        />
      )}
      {isNew && (
        <p className="rounded-xl bg-sand-50 p-3 text-sm text-stone-700">
          Чернетку можна зберегти з неповними даними. Для модерації і публікації потрібні всі пункти, позначені «*», фото локацій (мінімум{' '}
          {TOUR_MIN_PHOTOS}) і хоча б одна дата заїзду.
        </p>
      )}
      {notice && (
        <div role="alert" className={`rounded-xl p-3 text-sm font-medium ${notice.startsWith('Заповніть') ? 'border border-red-200 bg-red-50 text-red-700' : 'bg-teal/10 text-teal'}`}>
          {notice.startsWith('Заповніть') ? (
            <>
              <p className="font-semibold">Заповніть усі обовʼязкові поля: {allMissing.length}</p>
              <p className="mt-1 font-normal">
                {allMissing.map((m, i) => (
                  <span key={m.field}>
                    {i > 0 ? ', ' : ''}
                    <button
                      type="button"
                      className="underline hover:text-red-900"
                      onClick={() => {
                        const el = document.querySelector<HTMLElement>(`[data-field="${m.field}"]`)
                        el?.scrollIntoView({ behavior: 'smooth', block: 'center' })
                        window.setTimeout(() => el?.querySelector<HTMLElement>('input,select,textarea,button')?.focus(), 300)
                      }}
                    >
                      {m.label}
                    </button>
                  </span>
                ))}
              </p>
            </>
          ) : (
            notice
          )}
        </div>
      )}
      {action.isError && <p className="rounded-xl bg-red-50 p-3 text-sm text-red-700">{formatApiError(action.error)}</p>}

      {tour && (
        <div data-field="departures">
          <Card
            title="Дати заїздів та вільні місця *"
            hint="Додайте дати заїздів і керуйте кількістю вільних місць у верхній частині сторінки. Нові дати потребують погодження."
          >
            <DeparturesEditor
              tourId={tour.id}
              departures={tour.departures ?? []}
              durationDays={tour.status === 'PUBLISHED' ? tour.live_duration_days : form.duration_days}
              capacity={tour.status === 'PUBLISHED' ? tour.live_max_participants : form.max_participants}
              locked={tour.status === 'PENDING'}
              onChanged={() => refresh()}
            />
          </Card>
        </div>
      )}

      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault()
          onSubmitForm()
        }}
      >
        <fieldset disabled={locked} className="space-y-4">
          <Card title="Основне" hint="Чернетку можна зберегти незаповненою. Щоб надіслати на погодження, заповніть усі поля із зірочкою.">
            <div data-field="title">
              <Field label="Назва тура" required error={errors.title}>
                <input className="input" value={form.title} onChange={(e) => set({ title: e.target.value })} maxLength={200} aria-invalid={!!errors.title} aria-required />
              </Field>
            </div>
            <label className="flex items-start gap-2 text-sm">
              <input
                type="checkbox"
                className="mt-1"
                checked={!!form.multi_country}
                onChange={(e) => {
                  const on = e.target.checked
                  if (!on && (form.country_ids?.length ?? 0) > 1 && !window.confirm('Залишиться лише перша країна маршруту. Продовжити?')) return
                  const first = form.country_ids?.[0] ?? form.country_id
                  set({ multi_country: on, country_id: first ?? null, country_ids: first ? [first] : [] })
                }}
              />
              <span>
                <span className="font-medium">Кілька країн</span>
                <span className="block text-xs text-stone-500">Тур проходить більше ніж однією країною</span>
              </span>
            </label>
            <div className="grid gap-3 sm:grid-cols-2">
              {form.multi_country ? (
                <div data-field="country_ids" className="sm:col-span-2">
                  <Field label="Країни маршруту" required error={errors.country_ids} hint="Мінімум 2 країни. Порядок — як у маршруті; перша країна — основна. Перетягніть, щоб змінити порядок." asDiv>
                    <CountryRouteEditor
                      countries={countries}
                      ids={form.country_ids ?? []}
                      locked={locked}
                      onChange={(country_ids) => set({ country_ids, country_id: country_ids[0] ?? null })}
                    />
                  </Field>
                </div>
              ) : (
              <div data-field="country_id">
                <Field label="Країна" required error={errors.country_id}>
                  <select
                    className="input"
                    value={form.country_id ?? ''}
                    onChange={(e) => set({ country_id: e.target.value ? Number(e.target.value) : null, country_ids: e.target.value ? [Number(e.target.value)] : [], start_city_id: null })}
                    aria-invalid={!!errors.country_id}
                    aria-required
                  >
                    <option value="">Оберіть країну</option>
                    {countries.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                  </select>
                </Field>
              </div>
              )}
              <Field label="Регіон / напрямок" hint="Напр.: Карпати, Тоскана, острів Сал">
                <input className="input" value={form.destination} onChange={(e) => set({ destination: e.target.value })} maxLength={200} />
              </Field>
              <label className="flex cursor-pointer items-start gap-3 sm:col-span-2">
                <input
                  type="checkbox"
                  className="mt-1"
                  checked={sameCity}
                  onChange={(e) => {
                    setSameCity(e.target.checked)
                    setContent({ end_city: e.target.checked ? form.content.start_city : '' })
                  }}
                />
                <span>
                  <span className="font-medium">Старт і закінчення в одному місті</span>
                  <span className="block text-xs text-stone-500">Увесь тур проходить в одному місті або група повертається туди, звідки виїхала</span>
                </span>
              </label>
              <div data-field="content.start_city" className={sameCity ? 'sm:col-span-2' : undefined}>
                <Field label={sameCity ? 'Місто старту і закінчення' : 'Старт із міста'} required error={errors['content.start_city']} hint="Напр.: Львів, Краків, Пассау">
                  <input className="input" value={form.content.start_city} onChange={(e) => setContent(sameCity ? { start_city: e.target.value, end_city: e.target.value } : { start_city: e.target.value })} maxLength={120} aria-invalid={!!errors['content.start_city']} aria-required="true" />
                </Field>
              </div>
              {!sameCity && (
                <div data-field="content.end_city">
                  <Field label="Закінчення в місті" required error={errors['content.end_city']} hint="Де група завершує тур">
                    <input className="input" value={form.content.end_city} onChange={(e) => setContent({ end_city: e.target.value })} maxLength={120} aria-invalid={!!errors['content.end_city']} aria-required="true" />
                  </Field>
                </div>
              )}
              <div data-field="duration_days">
                <Field label="Тривалість, днів" required error={errors.duration_days} hint="Від 2 днів. Дата закінчення заїзду рахується автоматично.">
                  <input
                    className="input"
                    inputMode="numeric"
                    value={form.duration_days || ''}
                    onChange={(e) => set({ duration_days: Number(e.target.value.replace(/[^\d]/g, '')) || 0 })}
                    aria-invalid={!!errors.duration_days}
                    aria-required="true"
                  />
                </Field>
              </div>
              <div data-field="max_participants">
                <Field label="Учасників у групі" required error={errors.max_participants} hint="Стільки вільних місць отримує кожен новий заїзд">
                  <input
                    className="input"
                    inputMode="numeric"
                    value={form.max_participants || ''}
                    onChange={(e) => set({ max_participants: Number(e.target.value.replace(/[^\d]/g, '')) || 0 })}
                    aria-invalid={!!errors.max_participants}
                    aria-required="true"
                  />
                </Field>
              </div>
              <div data-field="price" className="grid grid-cols-[1fr_auto] gap-2">
                <Field label="Ціна за учасника" required error={errors.price}>
                  <input
                    className="input"
                    inputMode="decimal"
                    value={form.price || ''}
                    onChange={(e) => set({ price: Number(e.target.value.replace(',', '.').replace(/[^\d.]/g, '')) || 0 })}
                    aria-invalid={!!errors.price}
                    aria-required="true"
                  />
                </Field>
                <Field label="Валюта" required>
                  <select className="input" value={form.currency} onChange={(e) => set({ currency: e.target.value })}>
                    {TOUR_CURRENCIES.map((c) => (
                      <option key={c} value={c}>
                        {c}
                      </option>
                    ))}
                  </select>
                </Field>
              </div>
            </div>
            <p className="text-xs text-stone-500">
              Усі заїзди одного тура мають однакові умови, ціну і кількість учасників. Якщо щось відрізняється — створіть окремий тур.
            </p>
          </Card>

          <Card title="Вид туру" hint="Оберіть один або кілька видів — тур зʼявиться в кожній із цих добірок каталогу.">
            <div data-field="category_ids" />
            {grouped.map((g) => (
              <fieldset key={g.code} className="space-y-1.5">
                <legend className="text-sm font-medium">{g.label}</legend>
                <div className="flex flex-wrap gap-1.5">
                  {g.items.map((c) => {
                    const on = form.category_ids.includes(c.id)
                    return (
                      <button
                        key={c.id}
                        type="button"
                        aria-pressed={on}
                        disabled={locked}
                        className={`cursor-pointer select-none rounded-full border px-3 py-1.5 text-sm font-medium transition ${
                          on ? 'border-teal bg-teal text-white shadow-xs' : 'border-border bg-surface text-ink hover:border-teal/60'
                        }`}
                        onClick={() => toggleCategory(c.id)}
                      >
                        {on ? '✓ ' : ''}
                        {c.name}
                      </button>
                    )
                  })}
                </div>
              </fieldset>
            ))}
          </Card>

          <Card title="Опис і фото">
            <div data-field="content.summary">
              <Field
                label="Короткий опис"
                required
                error={errors['content.summary']}
                hint="1–2 речення для картки в каталозі (до 600 символів)"
              >
                <textarea
                  className={`input min-h-20 ${form.content.summary.length >= 600 ? 'border-red-500' : ''}`}
                  value={form.content.summary}
                  onChange={(e) => setContent({ summary: e.target.value.slice(0, 600) })}
                  maxLength={600}
                  aria-required
                />
                <span className={`mt-1 block text-right text-xs ${form.content.summary.length >= 600 ? 'font-medium text-red-600' : 'text-stone-500'}`}>
                  {form.content.summary.length} / 600
                </span>
              </Field>
            </div>
            <div data-field="content.gallery" />
            {errors['content.gallery'] && <p className="text-sm text-red-600">{errors['content.gallery']}</p>}
            <GalleryField
              label={`Фото локацій — щонайменше ${TOUR_MIN_PHOTOS} (перше — обкладинка) *`}
              value={form.content.gallery}
              onChange={(gallery) => set({ content: { ...form.content, gallery }, cover_image_url: gallery[0] ?? '' })}
              showCover
              hint="Підходять і горизонтальні, і вертикальні фото: вертикальні показуємо повністю на розмитому фоні. Для обкладинки краще горизонтальне."
              uploader={toursApi.uploadMedia}
            />
          </Card>

          <Card title="Маршрут і програма">
            <ListField label="Точки маршруту" value={form.content.route_points} onChange={(route_points) => setContent({ route_points })} placeholder="Напр.: Львів" />
            <div data-field="content.program">
              <ProgramField value={form.content.program} onChange={(program) => setContent({ program })} durationDays={form.duration_days} error={errors['content.program']} />
            </div>
          </Card>

          <Card title="Проживання, харчування і трансфер">
            <Field label="Проживання">
              <textarea className="input min-h-20" value={form.content.accommodation} onChange={(e) => setContent({ accommodation: e.target.value })} />
            </Field>
            <Field label="Харчування">
              <textarea className="input min-h-20" value={form.content.meals} onChange={(e) => setContent({ meals: e.target.value })} />
            </Field>
            <Field label="Трансфер">
              <textarea className="input min-h-20" value={form.content.transfer} onChange={(e) => setContent({ transfer: e.target.value })} />
            </Field>
          </Card>

          <Card title="Вартість">
            <div data-field="content.price_includes">
            <ListField label="Що входить у вартість *" value={form.content.price_includes} onChange={(price_includes) => setContent({ price_includes })} placeholder="Напр.: проживання у гостьовому домі" />
            {errors['content.price_includes'] && <p className="text-sm text-red-600">{errors['content.price_includes']}</p>}
            </div>
            <div data-field="content.price_excludes">
              <ListField label="Що оплачується додатково *" value={form.content.price_excludes} onChange={(price_excludes) => setContent({ price_excludes })} placeholder="Напр.: вхідні квитки, дегустації" />
              {errors['content.price_excludes'] && <p className="text-sm text-red-600">{errors['content.price_excludes']}</p>}
            </div>
            <div data-field="content.not_included">
              <ListField label="Що не входить у вартість" value={form.content.not_included} onChange={(not_included) => setContent({ not_included })} placeholder="Напр.: авіаквитки, медичне страхування, особисті витрати" />
              {errors['content.not_included'] && <p className="text-sm text-red-600">{errors['content.not_included']}</p>}
            </div>
            <div data-field="content.booking_terms">
              <Field
                label="Умови бронювання та оплати"
                required
                error={errors['content.booking_terms']}
                hint="Передоплата, строки й способи оплати, умови скасування та повернення"
              >
                <textarea className="input min-h-28" value={form.content.booking_terms} onChange={(e) => setContent({ booking_terms: e.target.value })} aria-invalid={!!errors['content.booking_terms']} aria-required="true" />
              </Field>
            </div>
            <Field label="Примітки до вартості" hint="Передоплата, знижки, доплата за одномісне розміщення">
              <textarea className="input min-h-20" value={form.content.price_notes} onChange={(e) => setContent({ price_notes: e.target.value })} />
            </Field>
          </Card>

          <Card title="Підготовка">
            <Field label="Документи">
              <textarea className="input min-h-20" value={form.content.documents} onChange={(e) => setContent({ documents: e.target.value })} />
            </Field>
            <ListField label="Що взяти з собою" value={form.content.packing_list} onChange={(packing_list) => setContent({ packing_list })} placeholder="Напр.: трекінгові черевики" />
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label="Складність / фізична підготовка">
                <input className="input" value={form.content.difficulty} onChange={(e) => setContent({ difficulty: e.target.value })} />
              </Field>
              <Field label="Вік учасників">
                <input className="input" value={form.content.age_info} onChange={(e) => setContent({ age_info: e.target.value })} placeholder="Напр.: від 12 років" />
              </Field>
            </div>
          </Card>

          <Card title="Додатково">
            <ExtraSectionsField value={form.content.extra_sections} onChange={(extra_sections) => setContent({ extra_sections })} />
          </Card>
        </fieldset>

        <div className="sticky bottom-0 z-10 -mx-1 space-y-2 rounded-2xl border border-divider bg-page/95 p-3 backdrop-blur-sm" style={{ paddingBottom: 'max(0.75rem, env(safe-area-inset-bottom))' }}>
          <div className="flex flex-wrap items-center gap-3">
            <button type="submit" className={tour ? 'btn-secondary' : 'btn-primary'} disabled={locked || save.isPending}>
              {save.isPending ? 'Зберігаємо…' : isNew ? 'Зберегти чернетку' : tour?.status === 'PUBLISHED' ? 'Зберегти зміни' : 'Зберегти чернетку'}
            </button>
            {!locked && (
              <button type="button" className="btn-primary" disabled={action.isPending || save.isPending} onClick={() => trySubmit()}>
                {action.isPending ? 'Надсилаємо…' : 'Надіслати на погодження'}
              </button>
            )}
            {dirty && !isNew && <span className="text-sm text-amber-800">Є незбережені зміни</span>}
            {save.isError && !Object.keys(errors).length && <span className="text-sm text-red-600">{formatApiError(save.error)}</span>}
            {Object.keys(errors).length > 0 && <span className="text-sm text-red-600">Перевірте виділені поля</span>}
          </div>
          <p className="text-xs text-stone-500">Чернетку можна зберегти з порожніми полями, на погодження — лише коли все заповнено.</p>
        </div>
      </form>
    </div>
  )
}

function ReviewPanel({
  tour,
  locked,
  dirty,
  hasDates,
  missing,
  pending,
  onAction,
}: {
  tour: OwnerTour
  locked: boolean
  dirty: boolean
  hasDates: boolean
  missing: TourRequirement[]
  pending: boolean
  onAction: (k: 'submit' | 'withdraw' | 'discard' | 'unpublish' | 'delete') => void
}) {
  let text = ''
  if (tour.status === 'PENDING') text = 'Тур на погодженні. Адміністратор звʼяжеться щодо умов платного розміщення і вирішить вручну. Поки тур на погодженні, редагування заблоковано.'
  else if (tour.status === 'REJECTED') text = 'Тур відхилено і лишається чернеткою. Виправте зауваження й надішліть повторно.'
  else if (tour.status === 'DRAFT') text = 'Чернетка не видна відвідувачам. Додайте хоча б один майбутній заїзд і надішліть тур на погодження.'
  else if (tour.changes_status === 'pending') text = 'Зміни на погодженні. Відвідувачі бачать попередню опубліковану версію.'
  else if (tour.changes_status === 'rejected') text = 'Зміни відхилено. Відвідувачі бачать попередню версію. Виправте й надішліть повторно або скасуйте зміни.'
  else if (tour.has_unpublished_changes || tour.draft_departures > 0)
    text = 'Є зміни або нові дати, яких ще не бачать відвідувачі. Надішліть їх на повторне погодження.'
  else if (tour.state === 'no_dates') text = 'Тур опубліковано, але майбутніх дат немає — він прихований з каталогу і показується серед чернеток. Додайте нові дати.'
  else text = 'Тур у каталозі.'

  return (
    <div className="card space-y-3">
      <p className="text-sm text-stone-700">{text}</p>
      {tour.review_note && (tour.status === 'REJECTED' || tour.changes_status === 'rejected' || tour.status === 'DRAFT') && (
        <p className="rounded-xl bg-red-50 p-3 text-sm text-red-700">Коментар адміністратора: {tour.review_note}</p>
      )}
      <div className="flex flex-wrap gap-2">
        {!locked && (
          <button type="button" className="btn-primary text-sm" disabled={pending || dirty} onClick={() => onAction('submit')}>
            {tour.status === 'PUBLISHED' ? 'Відправити зміни на модерацію' : 'Відправити на модерацію'}
          </button>
        )}
        {locked && (
          <button type="button" className="btn-secondary text-sm" disabled={pending} onClick={() => onAction('withdraw')}>
            Відкликати на доопрацювання
          </button>
        )}
        {tour.status === 'PUBLISHED' && tour.has_unpublished_changes && tour.changes_status !== 'pending' && (
          <button type="button" className="btn-secondary text-sm" disabled={pending} onClick={() => window.confirm('Скасувати всі неопубліковані зміни?') && onAction('discard')}>
            Скасувати зміни
          </button>
        )}
        <Link to={`/tour/${tour.slug || tour.id}?preview=1`} className="btn-secondary text-sm">
          Попередній перегляд
        </Link>
        {tour.status === 'PUBLISHED' && (
          <button type="button" className="btn-secondary text-sm" disabled={pending} onClick={() => window.confirm('Зняти тур з публікації? Повторна публікація — через погодження.') && onAction('unpublish')}>
            Зняти з публікації
          </button>
        )}
        {tour.status !== 'PENDING' && (
          <button type="button" className="rounded-xl border border-red-200 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50" disabled={pending} onClick={() => window.confirm(`Видалити тур «${tour.title}»?`) && onAction('delete')}>
            Видалити
          </button>
        )}
      </div>
      {!locked && (missing.length > 0 || !hasDates) && (
        <div className="rounded-xl bg-amber-50 p-3 text-sm text-amber-950">
          <p className="font-medium">Щоб надіслати на погодження, заповніть:</p>
          <ul className="mt-1 space-y-0.5">
            {missing.map((m) => (
              <li key={m.field}>
                <button
                  type="button"
                  className="text-left underline decoration-dotted hover:text-teal"
                  onClick={() => document.querySelector<HTMLElement>(`[data-field="${m.field}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'center' })}
                >
                  {m.label}
                </button>
                {' — '}
                {m.message}
              </li>
            ))}
            {!hasDates && <li>Дата заїзду — додайте майбутній заїзд у блоці «Дати заїздів»</li>}
          </ul>
        </div>
      )}
      {dirty && <p className="text-xs text-amber-800">Спершу збережіть зміни у формі.</p>}
    </div>
  )
}

function CountryRouteEditor({
  countries,
  ids,
  onChange,
  locked,
}: {
  countries: { id: number; name: string }[]
  ids: number[]
  onChange: (ids: number[]) => void
  locked?: boolean
}) {
  const [pick, setPick] = useState('')
  const [dragIndex, setDragIndex] = useState<number | null>(null)
  const byId = new Map(countries.map((c) => [c.id, c.name]))
  const unused = countries.filter((c) => !ids.includes(c.id))
  const move = (i: number, dir: -1 | 1) => {
    const j = i + dir
    if (j < 0 || j >= ids.length) return
    const next = [...ids]
    ;[next[i], next[j]] = [next[j], next[i]]
    onChange(next)
  }
  const reorder = (from: number, to: number) => {
    if (from === to || from < 0 || to < 0 || from >= ids.length || to >= ids.length) return
    const next = [...ids]
    const [moved] = next.splice(from, 1)
    next.splice(to, 0, moved)
    onChange(next)
  }
  const add = () => {
    const id = Number(pick)
    if (!id || ids.includes(id)) return
    onChange([...ids, id])
    setPick('')
  }
  return (
    <div className="space-y-2">
      {ids.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {ids.map((id, i) => (
            <li
              key={id}
              draggable={!locked}
              onDragStart={(e) => {
                setDragIndex(i)
                e.dataTransfer.effectAllowed = 'move'
              }}
              onDragOver={(e) => {
                if (dragIndex !== null && dragIndex !== i) e.preventDefault()
              }}
              onDrop={(e) => {
                e.preventDefault()
                if (dragIndex !== null) reorder(dragIndex, i)
                setDragIndex(null)
              }}
              onDragEnd={() => setDragIndex(null)}
              className={`inline-flex items-center gap-1 rounded-full border py-1 pr-1 pl-2.5 text-sm transition ${
                dragIndex === i ? 'border-teal bg-teal/10 opacity-60' : 'border-border bg-sand-50'
              } ${!locked ? 'cursor-grab active:cursor-grabbing' : ''}`}
            >
              <span className="font-medium">
                {i + 1} · {byId.get(id) ?? id}
              </span>
              <button type="button" className="h-8 w-8 rounded-full hover:bg-white sm:hidden" aria-label="Вище" disabled={locked || i === 0} onClick={() => move(i, -1)}>
                ↑
              </button>
              <button type="button" className="h-8 w-8 rounded-full hover:bg-white sm:hidden" aria-label="Нижче" disabled={locked || i === ids.length - 1} onClick={() => move(i, 1)}>
                ↓
              </button>
              <button type="button" className="h-8 w-8 rounded-full hover:bg-white" aria-label="Прибрати країну" disabled={locked} onClick={() => onChange(ids.filter((x) => x !== id))}>
                ×
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-col gap-2 sm:flex-row">
        <select className="input flex-1" value={pick} disabled={locked} onChange={(e) => setPick(e.target.value)} aria-label="Оберіть країну">
          <option value="">Оберіть країну</option>
          {unused.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
        <button type="button" className="btn-secondary shrink-0" disabled={locked || !pick} onClick={add}>
          + Додати країну
        </button>
      </div>
    </div>
  )
}
