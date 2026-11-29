import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toursApi, type SeatsMode, type TourDeparture, type TourRecurrence } from '@gaido/api-client/api/tours'
import { formatApiError } from '@gaido/api-client/api/http'
import {
  DEPARTURE_STATUS_LABELS,
  SEAT_REASON_LABELS,
  WEEKDAYS,
  departureEnd,
  formatDate,
  formatDateRange,
  previewRecurrence,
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

/** Заїзди тура: ручні дати, повторення, облік місць. */
export default function DeparturesEditor({ tourId, departures, durationDays, capacity, locked, onChanged }: Props) {
  const today = todayKyiv()
  const [showPast, setShowPast] = useState(false)
  const upcoming = departures.filter((d) => d.start_date >= today && d.status !== 'cancelled').sort((a, b) => a.start_date.localeCompare(b.start_date))
  const past = departures.filter((d) => d.start_date < today || d.status === 'cancelled')

  return (
    <div className="space-y-4">
      <AddDepartures tourId={tourId} durationDays={durationDays} locked={locked} onChanged={onChanged} />
      {upcoming.length === 0 ? (
        <p className="rounded-xl bg-amber-50 p-3 text-sm text-amber-900">
          Майбутніх заїздів немає. Без них тур не показується в каталозі й лишається серед чернеток.
        </p>
      ) : (
        <ul className="space-y-2">
          {upcoming.map((d) => (
            <DepartureItem key={d.id} tourId={tourId} d={d} capacity={capacity} onChanged={onChanged} />
          ))}
        </ul>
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

function AddDepartures({ tourId, durationDays, locked, onChanged }: { tourId: number; durationDays: number; locked: boolean; onChanged: () => void }) {
  const today = todayKyiv()
  const [mode, setMode] = useState<'once' | 'weekly' | 'monthly'>('once')
  const [start, setStart] = useState('')
  const [until, setUntil] = useState('')
  const [interval, setIntervalValue] = useState(1)
  const [weekdays, setWeekdays] = useState<number[]>([])
  const [result, setResult] = useState('')

  const recurrence: TourRecurrence = { start_date: start, frequency: mode, interval, weekdays: mode === 'weekly' ? weekdays : undefined, until: mode === 'once' ? undefined : until }
  const preview = useMemo(() => (start ? previewRecurrence(recurrence, today) : []), [start, until, mode, interval, weekdays.join(','), today]) // eslint-disable-line react-hooks/exhaustive-deps

  let clientError = ''
  if (start && start < today) clientError = 'Дата початку вже минула'
  else if (mode !== 'once' && start && (!until || until < start)) clientError = 'Вкажіть дату, до якої повторювати заїзди'
  else if (preview === null) clientError = 'Забагато заїздів за один раз (максимум 200). Зменште період'

  const add = useMutation({
    mutationFn: () => toursApi.addDepartures(tourId, mode === 'once' ? { start_dates: [start] } : { recurrence }),
    onSuccess: (res) => {
      setResult(
        `Додано заїздів: ${res.created.length}` +
          (res.skipped.length ? `, пропущено (дата вже є): ${res.skipped.length}` : '') +
          '. Нові дати стануть видимими після погодження — натисніть «Надіслати на погодження».',
      )
      setStart('')
      setUntil('')
      onChanged()
    },
  })

  return (
    <form
      className="space-y-3 rounded-2xl border border-border p-4"
      onSubmit={(e) => {
        e.preventDefault()
        setResult('')
        if (!start || clientError) return
        add.mutate()
      }}
    >
      <p className="font-medium">Додати заїзди</p>
      <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Спосіб додавання">
        {(
          [
            ['once', 'Одна дата'],
            ['weekly', 'Щотижня'],
            ['monthly', 'Щомісяця'],
          ] as const
        ).map(([v, l]) => (
          <button key={v} type="button" role="radio" aria-checked={mode === v} className={mode === v ? 'btn-primary text-sm' : 'btn-secondary text-sm'} onClick={() => setMode(v)}>
            {l}
          </button>
        ))}
      </div>
      <div className="flex flex-wrap items-end gap-3">
        <label className="text-sm">
          <span className="mb-1 block">{mode === 'once' ? 'Дата початку' : 'Перший заїзд'}</span>
          <input className="input" type="date" min={today} value={start} onChange={(e) => setStart(e.target.value)} required />
        </label>
        {start && <p className="pb-3 text-sm text-stone-500">Закінчення: {formatDate(departureEnd(start, durationDays), { day: 'numeric', month: 'long', year: 'numeric' })}</p>}
        {mode !== 'once' && (
          <>
            <label className="text-sm">
              <span className="mb-1 block">Повторювати до</span>
              <input className="input" type="date" min={start || today} value={until} onChange={(e) => setUntil(e.target.value)} required />
            </label>
            <label className="text-sm">
              <span className="mb-1 block">Кожні</span>
              <select className="input" value={interval} onChange={(e) => setIntervalValue(Number(e.target.value))}>
                {[1, 2, 3, 4, 6].map((n) => (
                  <option key={n} value={n}>
                    {n} {mode === 'weekly' ? (n === 1 ? 'тиждень' : n < 5 ? 'тижні' : 'тижнів') : n === 1 ? 'місяць' : n < 5 ? 'місяці' : 'місяців'}
                  </option>
                ))}
              </select>
            </label>
          </>
        )}
      </div>
      {mode === 'weekly' && (
        <div className="flex flex-wrap items-center gap-1.5 text-sm">
          <span className="mr-1 text-stone-500">Дні тижня:</span>
          {WEEKDAYS.map((w) => {
            const on = weekdays.includes(w.value)
            return (
              <button
                key={w.value}
                type="button"
                aria-pressed={on}
                className={`h-9 w-11 rounded-lg border text-sm ${on ? 'border-teal bg-teal text-white' : 'border-border'}`}
                onClick={() => setWeekdays(on ? weekdays.filter((x) => x !== w.value) : [...weekdays, w.value])}
              >
                {w.short}
              </button>
            )
          })}
          <span className="text-xs text-stone-500">(не обрано — день першого заїзду)</span>
        </div>
      )}
      {start && mode !== 'once' && preview && preview.length > 0 && (
        <p className="text-sm text-stone-600">
          Буде створено заїздів: <span className="font-medium">{preview.length}</span> — {preview.slice(0, 6).map((d) => formatDate(d, { day: 'numeric', month: 'short' })).join(', ')}
          {preview.length > 6 ? '…' : ''}
        </p>
      )}
      {clientError && <p className="text-sm text-red-600">{clientError}</p>}
      {add.isError && <p className="text-sm text-red-600">{formatApiError(add.error)}</p>}
      {result && <p className="text-sm text-teal">{result}</p>}
      <button type="submit" className="btn-secondary text-sm" disabled={locked || add.isPending || !start || !!clientError}>
        {add.isPending ? 'Додаємо…' : 'Додати'}
      </button>
      {locked && <p className="text-xs text-stone-500">Тур на погодженні — нові дати можна додати після рішення або відкликання.</p>}
    </form>
  )
}

function DepartureItem({ tourId, d, capacity, onChanged }: { tourId: number; d: TourDeparture; capacity: number; onChanged: () => void }) {
  const qc = useQueryClient()
  const [open, setOpen] = useState(false)
  const [value, setValue] = useState(String(d.seats_available))
  const [mode, setMode] = useState<SeatsMode>('set')
  const [note, setNote] = useState('')
  const [logOpen, setLogOpen] = useState(false)

  const adjust = useMutation({
    mutationFn: (body: { mode: SeatsMode; value?: number; note?: string }) => toursApi.adjustSeats(tourId, d.id, body),
    onSuccess: (dep) => {
      setValue(String(dep.seats_available))
      setNote('')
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
            <span className={full ? 'font-medium text-red-600' : ''}>{full ? 'заповнено' : `вільних місць: ${d.seats_available} з ${capacity}`}</span>
            {d.booked_count ? ` · підтверджено учасників: ${d.booked_count}` : ''}
            {d.seats_manual_at ? ' · є ручне коригування' : ''}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          {(d.open_inquiries ?? 0) > 0 && (
            <Link to={`/account/tours/inquiries?departure_id=${d.id}`} className="btn-secondary px-3 py-1.5 text-sm">
              Заявки ({d.open_inquiries})
            </Link>
          )}
          <button type="button" className="btn-secondary px-3 py-1.5 text-sm" onClick={() => setOpen((v) => !v)} aria-expanded={open}>
            Місця
          </button>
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
        </div>
      </div>
      {remove.isError && <p className="mt-2 text-sm text-red-600">{formatApiError(remove.error)}</p>}
      {open && (
        <div className="mt-3 space-y-3 border-t border-divider pt-3 text-sm">
          <p className="text-xs text-stone-500">
            Підтвердження заявки автоматично зменшує кількість вільних місць, скасування підтвердженої — повертає. Ручне значення вважається
            актуальним, наступні підтвердження та скасування змінюють уже його.
          </p>
          <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Дія з місцями">
            {(
              [
                ['set', 'Встановити кількість'],
                ['offline', 'Записали поза сайтом'],
                ['return', 'Відмова поза сайтом'],
              ] as const
            ).map(([m, l]) => (
              <button key={m} type="button" role="radio" aria-checked={mode === m} className={mode === m ? 'btn-primary text-sm' : 'btn-secondary text-sm'} onClick={() => { setMode(m); setValue(m === 'set' ? String(d.seats_available) : '1') }}>
                {l}
              </button>
            ))}
          </div>
          <form
            className="flex flex-wrap items-end gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              adjust.mutate({ mode, value: n, note })
            }}
          >
            <label>
              <span className="mb-1 block text-stone-500">{mode === 'set' ? `Вільних місць (0–${capacity})` : 'Скільки учасників'}</span>
              <input className="input w-24" inputMode="numeric" value={value} onChange={(e) => setValue(e.target.value.replace(/[^\d]/g, ''))} />
            </label>
            <label className="min-w-48 flex-1">
              <span className="mb-1 block text-stone-500">Коментар (необовʼязково)</span>
              <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={500} placeholder="Напр.: бронь телефоном, Олена" />
            </label>
            <button
              type="submit"
              className="btn-secondary text-sm"
              disabled={adjust.isPending || value === '' || (mode === 'set' ? n > capacity : n < 1 || (mode === 'offline' && n > d.seats_available))}
            >
              Застосувати
            </button>
            {!full && (
              <button type="button" className="btn-secondary text-sm" disabled={adjust.isPending} onClick={() => adjust.mutate({ mode: 'full', note })}>
                Позначити заповненим
              </button>
            )}
          </form>
          {mode === 'offline' && n > d.seats_available && <p className="text-red-600">Вільних місць лише {d.seats_available}.</p>}
          {adjust.isError && <p className="text-red-600">{formatApiError(adjust.error)}</p>}
          <button type="button" className="text-stone-600 underline" onClick={() => setLogOpen((v) => !v)}>
            {logOpen ? 'Сховати' : 'Показати'} історію змін місць
          </button>
          {logOpen && (
            <ul className="space-y-1 text-xs text-stone-600">
              {(log.data?.items ?? []).length === 0 && <li>Змін ще не було.</li>}
              {(log.data?.items ?? []).map((e) => (
                <li key={e.id}>
                  {new Date(e.created_at).toLocaleString('uk-UA')} · {SEAT_REASON_LABELS[e.reason] ?? e.reason} · {e.delta > 0 ? `+${e.delta}` : e.delta} → {e.seats_after}
                  {e.note ? ` · ${e.note}` : ''}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </li>
  )
}
