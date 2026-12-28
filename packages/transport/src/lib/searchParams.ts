import type { TransportSegmentSearchParams } from '@gaido/api-client/api/types/transport'
import { addDays } from './tripFormat'

export const PAGE_SIZE = 20
export const PASSENGERS_MAX = 100

/** Умови пошуку в адресі сторінки; імена параметрів такі самі, як в API. */
export type SearchState = {
  from?: number
  to?: number
  date: string
  passengers: number
  departFrom: string
  departTo: string
  transfers: '' | 'direct' | 'transfer'
  provider?: number
  sort: 'departure' | 'duration' | 'price'
}

export type SearchField = 'from_city_id' | 'to_city_id' | 'date' | 'passengers' | 'depart_from' | 'depart_to'
export type SearchErrors = Partial<Record<SearchField, string>>

const positive = (raw: string | null) => (raw && /^\d+$/.test(raw) && Number(raw) > 0 ? Number(raw) : undefined)
const time = (raw: string | null) => (raw && /^([01]\d|2[0-3]):[0-5]\d$/.test(raw) ? raw : '')

export function parseSearch(params: URLSearchParams): SearchState {
  // date_from — зі старих посилань.
  const date = params.get('date') ?? params.get('date_from') ?? ''
  const transfers = params.get('transfers')
  const sort = params.get('sort')
  return {
    from: positive(params.get('from_city_id')),
    to: positive(params.get('to_city_id')),
    date: /^\d{4}-\d{2}-\d{2}$/.test(date) ? date : '',
    passengers: Math.min(positive(params.get('passengers')) ?? 1, PASSENGERS_MAX),
    departFrom: time(params.get('depart_from')),
    departTo: time(params.get('depart_to')),
    transfers: transfers === 'direct' || transfers === 'transfer' ? transfers : '',
    provider: positive(params.get('provider_id')),
    sort: sort === 'duration' || sort === 'price' ? sort : 'departure',
  }
}

/** Значення за замовчуванням в адресу не пишуться. */
export function buildSearch(s: SearchState): URLSearchParams {
  const out = new URLSearchParams()
  const set = (name: string, value: string | number | undefined) => {
    if (value) out.set(name, String(value))
  }
  set('from_city_id', s.from)
  set('to_city_id', s.to)
  set('date', s.date)
  set('passengers', s.passengers > 1 ? s.passengers : undefined)
  set('depart_from', s.departFrom)
  set('depart_to', s.departTo)
  set('transfers', s.transfers)
  set('provider_id', s.provider)
  set('sort', s.sort === 'departure' ? undefined : s.sort)
  return out
}

/**
 * Помилки обовʼязкових полів. today — київська дата: у містах західніше доба ще може тривати,
 * тому тут відсікаємо лише позавчора й раніше, а точну межу перевіряє сервер.
 */
export function validateSearch(s: SearchState, today: string): SearchErrors {
  const errors: SearchErrors = {}
  if (!s.from) errors.from_city_id = 'Оберіть місто відправлення'
  if (!s.to) errors.to_city_id = 'Оберіть місто прибуття'
  else if (s.from === s.to) errors.to_city_id = 'Міста відправлення та прибуття мають відрізнятися'
  if (!s.date) errors.date = 'Оберіть дату поїздки'
  else if (s.date < addDays(today, -1)) errors.date = 'Ця дата вже минула. Оберіть іншу'
  if (!Number.isInteger(s.passengers) || s.passengers < 1 || s.passengers > PASSENGERS_MAX) {
    errors.passengers = 'Вкажіть кількість пасажирів — ціле число від 1'
  }
  return errors
}

export function apiParams(s: SearchState, offset = 0): TransportSegmentSearchParams {
  return {
    from_city_id: s.from!,
    to_city_id: s.to!,
    date: s.date,
    passengers: s.passengers,
    depart_from: s.departFrom || undefined,
    depart_to: s.departTo || undefined,
    transfers: s.transfers || undefined,
    provider_id: s.provider,
    sort: s.sort,
    limit: PAGE_SIZE,
    offset,
  }
}

/** Посилання з картки на сторінку маршруту. */
export function ridePath(item: { ride_id: number; segment: { from_stop_id: number; to_stop_id: number } }, passengers: number) {
  const query = `fromStop=${item.segment.from_stop_id}&toStop=${item.segment.to_stop_id}`
  return `/rides/${item.ride_id}?${query}${passengers > 1 ? `&passengers=${passengers}` : ''}`
}
