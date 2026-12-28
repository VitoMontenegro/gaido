import type { MyTransportListing } from '@gaido/api-client/api/types/transport'

const statusNames = {
  draft: 'Чернетка',
  pending: 'На модерації',
  needs_changes: 'Потрібні зміни',
  published: 'Опубліковано',
  cancelled: 'Скасовано',
  completed: 'Завершено',
}

const statusColors = {
  draft: 'bg-teal/15 text-ink',
  pending: 'bg-amber-50 text-amber-800',
  needs_changes: 'bg-red-50 text-red-700',
  published: 'bg-green-50 text-green-800',
  cancelled: 'bg-sand-100 text-muted',
  completed: 'bg-sand-100 text-muted',
}

/** «Завершено» — опублікований рейс, у якого не лишилося виїздів. */
export function rideStatus(ride: Pick<MyTransportListing, 'status' | 'upcoming_dates'>) {
  const key = ride.status === 'published' && !ride.upcoming_dates.length ? 'completed' : ride.status
  return { name: statusNames[key], className: statusColors[key] }
}
