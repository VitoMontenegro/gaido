import { ApiClientError } from '@gaido/api-client/api/http'
import type { TransportBookingsConfirm, TransportDateBookings } from '@gaido/api-client/api/types/transport'
import { formatDay } from '../lib/tripFormat'

/** Подробиці помилки, якщо зміна чекає на підтвердження через бронювання. */
export const bookingsConfirm = (e: unknown) =>
  e instanceof ApiClientError && e.code === 'RIDE_BOOKINGS_CONFIRM' ? (e.details as TransportBookingsConfirm) : undefined

const dates = (items: TransportDateBookings[]) => items.map((i) => `${formatDay(i.date)} (бронювань: ${i.bookings})`).join(', ')

export default function BookingsConfirm({ details, busy, onConfirm, onBack }: {
  details: TransportBookingsConfirm
  busy: boolean
  onConfirm: () => void
  onBack: () => void
}) {
  return (
    <div role="alertdialog" aria-label="Підтвердження зміни" className="space-y-3 rounded-xl bg-amber-50 p-4 text-sm text-amber-900">
      <p className="font-semibold">Зміна зачепить пасажирів</p>
      {Boolean(details.cancelled?.length) && <p>Бронювання буде скасовано: {dates(details.cancelled!)}.</p>}
      {Boolean(details.changed?.length) && <p>Зміниться час, місце або авто: {dates(details.changed!)}.</p>}
      <p>Ми сповістимо пасажирів на сайті та електронною поштою.</p>
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn-primary min-h-11" disabled={busy} autoFocus onClick={onConfirm}>Підтвердити і сповістити</button>
        <button type="button" className="btn-secondary min-h-11" onClick={onBack}>Не змінювати</button>
      </div>
    </div>
  )
}
