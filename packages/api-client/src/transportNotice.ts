import type { NotificationItem } from './api/notifications'

type Change = { field: 'board' | 'alight' | 'from_place' | 'to_place' | 'vehicle'; old: string; new: string }
type Payload = {
  ride_id: number
  route: string
  carrier?: string
  date?: string
  dates?: string[]
  bookings?: number
  reason?: string
  changes?: Change[]
}

const TITLES: Record<string, string> = {
  TRANSPORT_BOOKING_CANCELLED: 'Перевізник скасував поїздку',
  TRANSPORT_BOOKING_CHANGED: 'Зміни у вашій поїздці',
  TRANSPORT_RIDE_PUBLISHED: 'Рейс опубліковано',
  TRANSPORT_RIDE_NEEDS_CHANGES: 'Рейс потребує змін',
  TRANSPORT_RIDE_CANCELLED: 'Рейс скасовано',
  TRANSPORT_DEPARTURES_CANCELLED: 'Виїзди скасовано',
}

const FIELDS: Record<Change['field'], string> = {
  board: 'Посадка',
  alight: 'Прибуття',
  from_place: 'Місце посадки',
  to_place: 'Місце висадки',
  vehicle: 'Авто',
}

const day = (iso: string) => iso.slice(0, 10).split('-').reverse().join('.')

const value = (field: Change['field'], text: string) =>
  !text ? 'не вказано' : field === 'board' || field === 'alight' ? `${day(text)}, ${text.slice(11, 16)}` : text

export const isTransportNotice = (item: NotificationItem) => item.type in TITLES

export const isTransportBookingNotice = (item: NotificationItem) => item.type.startsWith('TRANSPORT_BOOKING_')

/** Текст сповіщення про перевезення; path — сторінка в розділі /vezu. */
export function transportNotice(item: NotificationItem): { title: string; lines: string[]; path: string } {
  let p: Partial<Payload> = {}
  try {
    p = (JSON.parse(item.payload) as Payload | null) ?? {}
  } catch {
    // Без подробиць покажемо лише назву.
  }
  const lines = [[p.route, p.date && day(p.date), p.carrier].filter(Boolean).join(' · ')]
  if (p.dates?.length) lines.push(`Дати: ${p.dates.map(day).join(', ')}`)
  for (const c of p.changes ?? []) lines.push(`${FIELDS[c.field]}: ${value(c.field, c.new)} (було: ${value(c.field, c.old)})`)
  if (p.reason) lines.push(`Причина: ${p.reason}`)
  if (p.bookings) lines.push(`Скасовано бронювань: ${p.bookings}. Пасажирів сповіщено.`)
  const path = isTransportBookingNotice(item)
    ? '/account/bookings'
    : item.type === 'TRANSPORT_RIDE_NEEDS_CHANGES' && p.ride_id
      ? `/account/rides/${p.ride_id}/edit`
      : '/account/rides'
  return { title: TITLES[item.type] ?? item.type, lines: lines.filter(Boolean), path }
}
