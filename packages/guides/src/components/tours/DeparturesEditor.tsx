import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toursApi, type SeatsMode, type TourDeparture } from '@gaido/api-client/api/tours'
import { formatApiError } from '@gaido/api-client/api/http'
import {
  DEPARTURE_STATUS_LABELS,
  SEAT_REASON_LABELS,
  departureEnd,
  formatDate,
  formatDateRange,
  todayKyiv,
} from '../../lib/tours'

type Props = {
  tourId: number
  departures: TourDeparture[]
  durationDays: number
  capacity: number
  locked: boolean
  onChanged: () => void
}

/** Заїзди тура: ручне додавання дат та зручний облік вільних місць. */
export default function DeparturesEditor({ tourId, departures, durationDays, capacity, locked, onChanged }: Props) {
  const today = todayKyiv()
  const [showPast, setShowPast] = useState(false)
  const upcoming = departures
    .filter((d) => d.start_date >= today && d.status !== 'cancelled')
    .sort((a, b) => a.start_date.localeCompare(b.start_date))
  const past = departures.filter((d) => d.start_date < today || d.status === 'cancelled')

  return (
    <div className="space-y-4">
      <AddDepartures tourId={tourId} durationDays={durationDays} locked={locked} onChanged={onChanged} />
      {upcoming.length === 0 ? (
        <p className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">
          Обовʼязково додайте хоча б одну майбутню дату заїзду — без неї тур не можна відправити на модерацію та показати в каталозі.
        </p>
      ) : (
        <div className="space-y-2">
          <p className="text-sm font-medium text-ink">Додані заїзди ({upcoming.length})</p>
          <ul className="space-y-2">
            {upcoming.map((d) => (
              <DepartureItem key={d.id} tourId={tourId} d={d} capacity={capacity} locked={locked} onChanged={onChanged} />
            ))}
          </ul>
        </div>
      )}
      {past.length > 0 && (
        <div>
          <button type="button" className="text-sm text-stone-600 underline" onClick={() => setShowPast((v) => !v)}>
            {showPast ? 'Сховати' : 'Показати'} минулі та скасовані ({past.length})
          </button>
          {showPast && (
            <ul className="mt-2 space-y-1 text-sm text-stone-500">
              {past.map((d) => (
                <li key={d.id}>
                  {formatDateRange(d.start_date, d.end_date)} · {d.status === 'cancelled' ? 'скасовано' : 'минув (прихований від відвідувачів)'}
                  {d.booked_count ? ` · учасників: ${d.booked_count}` : ''}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}

function AddDepartures({
  tourId,
  durationDays,
  locked,
  onChanged,
}: {
  tourId: number
  durationDays: number
  locked: boolean
  onChanged: () => void
}) {
  const today = todayKyiv()
  const [start, setStart] = useState('')
  const [result, setResult] = useState('')

  let clientError = ''
  if (start && start < today) clientError = 'Дата початку вже минула'

  const add = useMutation({
    mutationFn: () => toursApi.addDepartures(tourId, { start_dates: [start] }),
    onSuccess: (res) => {
      if (res.created.length > 0) {
        const addedLabel = formatDate(res.created[0], { day: 'numeric', month: 'long', year: 'numeric' })
        setResult(`Дату ${addedLabel} збережено! Додайте ще дату або збережіть тур і надішліть на модерацію.`)
      } else if (res.skipped.length > 0) {
        setResult('Така дата заїзду вже є у списку.')
      }
      setStart('')
      onChanged()
    },
  })

  return (
    <form
      className="space-y-3 rounded-2xl border border-border bg-sand-50/40 p-4"
      onSubmit={(e) => {
        e.preventDefault()
        setResult('')
        if (!start || clientError) return
        add.mutate()
      }}
    >
      <div>
        <p className="font-medium text-ink">
          Додати дату заїзду <span className="text-red-600">*</span>
        </p>
        <p className="mt-0.5 text-xs text-stone-500">
          Оберіть дату початку в календарі та натисніть «Зберегти дату». Додайте ще дату або збережіть поточну.
        </p>
      </div>

      <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <label className="text-sm">
          <span className="mb-1 block font-medium">
            Дата початку <span className="text-red-600">*</span>
          </span>
          <input
            className="input"
            type="date"
            min={today}
            value={start}
            disabled={locked}
            onChange={(e) => {
              setStart(e.target.value)
              setResult('')
            }}
            required
          />
        </label>
        <button
          type="submit"
          className="btn-primary text-sm"
          disabled={locked || add.isPending || !start || !!clientError}
        >
          {add.isPending ? 'Зберігаємо…' : 'Зберегти дату'}
        </button>
      </div>

      {start && !clientError && (
        <p className="text-sm text-stone-600">
          Період заїзду: <span className="font-medium">{formatDateRange(start, departureEnd(start, durationDays))}</span>
        </p>
      )}
      {clientError && <p className="text-sm text-red-600">{clientError}</p>}
      {add.isError && <p className="text-sm text-red-600">{formatApiError(add.error)}</p>}
      {result && (
        <p className="rounded-xl border border-teal/30 bg-teal/10 px-3 py-2 text-sm font-medium text-teal" role="status">
          ✓ {result}
        </p>
      )}
      {locked && <p className="text-xs text-stone-500">Тур на погодженні — нові дати можна додати після рішення або відкликання.</p>}
    </form>
  )
}

function DepartureItem({
  tourId,
  d,
  capacity,
  locked,
  onChanged,
}: {
  tourId: number
  d: TourDeparture
  capacity: number
  locked: boolean
  onChanged: () => void
}) {
  const qc = useQueryClient()
  const [open, setOpen] = useState(false)
  const [value, setValue] = useState(String(d.seats_available))
  const [mode, setMode] = useState<SeatsMode>('set')
  const [logOpen, setLogOpen] = useState(false)

  const adjust = useMutation({
    mutationFn: (body: { mode: SeatsMode; value?: number }) => toursApi.adjustSeats(tourId, d.id, body),
    onSuccess: (dep) => {
      setValue(String(dep.seats_available))
      void qc.invalidateQueries({ queryKey: ['tour-seat-log', d.id] })
      onChanged()
    },
  })
  const remove = useMutation({ mutationFn: () => toursApi.removeDeparture(tourId, d.id), onSuccess: onChanged })
  const log = useQuery({ queryKey: ['tour-seat-log', d.id], queryFn: () => toursApi.seatLog(tourId, d.id), enabled: logOpen })

  const n = Number(value)
  const full = d.seats_available <= 0
  const approved = d.status === 'approved'

  return (
    <li className="rounded-xl border border-border bg-white p-3">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <p className="font-medium">{formatDateRange(d.start_date, d.end_date)}</p>
          <p className="text-xs text-stone-500">
            {DEPARTURE_STATUS_LABELS[d.status ?? 'draft']}
            {' · '}
            <span className={full ? 'font-medium text-red-600' : 'font-medium text-ink'}>
              {full ? 'заповнено (0 місць)' : `вільних місць: ${d.seats_available} з ${capacity}`}
            </span>
            {d.booked_count ? ` · підтверджено учасників: ${d.booked_count}` : ''}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          {(d.open_inquiries ?? 0) > 0 && (
            <Link to={`/account/tours/inquiries?departure_id=${d.id}`} className="btn-secondary px-3 py-1.5 text-sm">
              Заявки ({d.open_inquiries})
            </Link>
          )}
          <button type="button" className="btn-secondary px-3 py-1.5 text-sm" onClick={() => setOpen((v) => !v)} aria-expanded={open}>
            Вільні місця
          </button>
          {!locked && (
            <button
              type="button"
              className="rounded-xl border border-red-200 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50"
              disabled={remove.isPending}
              onClick={() => {
                const msg = approved ? 'Скасувати цей заїзд? Він зникне зі сторінки тура.' : 'Видалити цей заїзд?'
                if (window.confirm(msg)) remove.mutate()
              }}
            >
              {approved ? 'Скасувати' : 'Видалити'}
            </button>
          )}
        </div>
      </div>
      {remove.isError && <p className="mt-2 text-sm text-red-600">{formatApiError(remove.error)}</p>}
      {open && (
        <div className="mt-3 space-y-3 border-t border-divider pt-3 text-sm">
          <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Дія з місцями">
            {(
              [
                ['set', 'Встановити кількість'],
                ['offline', 'Записали поза сайтом (−)'],
                ['return', 'Відмова поза сайтом (+)'],
              ] as const
            ).map(([m, l]) => (
              <button
                key={m}
                type="button"
                role="radio"
                aria-checked={mode === m}
                className={mode === m ? 'btn-primary text-sm' : 'btn-secondary text-sm'}
                onClick={() => {
                  setMode(m)
                  setValue(m === 'set' ? String(d.seats_available) : '1')
                }}
              >
                {l}
              </button>
            ))}
          </div>
          <form
            className="flex flex-wrap items-end gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              adjust.mutate({ mode, value: n })
            }}
          >
            <label>
              <span className="mb-1 block text-stone-500">{mode === 'set' ? `Вільних місць (0–${capacity})` : 'Скільки учасників'}</span>
              <input className="input w-28" inputMode="numeric" value={value} onChange={(e) => setValue(e.target.value.replace(/[^\d]/g, ''))} />
            </label>
            <button
              type="submit"
              className="btn-primary text-sm"
              disabled={adjust.isPending || value === '' || (mode === 'set' ? n > capacity : n < 1 || (mode === 'offline' && n > d.seats_available))}
            >
              Оновити
            </button>
            {!full && (
              <button type="button" className="btn-secondary text-sm" disabled={adjust.isPending} onClick={() => adjust.mutate({ mode: 'full' })}>
                Позначити заповненим
              </button>
            )}
          </form>
          {mode === 'offline' && n > d.seats_available && <p className="text-red-600">Вільних місць лише {d.seats_available}.</p>}
          {adjust.isError && <p className="text-red-600">{formatApiError(adjust.error)}</p>}
          <button type="button" className="text-xs text-stone-600 underline" onClick={() => setLogOpen((v) => !v)}>
            {logOpen ? 'Сховати' : 'Показати'} історію змін місць
          </button>
          {logOpen && (
            <ul className="space-y-1 text-xs text-stone-600">
              {(log.data?.items ?? []).length === 0 && <li>Змін ще не було.</li>}
              {(log.data?.items ?? []).map((e) => (
                <li key={e.id}>
                  {new Date(e.created_at).toLocaleString('uk-UA')} · {SEAT_REASON_LABELS[e.reason] ?? e.reason} · {e.delta > 0 ? `+${e.delta}` : e.delta} → {e.seats_after}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </li>
  )
}
