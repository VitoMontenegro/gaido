import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { CarrierAccount } from '@gaido/api-client/api/types/carrier'
import type { MyTransportListing, TransportDepartureDetails, TransportDepartureScope } from '@gaido/api-client/api/types/transport'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { formFromDeparture, moderatedContent, rideErrors, type RideError, type RideForm, toDepartureInput } from '../../lib/rideEditor'
import { formatDay } from '../../lib/tripFormat'
import BookingsConfirm, { bookingsConfirm } from '../BookingsConfirm'
import ScopeChoice, { affectedBy } from '../ScopeChoice'
import FaresTab from './FaresTab'
import StopRow, { StopsHeader } from './StopRow'
import TermsFields from './TermsFields'

type Props = {
  ride: MyTransportListing
  departure: TransportDepartureDetails
  departures: TransportDepartureDetails[]
  account?: CarrierAccount
}

/** Зміна окремого виїзду або його й наступних. Міста та порядок зупинок змінюють у рейсі. */
export default function DepartureEditor({ ride, departure, departures, account }: Props) {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [saved] = useState(() => formFromDeparture(ride, departure))
  const [form, setForm] = useState(saved)
  const [scope, setScope] = useState<TransportDepartureScope>('this')
  const [checked, setChecked] = useState(false)
  const [serverErrors, setServerErrors] = useState<RideError[]>([])
  const back = `/account/rides/${ride.id}/dates`

  const save = useMutation({
    mutationFn: (confirm: boolean) => transportApi.updateDeparture(ride.id, departure.id, toDepartureInput(form, scope, confirm)),
    onSuccess: async (res) => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['my-transport-rides'] }),
        qc.invalidateQueries({ queryKey: ['transport-departures', ride.id] }),
      ])
      notify(res.status === 'pending' && ride.status === 'published' ? 'Зміни збережено, рейс надіслано на модерацію.' : 'Зміни збережено.')
      navigate(back)
    },
    onError: (e) => {
      const fields = e instanceof ApiClientError ? (e.details as { fields?: RideError[] } | undefined)?.fields : undefined
      setServerErrors(fields ?? [])
    },
  })
  const update = (change: (form: RideForm) => RideForm) => {
    setServerErrors([])
    save.reset()
    setForm(change)
  }

  const localErrors = rideErrors(form, account, true, departure.depart_on)
  const errors = checked && localErrors.length ? localErrors : serverErrors
  const shown = Object.fromEntries([...errors].reverse().map((e) => [e.field, e.message]))
  const confirm = bookingsConfirm(save.error)
  const overwritten = scope === 'following' ? affectedBy(departure, departures, scope).filter((d) => d.customized && d.id !== departure.id) : []
  const remoderate = ride.status === 'published' && moderatedContent(form) !== moderatedContent(saved)

  return (
    <div className="card space-y-6 p-4 sm:p-6">
      <div className="space-y-1">
        <h1 className="text-lg font-bold text-ink sm:text-2xl">Виїзд {formatDay(departure.depart_on)}</h1>
        <p className="text-sm text-muted">Міста та їхній порядок змінюються для всього рейсу в його редакторі.</p>
      </div>
      <ScopeChoice departure={departure} all={departures} scope={scope} onChange={(s) => { save.reset(); setScope(s) }} />
      {scope === 'following' && (
        <p className="text-sm text-muted">Нові дати рейсу також отримають ці умови. Раніші виїзди не зміняться.</p>
      )}
      {overwritten.length > 0 && (
        <p role="status" className="rounded-xl bg-amber-50 p-4 text-sm text-amber-900">
          Окремі умови цих виїздів буде замінено: {overwritten.map((d) => formatDay(d.depart_on)).join(', ')}.
        </p>
      )}
      <TermsFields form={form} vehicles={account?.vehicles ?? []} errors={shown} update={update} />
      <section className="space-y-3">
        <h2 className="text-lg font-semibold">Зупинки</h2>
        <StopsHeader />
        <ol className="space-y-3">
          {form.stops.map((stop, i) => (
            <StopRow
              key={stop.uid}
              stop={stop}
              index={i}
              count={form.stops.length}
              base={departure.depart_on}
              errors={shown}
              onChange={(patch) => update((f) => ({ ...f, stops: f.stops.map((s) => (s.uid === stop.uid ? { ...s, ...patch } : s)) }))}
            />
          ))}
        </ol>
      </section>
      <section className="space-y-3">
        <h2 className="text-lg font-semibold">Тарифи за ділянками</h2>
        <FaresTab form={form} errors={shown} update={update} />
        <p className="text-sm text-muted">Ціна в наявних бронюваннях не зміниться.</p>
      </section>

      {remoderate && (
        <p role="status" className="rounded-xl bg-amber-50 p-4 text-sm text-amber-900">
          Ви змінили текст або місце. Після збереження весь рейс піде на модерацію і до її завершення не показуватиметься в пошуку. Бронювання залишаться.
        </p>
      )}
      {errors.length > 0 && (
        <div role="alert" className="text-sm text-red-700">
          <p className="font-medium">Перед збереженням виправте:</p>
          <ul className="list-disc pl-5">
            {errors.map((e) => <li key={e.field + e.message}>{/^stops\.\d/.test(e.field) && `Зупинка ${e.field.split('.')[1]}: `}{e.message}</li>)}
          </ul>
        </div>
      )}
      {save.isError && !confirm && !serverErrors.length && <p role="alert" className="text-sm text-red-700">{formatApiError(save.error)}</p>}
      {confirm && <BookingsConfirm details={confirm} busy={save.isPending} onConfirm={() => save.mutate(true)} onBack={() => save.reset()} />}

      <div className="flex flex-col gap-3 sm:flex-row sm:justify-end">
        <Link to={back} className="btn-ghost min-h-12 sm:mr-auto">До дат рейсу</Link>
        <button
          type="button"
          className="min-h-12 rounded-xl bg-teal-deep px-6 font-medium text-white transition hover:brightness-90 disabled:opacity-50"
          disabled={save.isPending}
          onClick={() => {
            setChecked(true)
            if (!localErrors.length) save.mutate(false)
          }}
        >
          Зберегти зміни
        </button>
      </div>
    </div>
  )
}
