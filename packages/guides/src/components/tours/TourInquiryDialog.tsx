import { useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { toursApi, type TourDeparture } from '@gaido/api-client/api/tours'
import { formatApiError } from '@gaido/api-client/api/http'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { formatDateRange } from '../../lib/tours'

type Draft = { departure_id: number; party_size: number; phone: string; telegram: string; notes: string }
type FieldErrors = { departure?: string; partySize?: string; contact?: string }

const draftKey = (tourId: number) => `tour-inquiry-draft:${tourId}`

function loadDraft(tourId: number): Draft | null {
  try {
    const raw = window.localStorage.getItem(draftKey(tourId))
    return raw ? (JSON.parse(raw) as Draft) : null
  } catch {
    return null
  }
}

function saveDraft(tourId: number, d: Draft) {
  try {
    window.localStorage.setItem(draftKey(tourId), JSON.stringify(d))
  } catch {
    /* ignore */
  }
}

function clearDraft(tourId: number) {
  try {
    window.localStorage.removeItem(draftKey(tourId))
  } catch {
    /* ignore */
  }
}

/** Заявка на конкретний заїзд. Відкриває чат з організатором; місця резервуються після підтвердження. */
export default function TourInquiryDialog({
  open,
  onClose,
  tourId,
  departures,
  initialDepartureId,
  ownTour,
}: {
  open: boolean
  onClose: () => void
  tourId: number
  departures: TourDeparture[]
  initialDepartureId?: number
  ownTour?: boolean
}) {
  const { data: me } = useMe()
  const navigate = useNavigate()
  const location = useLocation()
  const available = departures.filter((d) => d.seats_available > 0)
  const [departureId, setDepartureId] = useState<number>(0)
  const [partySize, setPartySize] = useState(1)
  const [phone, setPhone] = useState('')
  const [telegram, setTelegram] = useState('')
  const [notes, setNotes] = useState('')
  const [fieldErrs, setFieldErrs] = useState<FieldErrors>({})

  useEffect(() => {
    if (!open) return
    const draft = loadDraft(tourId)
    const pick = initialDepartureId || draft?.departure_id || available[0]?.id || 0
    setDepartureId(available.some((d) => d.id === pick) ? pick : available[0]?.id || 0)
    if (draft) {
      setPartySize(draft.party_size || 1)
      setPhone(draft.phone || '')
      setTelegram(draft.telegram || '')
      setNotes(draft.notes || '')
    }
    setFieldErrs({})
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, tourId, initialDepartureId])

  const selected = departures.find((d) => d.id === departureId)
  const maxParty = Math.min(100, selected?.seats_available ?? 1)

  const create = useMutation({
    mutationFn: () =>
      toursApi.createInquiry({
        tour_id: tourId,
        departure_id: departureId,
        party_size: partySize,
        phone: phone.trim(),
        telegram: telegram.trim(),
        notes,
      }),
    onSuccess: (inq) => {
      clearDraft(tourId)
      onClose()
      navigate(`/account/tour-inquiries/${inq.id}`, { state: { justCreated: true } })
    },
  })

  if (!open) return null

  const accountName = [me?.first_name, me?.last_name].filter(Boolean).join(' ').trim() || me?.login || ''

  return (
    <div className="fixed inset-0 z-50 flex items-end justify-center sm:items-center" role="dialog" aria-modal="true" aria-labelledby="tour-inquiry-title">
      <button type="button" className="absolute inset-0 bg-ink/40" aria-label="Закрити" onClick={onClose} />
      <div className="relative z-10 max-h-[92vh] w-full max-w-md overflow-y-auto rounded-t-3xl bg-white p-5 shadow-xl sm:rounded-3xl">
        <h2 id="tour-inquiry-title" className="font-display text-xl font-bold">Заявка на тур</h2>
        <p className="mt-1 text-sm text-stone-600">
          Заявка відкриє чат з організатором. Оплата — напряму організатору; місця резервуються після підтвердження.
        </p>

        {me && (
          <div className="mt-3 rounded-xl bg-sand-50 px-3 py-2 text-xs text-stone-700">
            Заявка від імені: <span className="font-semibold text-ink">{accountName || me.email}</span>
            {me.email && accountName ? ` (${me.email})` : ''}
          </div>
        )}

        {ownTour ? (
          <p className="mt-4 text-sm text-stone-600">Це ваш тур — заявку залишає мандрівник.</p>
        ) : available.length === 0 ? (
          <p className="mt-4 text-sm text-stone-600">На всі заїзди місць немає. Звʼяжіться з організатором напряму — можливо, відкриється лист очікування.</p>
        ) : (
          <form
            className="mt-4 space-y-3"
            onSubmit={(e) => {
              e.preventDefault()
              const errs: FieldErrors = {}
              if (!selected) errs.departure = 'Оберіть дату заїзду'
              if (partySize < 1 || partySize > maxParty) errs.partySize = `Учасників — від 1 до ${maxParty}`
              if (!phone.trim() && !telegram.trim()) errs.contact = 'Вкажіть телефон або Telegram для звʼязку'
              setFieldErrs(errs)
              if (Object.keys(errs).length > 0) return

              saveDraft(tourId, { departure_id: departureId, party_size: partySize, phone: phone.trim(), telegram: telegram.trim(), notes })
              if (!me) {
                navigate('/login', { state: { from: location.pathname } })
                return
              }
              create.mutate()
            }}
          >
            <label className="block space-y-1 text-sm">
              <span>Дата заїзду *</span>
              <select
                className="input"
                value={departureId}
                onChange={(e) => {
                  setDepartureId(Number(e.target.value))
                  setFieldErrs((f) => ({ ...f, departure: undefined }))
                }}
                required
              >
                {available.map((d) => (
                  <option key={d.id} value={d.id}>
                    {formatDateRange(d.start_date, d.end_date)} · місць: {d.seats_available}
                  </option>
                ))}
              </select>
              {fieldErrs.departure && <span className="block text-xs text-red-600">{fieldErrs.departure}</span>}
            </label>

            <label className="block space-y-1 text-sm">
              <span>Кількість учасників *</span>
              <input
                className={`input ${fieldErrs.partySize ? 'border-red-500' : ''}`}
                type="text"
                inputMode="numeric"
                value={partySize}
                onChange={(e) => {
                  const v = Math.max(0, Number(e.target.value.replace(/[^\d]/g, '')) || 0)
                  setPartySize(v)
                  setFieldErrs((f) => ({ ...f, partySize: undefined }))
                }}
                aria-invalid={!!fieldErrs.partySize}
                aria-describedby="tour-party-hint"
              />
              {fieldErrs.partySize && <span className="block text-xs font-medium text-red-600">{fieldErrs.partySize}</span>}
              <span id="tour-party-hint" className="block text-xs text-stone-500">Вільних місць на цю дату: {selected?.seats_available ?? 0}</span>
            </label>

            <div className="space-y-2 rounded-xl border border-border p-3">
              <p className="text-xs font-medium text-ink">Контакт для звʼязку * (вкажіть телефон або Telegram)</p>
              <label className="block space-y-1 text-sm">
                <span className="text-xs text-stone-600">Телефон</span>
                <input
                  className="input"
                  type="tel"
                  placeholder="+380…"
                  value={phone}
                  onChange={(e) => {
                    setPhone(e.target.value)
                    setFieldErrs((f) => ({ ...f, contact: undefined }))
                  }}
                  maxLength={64}
                />
              </label>
              <label className="block space-y-1 text-sm">
                <span className="text-xs text-stone-600">Telegram</span>
                <input
                  className="input"
                  type="text"
                  placeholder="@username"
                  value={telegram}
                  onChange={(e) => {
                    setTelegram(e.target.value)
                    setFieldErrs((f) => ({ ...f, contact: undefined }))
                  }}
                  maxLength={100}
                />
              </label>
              {fieldErrs.contact && <p className="text-xs font-medium text-red-600">{fieldErrs.contact}</p>}
            </div>

            <label className="block space-y-1 text-sm">
              <span>Питання чи побажання</span>
              <textarea className="input min-h-24" value={notes} onChange={(e) => setNotes(e.target.value)} maxLength={2000} />
            </label>
            {!me && <p className="text-sm text-stone-600">Щоб надіслати заявку, увійдіть. Дані збережуться в цьому браузері.</p>}
            {create.isError && <p className="text-sm text-red-600">{formatApiError(create.error)}</p>}
            <div className="flex gap-2">
              <button type="submit" className="btn-primary" disabled={create.isPending}>
                {create.isPending ? 'Надсилання…' : me ? 'Надіслати заявку' : 'Увійти та продовжити'}
              </button>
              <button type="button" className="btn-secondary" onClick={onClose}>
                Скасувати
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
