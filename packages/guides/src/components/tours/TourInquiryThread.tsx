import { useEffect, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toursApi, type TourInquiry, type TourInquiryMessage, type TourInquiryStatus } from '@gaido/api-client/api/tours'
import { formatApiError } from '@gaido/api-client/api/http'
import { TOUR_INQUIRY_STATUS_HINTS, TOUR_INQUIRY_STATUS_LABELS, TOUR_INQUIRY_STATUS_TONE, formatDateRange } from '../../lib/tours'

type Viewer = 'tourist' | 'organizer'

function merge(prev: TourInquiryMessage[] | undefined, incoming: TourInquiryMessage[]) {
  const map = new Map<number, TourInquiryMessage>()
  for (const m of prev ?? []) map.set(m.id, m)
  for (const m of incoming) map.set(m.id, m)
  return [...map.values()].sort((a, b) => a.id - b.id)
}

/** Чат заявки на тур (за зразком чату заявок гідів). Оновлюється опитуванням кожні 5 с. */
export default function TourInquiryThread({ inquiryId, viewer: viewerProp }: { inquiryId: number; viewer: Viewer }) {
  const qc = useQueryClient()
  const location = useLocation()
  const justCreated = Boolean((location.state as { justCreated?: boolean } | null)?.justCreated)
  const [text, setText] = useState('')
  const bottom = useRef<HTMLDivElement>(null)

  const inquiryQ = useQuery({
    queryKey: ['tour-inquiry', inquiryId],
    queryFn: () => toursApi.inquiry(inquiryId),
    refetchInterval: 15_000,
  })
  const messagesQ = useQuery({
    queryKey: ['tour-inquiry-messages', inquiryId],
    queryFn: async () => {
      const prev = qc.getQueryData<TourInquiryMessage[]>(['tour-inquiry-messages', inquiryId])
      const after = prev?.[prev.length - 1]?.id ?? 0
      const res = await toursApi.messages(inquiryId, after)
      return merge(prev, res.items)
    },
    refetchInterval: 5_000,
  })
  const items = messagesQ.data ?? []
  const lastId = items[items.length - 1]?.id ?? 0

  useEffect(() => {
    if (lastId) void toursApi.read(inquiryId, lastId)
  }, [inquiryId, lastId])
  useEffect(() => {
    bottom.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
  }, [items.length])

  const send = useMutation({
    mutationFn: () => toursApi.send(inquiryId, text.trim()),
    onSuccess: (m) => {
      setText('')
      qc.setQueryData<TourInquiryMessage[]>(['tour-inquiry-messages', inquiryId], (prev) => merge(prev, [m]))
    },
  })

  const inquiry = inquiryQ.data?.inquiry
  // Роль визначає сервер (посилання зі сповіщення може вести не в той кабінет).
  const role = inquiryQ.data?.role
  const viewer: Viewer = role === 'organizer' || role === 'tourist' ? role : viewerProp
  if (inquiryQ.isLoading || messagesQ.isLoading) return <div className="card text-sm text-stone-500">Завантаження чату…</div>
  if (!inquiry) return <div className="card text-sm text-red-600">Заявку не знайдено.</div>

  const open = ['new', 'discussing', 'pending', 'booked'].includes(inquiry.status)
  const peerRead = inquiry.peer_last_read_id ?? 0

  return (
    <div className="space-y-4">
      {justCreated && (
        <div className="rounded-2xl border border-teal/30 bg-teal/10 p-4 text-sm text-teal" role="status">
          <p className="font-semibold">✓ Заявку надіслано!</p>
          <p className="mt-1 text-ink">
            Організатор отримав сповіщення та відповість у цьому чаті (зазвичай протягом 24 годин). Місця резервуються після підтвердження
            участі.
          </p>
        </div>
      )}
      <InquiryHeader inquiry={inquiry} viewer={viewer} />
      <InquiryActions inquiry={inquiry} viewer={viewer} />
      <div className="card max-h-[28rem] space-y-3 overflow-y-auto p-4" aria-live="polite">
        {items.map((m) => {
          if (m.kind === 'system' || m.author_role === 'system') {
            return (
              <p key={m.id} className="text-center text-xs text-stone-500">
                {m.body}
              </p>
            )
          }
          const mine = m.author_role === viewer
          return (
            <div key={m.id} className={`max-w-[85%] rounded-2xl px-3 py-2 text-sm ${mine ? 'ml-auto bg-ink text-white' : 'bg-sand-100 text-ink'}`}>
              <p className={`text-xs ${mine ? 'text-white/70' : 'text-stone-500'}`}>{m.author_name || (m.author_role === 'organizer' ? 'Організатор' : 'Мандрівник')}</p>
              <p className="mt-0.5 whitespace-pre-wrap">{m.body}</p>
              {mine && <p className="mt-1 text-[11px] text-white/60">{m.id <= peerRead ? 'Прочитано' : 'Надіслано'}</p>}
            </div>
          )
        })}
        <div ref={bottom} />
      </div>
      {open && (
        <form
          className="card space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (text.trim()) send.mutate()
          }}
        >
          <textarea className="input min-h-24" value={text} onChange={(e) => setText(e.target.value)} placeholder="Написати повідомлення…" maxLength={4000} />
          {send.isError && <p className="text-sm text-red-600">{formatApiError(send.error)}</p>}
          <button type="submit" className="btn-primary text-sm" disabled={send.isPending || !text.trim()}>
            Надіслати
          </button>
        </form>
      )}
    </div>
  )
}

function InquiryHeader({ inquiry, viewer }: { inquiry: TourInquiry; viewer: Viewer }) {
  const back = viewer === 'organizer' ? '/account/tours/inquiries' : '/account/tour-inquiries'
  return (
    <div className="card space-y-2">
      <Link to={back} className="text-sm text-teal-deep hover:underline">
        ← До заявок
      </Link>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-xl font-bold">{inquiry.tour_title}</h2>
          <p className="text-sm text-stone-600">
            {viewer === 'organizer' ? inquiry.tourist_name || 'Мандрівник' : inquiry.organizer_name}
            {inquiry.tour_slug && (
              <>
                {' · '}
                <Link to={`/tour/${inquiry.tour_slug}`} className="text-teal hover:underline">
                  сторінка тура
                </Link>
              </>
            )}
          </p>
        </div>
        <span
          className={`rounded-full px-3 py-1 text-sm font-medium ${TOUR_INQUIRY_STATUS_TONE[inquiry.status]}`}
          title={TOUR_INQUIRY_STATUS_HINTS[inquiry.status]}
        >
          {TOUR_INQUIRY_STATUS_LABELS[inquiry.status]}
        </span>
      </div>
      <p className="rounded-xl bg-sand-50 px-3 py-2 text-xs text-stone-700">
        {TOUR_INQUIRY_STATUS_HINTS[inquiry.status]}
      </p>
      <dl className="grid gap-2 text-sm sm:grid-cols-2">
        <div className="flex justify-between gap-3">
          <dt className="text-stone-500">Заїзд</dt>
          <dd>{formatDateRange(inquiry.start_date, inquiry.end_date)}</dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt className="text-stone-500">Учасники</dt>
          <dd>{inquiry.party_size}</dd>
        </div>
        {viewer === 'organizer' && (
          <div className="flex justify-between gap-3">
            <dt className="text-stone-500">Вільних місць на заїзді</dt>
            <dd>{inquiry.seats_available}</dd>
          </div>
        )}
        {viewer === 'organizer' && inquiry.phone && (
          <div className="flex justify-between gap-3">
            <dt className="text-stone-500">Телефон</dt>
            <dd>
              <a href={`tel:${inquiry.phone.replace(/[^\d+]/g, '')}`} className="text-teal hover:underline">
                {inquiry.phone}
              </a>
            </dd>
          </div>
        )}
        {viewer === 'organizer' && inquiry.telegram && (
          <div className="flex justify-between gap-3">
            <dt className="text-stone-500">Telegram</dt>
            <dd>{inquiry.telegram}</dd>
          </div>
        )}
        {inquiry.seats_reserved > 0 && (
          <div className="flex justify-between gap-3">
            <dt className="text-stone-500">Зарезервовано місць</dt>
            <dd>{inquiry.seats_reserved}</dd>
          </div>
        )}
      </dl>
      {inquiry.cancel_reason && inquiry.status === 'cancelled' && <p className="text-sm text-stone-600">Причина скасування: {inquiry.cancel_reason}</p>}
    </div>
  )
}

function InquiryActions({ inquiry, viewer }: { inquiry: TourInquiry; viewer: Viewer }) {
  const qc = useQueryClient()
  const [cancelOpen, setCancelOpen] = useState(false)
  const [reason, setReason] = useState('')
  const [party, setParty] = useState(String(inquiry.party_size))
  useEffect(() => setParty(String(inquiry.party_size)), [inquiry.party_size])

  const patch = useMutation({
    mutationFn: (body: { status?: TourInquiryStatus; cancel_reason?: string; party_size?: number }) => toursApi.patchInquiry(inquiry.id, body),
    onSuccess: (res) => {
      qc.setQueryData(['tour-inquiry', inquiry.id], res)
      void qc.invalidateQueries({ queryKey: ['tour-inquiry-messages', inquiry.id] })
      void qc.invalidateQueries({ queryKey: ['organizer-inquiries'] })
      void qc.invalidateQueries({ queryKey: ['organizer-tour'] })
      setCancelOpen(false)
      setReason('')
    },
  })

  const s = inquiry.status
  const closed = s === 'done' || s === 'cancelled'
  if (closed) return null
  const btn = (label: string, status: TourInquiryStatus, primary = false) => (
    <button
      key={status}
      type="button"
      className={primary ? 'btn-primary text-sm' : 'btn-secondary text-sm'}
      disabled={patch.isPending}
      onClick={() => patch.mutate({ status })}
    >
      {label}
    </button>
  )
  const canEditParty = inquiry.seats_reserved === 0 && (viewer === 'organizer' || s === 'new' || s === 'discussing')

  return (
    <div className="card space-y-3">
      <div className="flex flex-wrap gap-2">
        {viewer === 'organizer' && (
          <>
            {s === 'new' && btn('Взяти в роботу', 'discussing')}
            {(s === 'new' || s === 'discussing') && btn('Очікує підтвердження', 'pending')}
            {s !== 'booked' && btn('Підтвердити участь', 'booked', true)}
            {s === 'booked' && btn('Повернути в очікування', 'pending')}
            {s === 'booked' && btn('Поїздку завершено', 'done')}
          </>
        )}
        <button type="button" className="rounded-xl border border-red-200 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50" onClick={() => setCancelOpen((v) => !v)}>
          Скасувати заявку
        </button>
      </div>
      {viewer === 'organizer' && s !== 'booked' && (
        <p className="text-xs text-stone-500">Після підтвердження з вільних місць заїзду автоматично списується {inquiry.party_size}. Скасування підтвердженої заявки поверне місця.</p>
      )}
      {canEditParty && (
        <form
          className="flex flex-wrap items-end gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            const n = Number(party)
            if (n >= 1 && n !== inquiry.party_size) patch.mutate({ party_size: n })
          }}
        >
          <label className="text-sm">
            <span className="mb-1 block text-stone-500">Учасників</span>
            <input className="input w-24" inputMode="numeric" value={party} onChange={(e) => setParty(e.target.value.replace(/[^\d]/g, ''))} />
          </label>
          <button
            type="submit"
            className="btn-secondary text-sm"
            disabled={patch.isPending || Number(party) === inquiry.party_size || !Number(party)}
            title={Number(party) === inquiry.party_size ? 'Спочатку змініть кількість у полі ліворуч' : undefined}
          >
            Змінити
          </button>
          {Number(party) === inquiry.party_size && (
            <span className="pb-2 text-xs text-stone-500">Введіть інше число, щоб змінити кількість учасників</span>
          )}
        </form>
      )}
      {cancelOpen && (
        <form
          className="space-y-2"
          onSubmit={(e) => {
            e.preventDefault()
            patch.mutate({ status: 'cancelled', cancel_reason: reason.trim() })
          }}
        >
          <textarea className="input min-h-20" placeholder="Причина скасування" value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          <button type="submit" className="btn-secondary text-sm" disabled={patch.isPending || reason.trim().length < 3}>
            Підтвердити скасування
          </button>
        </form>
      )}
      {patch.isError && <p className="text-sm text-red-600">{formatApiError(patch.error)}</p>}
    </div>
  )
}
