import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { transportBookingApi } from '@gaido/api-client/api/transportBooking'
import type { TransportBooking } from '@gaido/api-client/api/transportBooking'
import { formatApiError } from '@gaido/api-client/api/http'
import { useHasRole } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import BookingReview from '../../components/BookingReviewForm'
import TransportNotices from '../../components/TransportNotices'
import { Seo } from '../../lib/seo'
import { fareUnitNames, formatDay, formatFare, formatTime, kyivToday } from '../../lib/tripFormat'

const statusLabel: Record<string, string> = {
  pending: 'Очікує',
  confirmed: 'Підтверджено',
  cancelled: 'Скасовано',
  completed: 'Завершено',
}

/** «16.01.2027, 07:00, Стрийський автовокзал»; невідоме пропускаємо. */
const point = (day?: string, local?: string, place?: string) =>
  [(local || day) && formatDay(local || day!), local && formatTime(local), place].filter(Boolean).join(', ')

/** Чинна майбутня бронь відкриває свій виїзд, інші — рейс загалом. */
function ridePath(b: TransportBooking) {
  const active = b.status === 'pending' || b.status === 'confirmed'
  const trip = active && b.departure_id && b.depart_on && b.depart_on >= kyivToday() ? `?departure_id=${b.departure_id}` : ''
  return `/rides/${b.listing_id}${trip}`
}

function BookingsList({ incoming }: { incoming?: boolean }) {
  const qc = useQueryClient()
  const { data, isLoading } = useQuery({
    queryKey: incoming ? ['incoming-bookings'] : ['my-bookings'],
    queryFn: () => (incoming ? transportBookingApi.incoming() : transportBookingApi.myBookings()),
  })

  const updateStatus = useMutation({
    mutationFn: ({ id, status }: { id: number; status: string }) => transportBookingApi.updateStatus(id, status),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['incoming-bookings'] })
      qc.invalidateQueries({ queryKey: ['my-bookings'] })
    },
  })

  if (isLoading) return <p className="text-muted">Завантаження…</p>
  if (!data?.items?.length) return <p className="text-muted">{incoming ? 'Немає нових заявок' : 'У вас ще немає бронювань'}</p>

  return (
    <ul className="space-y-3">
      {data.items.map((b) => {
        const price = b.price_amount ? { amount: b.price_amount, currency: b.price_currency ?? 'UAH', unit: b.price_unit ?? ('seat' as const) } : null
        return (
          <li key={b.id} className="card space-y-2 p-4">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div>
                <p className="font-medium text-ink">{b.listing_title ?? `Рейс #${b.listing_id}`}</p>
                {b.route_label && <p className="text-sm text-ink">{b.route_label}</p>}
                {(b.depart_on || b.board_local) && <p className="text-sm text-muted">Посадка: {point(b.depart_on, b.board_local, b.from_place)}</p>}
                {b.alight_local && <p className="text-sm text-muted">Висадка: {point(undefined, b.alight_local, b.to_place)}</p>}
                <p className="text-sm text-muted">
                  {b.seats} міс. · {b.passenger_name}
                  {price && ` · ${formatFare(price)} ${fareUnitNames[price.unit]}`}
                </p>
                {incoming && b.passenger_phone && (
                  <a href={`tel:${b.passenger_phone.replace(/[^+\d]/g, '')}`} className="inline-flex min-h-11 items-center text-sm text-teal hover:underline">{b.passenger_phone}</a>
                )}
                {!incoming && b.provider_name && (
                  <Link to={`/carriers/${b.provider_slug}`} className="text-xs text-teal hover:underline">{b.provider_name}</Link>
                )}
              </div>
              <span className="rounded-full bg-sand-100 px-3 py-1 text-xs font-medium">{statusLabel[b.status] ?? b.status}</span>
            </div>
            {incoming && b.status !== 'completed' && (
              <div className="flex gap-2">
                {b.status !== 'confirmed' && <button type="button" className="btn-accent min-h-11 text-xs" onClick={() => updateStatus.mutate({ id: b.id, status: 'confirmed' })}>Підтвердити</button>}
                {b.status !== 'cancelled' && <button type="button" className="btn-secondary min-h-11 text-xs" onClick={() => updateStatus.mutate({ id: b.id, status: 'cancelled' })}>Відхилити</button>}
              </div>
            )}
            {incoming && updateStatus.isError && updateStatus.variables?.id === b.id && (
              <p role="alert" className="text-sm text-red-700">{formatApiError(updateStatus.error)}</p>
            )}
            {!incoming && (
              <Link to={ridePath(b)} className="text-sm text-teal-deep hover:underline">Переглянути рейс →</Link>
            )}
            {!incoming && <BookingReview booking={b} />}
          </li>
        )
      })}
    </ul>
  )
}

export default function BookingsAccountPage() {
  const isCarrier = useHasRole('ROLE_CARRIER')
  return (
    <>
      <Seo title={pageTitle('Мої бронювання')} path="/account/bookings" noIndex />
      <div className="space-y-8">
        <div>
          <h1 className="section-title-sm">Мої бронювання</h1>
          <p className="text-sm text-muted">Заявки на місця в рейсах Vezu</p>
        </div>
        <TransportNotices kind="bookings" />
        <BookingsList />
        {isCarrier && (
          <section className="space-y-3 border-t border-divider pt-8">
            <h2 className="font-medium text-ink">Вхідні заявки (перевізник)</h2>
            <BookingsList incoming />
          </section>
        )}
      </div>
    </>
  )
}
