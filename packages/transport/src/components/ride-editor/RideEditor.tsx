import { useMemo, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { CarrierAccount } from '@gaido/api-client/api/types/carrier'
import type { MyTransportListing } from '@gaido/api-client/api/types/transport'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { allowedPairs, formFromRide, moderatedContent, rideErrors, type RideError, toInput } from '../../lib/rideEditor'
import { rideStatus } from '../../lib/rideStatus'
import { kyivToday } from '../../lib/tripFormat'
import BookingsConfirm, { bookingsConfirm } from '../BookingsConfirm'
import { errorId } from './fields'
import FaresTab from './FaresTab'
import PreviewTab from './PreviewTab'
import RouteTab from './RouteTab'

const TABS = [
  { id: 'route', name: 'Маршрут' },
  { id: 'fares', name: 'Тарифи за ділянками' },
  { id: 'preview', name: 'Перегляд' },
] as const

type TabId = (typeof TABS)[number]['id']

const ACTIONS = {
  unpublish: { name: 'Зняти з публікації', ask: 'Рейс зникне з пошуку і стане чернеткою. Наявні бронювання залишаться чинними.', done: 'Рейс знято з публікації.' },
  cancel: { name: 'Скасувати рейс', ask: 'Усі виїзди рейсу зникнуть із пошуку.', done: 'Рейс скасовано.' },
  remove: { name: 'Видалити', ask: 'Рейс буде видалено назавжди разом з історією його бронювань.', done: 'Рейс видалено.' },
}

type Action = keyof typeof ACTIONS

/** initial без id — новий рейс. Після збереження батьківський компонент монтує редактор заново. */
export default function RideEditor({ initial, account }: { initial?: MyTransportListing; account?: CarrierAccount }) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [params, setParams] = useSearchParams()
  const tab = TABS.find((t) => t.id === params.get('tab'))?.id ?? 'route'
  const [saved] = useState(() => formFromRide(initial))
  const [form, setForm] = useState(saved)
  const [checked, setChecked] = useState(false)
  const [serverErrors, setServerErrors] = useState<RideError[]>([])
  const [asking, setAsking] = useState<Action | null>(null)
  const today = kyivToday()

  const published = initial?.status === 'published'
  const vehicles = account?.vehicles ?? []
  const localErrors = rideErrors(form, account, published, today)
  const errors = localErrors.length ? localErrors : serverErrors
  const shown = checked || serverErrors.length ? Object.fromEntries([...errors].reverse().map((e) => [e.field, e.message])) : {}
  const savedPairs = useMemo(() => (initial ? new Set(allowedPairs(saved.stops).map((p) => p.key)) : undefined), [initial, saved])
  const remoderate = published && moderatedContent(form) !== moderatedContent(saved)
  const unsaved = form.stops.some((s) => !s.city_id && (s.place || s.time))

  const update: Parameters<typeof RouteTab>[0]['update'] = (change) => {
    setServerErrors([])
    if (confirmSave) save.reset()
    setForm(change)
  }
  const setTab = (id: TabId) => setParams((p) => { p.set('tab', id); return p }, { replace: true })
  const refresh = () => qc.invalidateQueries({ queryKey: ['my-transport-rides'] })

  const save = useMutation({
    mutationFn: async ({ status, confirm }: { status: 'draft' | 'pending'; confirm?: boolean }) => {
      const body = { ...toInput(form, status, vehicles.find((v) => v.id === form.vehicleId), initial), confirm_bookings: confirm }
      if (initial) return { ...(await transportApi.update(initial.id, body)), id: initial.id }
      return transportApi.create(body)
    },
    onSuccess: async (res, { status: sent }) => {
      await refresh()
      notify(
        sent === 'draft' ? 'Чернетку збережено.' : res.status === 'pending' ? 'Рейс надіслано на модерацію.' : published ? 'Зміни збережено.' : 'Рейс опубліковано.',
      )
      if (sent === 'pending') navigate('/account/rides')
      else if (!initial) navigate(`/account/rides/${res.id}/edit?tab=${tab}`, { replace: true })
    },
    onError: (e) => {
      const fields = e instanceof ApiClientError ? (e.details as { fields?: RideError[] } | undefined)?.fields : undefined
      setServerErrors(fields ?? [])
      if (fields?.length) setTab('preview')
    },
  })
  const action = useMutation({
    mutationFn: ({ kind, confirm }: { kind: Action; confirm?: boolean }): Promise<unknown> =>
      kind === 'cancel' ? transportApi.cancel(initial!.id, confirm) : transportApi[kind](initial!.id),
    onSuccess: async (_, { kind: a }) => {
      await refresh()
      notify(ACTIONS[a].done)
      navigate('/account/rides')
    },
  })

  const confirmSave = bookingsConfirm(save.error)
  const confirmAction = bookingsConfirm(action.error)

  const submit = () => {
    setChecked(true)
    if (localErrors.length) setTab('preview')
    else save.mutate({ status: 'pending' })
  }
  const fix = ({ field }: RideError) => {
    if (field === 'contacts') {
      navigate('/account/carrier')
      return
    }
    setChecked(true)
    setTab(field.startsWith('fares') ? 'fares' : 'route')
    // Поле зʼявиться після перемикання вкладки.
    window.setTimeout(() => {
      const message = document.getElementById(errorId(field))
      const input = document.querySelector<HTMLElement>(`[aria-describedby="${errorId(field)}"]`)
      input?.focus({ preventScroll: true })
      ;(input ?? message)?.scrollIntoView({ block: 'center' })
    }, 50)
  }
  const onTabKey = (e: React.KeyboardEvent) => {
    const shift = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
    if (!shift) return
    const next = TABS[(TABS.findIndex((t) => t.id === tab) + shift + TABS.length) % TABS.length].id
    setTab(next)
    document.getElementById(`ride-tab-${next}`)?.focus()
  }

  const status = initial && rideStatus(initial)
  const failure = save.error ?? action.error
  const actions: Action[] = !initial
    ? []
    : [...(published || initial.status === 'pending' ? ['unpublish' as const] : []), ...(initial.status === 'cancelled' ? [] : ['cancel' as const]), 'remove']
  const busy = save.isPending || action.isPending

  return (
    <div className="card space-y-6 p-4 sm:p-6">
      <div className="flex flex-wrap items-center gap-4">
        <h1 className="text-lg font-bold text-ink sm:text-2xl">{initial ? 'Редагування рейсу' : 'Новий рейс'}</h1>
        <span className={`rounded-lg px-4 py-1.5 text-sm font-semibold ${status?.className ?? 'bg-teal/15'}`}>{status?.name ?? 'Чернетка'}</span>
      </div>
      {initial?.status === 'needs_changes' && (
        <div className="rounded-xl bg-red-50 p-4 text-sm text-red-800">
          <p className="font-semibold">Модератор просить внести зміни</p>
          {initial.reject_reason && <p className="whitespace-pre-line [overflow-wrap:anywhere]">{initial.reject_reason}</p>}
        </div>
      )}

      <div role="tablist" aria-label="Розділи редактора" className="flex flex-col gap-1 border-b border-teal-deep sm:flex-row sm:gap-2" onKeyDown={onTabKey}>
        {TABS.map((t) => (
          <button
            key={t.id}
            id={`ride-tab-${t.id}`}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            aria-controls="ride-tabpanel"
            tabIndex={tab === t.id ? 0 : -1}
            className={`min-h-12 rounded-xl px-5 text-left font-medium sm:rounded-b-none sm:text-center ${tab === t.id ? 'bg-teal-deep text-white' : 'bg-sand-100 text-ink hover:bg-border/50'}`}
            onClick={() => setTab(t.id)}
          >
            {t.name}
          </button>
        ))}
      </div>

      <div role="tabpanel" id="ride-tabpanel" aria-labelledby={`ride-tab-${tab}`}>
        {tab === 'route' && <RouteTab form={form} vehicles={vehicles} createdDates={saved.dates} today={today} errors={shown} update={update} />}
        {tab === 'fares' && <FaresTab form={form} savedPairs={savedPairs} errors={shown} update={update} />}
        {tab === 'preview' && <PreviewTab form={form} account={account} today={today} errors={errors} onFix={fix} />}
      </div>

      {remoderate && (
        <p role="status" className="rounded-xl bg-amber-50 p-4 text-sm text-amber-900">
          Ви змінили міста або текст. Після збереження рейс піде на модерацію і до її завершення не показуватиметься в пошуку. Бронювання залишаться.
        </p>
      )}
      {unsaved && <p className="text-sm text-amber-800">Зупинки без міста не зберігаються.</p>}
      {failure && !confirmSave && !confirmAction && <p role="alert" className="text-sm text-red-700">{formatApiError(failure)}</p>}
      {confirmSave && (
        <BookingsConfirm
          details={confirmSave}
          busy={busy}
          onConfirm={() => save.mutate({ status: save.variables!.status, confirm: true })}
          onBack={() => save.reset()}
        />
      )}

      <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:justify-end">
        <Link to="/account/rides" className="btn-ghost min-h-12 sm:mr-auto">До списку рейсів</Link>
        {!published && (
          <button type="button" className="btn-secondary min-h-12 border-teal-deep px-6 text-teal-deep" disabled={busy} onClick={() => save.mutate({ status: 'draft' })}>
            {initial?.status === 'pending' ? 'Повернути в чернетку' : 'Зберегти чернетку'}
          </button>
        )}
        <button
          type="button"
          className="min-h-12 rounded-xl bg-teal-deep px-6 font-medium text-white transition hover:brightness-90 disabled:opacity-50"
          disabled={busy}
          onClick={submit}
        >
          {published && !remoderate ? 'Зберегти зміни' : 'Надіслати на модерацію'}
        </button>
      </div>

      {actions.length > 0 && (
        <div className="space-y-3 border-t border-border pt-4 text-sm">
          <div className="flex flex-wrap gap-x-5">
            {actions.map((a) => (
              <button key={a} type="button" className={`min-h-11 hover:underline ${a === 'unpublish' ? 'text-ink' : 'text-red-700'}`} onClick={() => { action.reset(); setAsking(a) }}>
                {ACTIONS[a].name}
              </button>
            ))}
          </div>
          {confirmAction && (
            <BookingsConfirm
              details={confirmAction}
              busy={busy}
              onConfirm={() => action.mutate({ kind: action.variables!.kind, confirm: true })}
              onBack={() => { action.reset(); setAsking(null) }}
            />
          )}
          {asking && !confirmAction && (
            <div role="group" aria-label={ACTIONS[asking].name} className="space-y-3 rounded-xl bg-sand-100 p-4">
              <p>{ACTIONS[asking].ask} {asking !== 'remove' && 'Незбережені зміни буде втрачено.'}</p>
              <div className="flex flex-wrap gap-2">
                <button type="button" className={`btn-primary min-h-11 ${asking === 'unpublish' ? '' : 'btn-danger'}`} disabled={busy} onClick={() => action.mutate({ kind: asking })}>{ACTIONS[asking].name}</button>
                <button type="button" className="btn-secondary min-h-11" onClick={() => setAsking(null)}>Не змінювати</button>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
