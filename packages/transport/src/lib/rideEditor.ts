import type { CarrierAccount, CarrierVehicle } from '@gaido/api-client/api/types/carrier'
import type {
  MyTransportListing,
  TransportDepartureDetails,
  TransportDepartureInput,
  TransportDepartureScope,
  TransportFare,
  TransportListingInput,
  TransportPriceUnit,
  TransportTrip,
  TransportTripStop,
  TransportTripType,
} from '@gaido/api-client/api/types/transport'
import { addDays, alightLocal, boardLocal, localToUtc } from './tripFormat'

export type StopForm = {
  /** Незмінний ключ для React. */
  uid: number
  /** Ключ для тарифів: нове місто — це вже інша зупинка. */
  key: string
  id?: number
  city_id: number
  /** Місто, якого стосуються key та id. */
  keyCity: number
  city_name: string
  timezone: string
  place: string
  place_details: string
  /** День і час на зупинці; для першої — відправлення, для останньої — прибуття. */
  day: number
  time: string
  /** Відправлення після стоянки — лише для проміжних зупинок. */
  departDay: number
  departTime: string
  approx: boolean
  boarding: boolean
  alighting: boolean
  transfer: boolean
  transferNote: string
}

/** ask — «Уточнити ціну у перевізника». */
export type FareForm = { ask: boolean; amount: string; currency: string; unit: TransportPriceUnit; label: string }

export type RideForm = {
  vehicleId: number | null
  drivers: number | null
  tripType: TransportTripType | null
  parcels: boolean | null
  extraInfo: string
  dates: string[]
  stops: StopForm[]
  fares: Record<string, FareForm>
}

export type RideError = { field: string; message: string }

let lastUid = 0

export function newStop(): StopForm {
  const uid = ++lastUid
  return {
    uid, key: `new${uid}`, city_id: 0, keyCity: 0, city_name: '', timezone: '', place: '', place_details: '', day: 0, time: '',
    departDay: 0, departTime: '', approx: false, boarding: true, alighting: true, transfer: false, transferNote: '',
  }
}

export const pairKey = (from: StopForm, to: StopForm) => `${from.key}|${to.key}`

export const pairLabel = (from: StopForm, to: StopForm) => `${from.city_name || '…'} → ${to.city_name || '…'}`

const canBoard = (stops: StopForm[], i: number) => i === 0 || (i < stops.length - 1 && stops[i].boarding)
const canAlight = (stops: StopForm[], i: number) => i === stops.length - 1 || (i > 0 && stops[i].alighting)

/** Усі дозволені ділянки за ходом руху. */
export function allowedPairs(all: StopForm[]) {
  const stops = all.filter((s) => s.city_id)
  return stops.flatMap((from, i) =>
    canBoard(stops, i) ? stops.slice(i + 1).flatMap((to, n) => (canAlight(stops, i + 1 + n) ? [{ from, to, key: pairKey(from, to) }] : [])) : [],
  )
}

export function formFromRide(ride?: MyTransportListing): RideForm {
  if (!ride) {
    return { vehicleId: null, drivers: null, tripType: null, parcels: null, extraInfo: '', dates: [], stops: [newStop(), newStop()], fares: {} }
  }
  const sorted = [...ride.stops].sort((a, b) => a.sort_order - b.sort_order)
  const stops = sorted.map((s, i): StopForm => {
    const both = Boolean(s.arrive_time && s.depart_time)
    const main = s.arrive_time ? [s.arrive_day, s.arrive_time] as const : [s.depart_day, s.depart_time] as const
    return {
      ...newStop(), key: `id${s.id}`, id: s.id, city_id: s.city_id, keyCity: s.city_id, city_name: s.city_name ?? '', timezone: s.timezone ?? '',
      place: s.place, place_details: s.place_details, day: main[0] ?? 0, time: main[1],
      departDay: both ? s.depart_day ?? 0 : 0, departTime: both ? s.depart_time : '', approx: s.time_approx,
      // Обмеження кінцевих зупинок задає сервер; якщо зупинка стане проміжною, посадка й висадка дозволені.
      boarding: i === sorted.length - 1 || s.boarding, alighting: i === 0 || s.alighting,
      transfer: s.is_transfer, transferNote: s.transfer_note,
    }
  })
  while (stops.length < 2) stops.push(newStop())
  const byOrder = new Map(sorted.map((s, i) => [s.sort_order, stops[i]]))
  const fares: RideForm['fares'] = {}
  for (const f of ride.fares) {
    const from = byOrder.get(f.from_order)
    const to = byOrder.get(f.to_order)
    if (from && to) {
      fares[pairKey(from, to)] = {
        ask: f.amount === null, amount: f.amount === null ? '' : String(f.amount), currency: f.currency, unit: f.unit, label: pairLabel(from, to),
      }
    }
  }
  return {
    vehicleId: ride.vehicle_id, drivers: ride.drivers_count, tripType: ride.trip_type, parcels: ride.takes_parcels,
    extraInfo: ride.extra_info ?? '', dates: ride.upcoming_dates, stops, fares,
  }
}

const parseAmount = (value: string) => Number(value.replace(/\s/g, '').replace(',', '.'))
const validAmount = (value: string) => value.trim() !== '' && parseAmount(value) >= 0.01

/** Моменти зупинки за її місцем на маршруті. */
function moments(stops: StopForm[], i: number) {
  const s = stops[i]
  const main = s.time ? { day: s.day, time: s.time } : null
  if (i === 0) return { arrive: null, depart: s.time ? { day: 0, time: s.time } : null }
  if (i === stops.length - 1) return { arrive: main, depart: null }
  return { arrive: main, depart: s.departTime ? { day: s.departDay, time: s.departTime } : null }
}

/** Зупинки без міста зберегти не можна, тому в запит вони не потрапляють. */
export function toInput(form: RideForm, status: 'draft' | 'pending', vehicle?: CarrierVehicle, saved?: MyTransportListing): TransportListingInput {
  const stops = form.stops.filter((s) => s.city_id)
  const order = new Map(stops.map((s, i) => [s.uid, i + 1]))
  const fares = allowedPairs(form.stops).flatMap(({ from, to, key }): TransportFare[] => {
    const f = form.fares[key]
    if (!f || (!f.ask && !validAmount(f.amount))) return []
    return [{
      from_order: order.get(from.uid)!, to_order: order.get(to.uid)!, amount: f.ask ? null : parseAmount(f.amount), currency: f.currency, unit: f.unit,
    }]
  })
  const sameVehicle = saved && saved.vehicle_id === form.vehicleId
  return {
    status,
    vehicle_id: form.vehicleId,
    seats_total: sameVehicle || !vehicle ? undefined : vehicle.seats,
    drivers_count: form.drivers,
    trip_type: form.tripType,
    takes_parcels: form.parcels,
    extra_info: form.extraInfo,
    stops: stops.map((s, i) => {
      const { arrive, depart } = moments(stops, i)
      return {
        id: s.id, city_id: s.city_id, sort_order: i + 1, place: s.place, place_details: s.place_details,
        arrive_day: arrive?.day ?? null, arrive_time: arrive?.time ?? '', depart_day: depart?.day ?? null, depart_time: depart?.time ?? '',
        time_approx: s.approx, boarding: canBoard(stops, i), alighting: canAlight(stops, i),
        is_transfer: s.transfer, transfer_note: s.transfer ? s.transferNote : '',
      }
    }),
    fares,
    departures: form.dates.map((depart_on) => ({
      depart_on,
      // Скасовану дату обрано знову.
      restore: saved?.cancelled_dates.includes(depart_on) || undefined,
      seats_left: sameVehicle ? saved.departures?.find((d) => d.depart_on === depart_on)?.seats_left : undefined,
    })),
  }
}

/** Зміна окремого виїзду: ті самі зупинки з його власними id. */
export function toDepartureInput(form: RideForm, scope: TransportDepartureScope, confirm: boolean): TransportDepartureInput {
  const { vehicle_id, drivers_count, trip_type, takes_parcels, extra_info, stops, fares } = toInput(form, 'pending')
  return { scope, confirm_bookings: confirm, vehicle_id, drivers_count, trip_type, takes_parcels, extra_info, stops, fares: fares ?? [] }
}

export const formFromDeparture = (ride: MyTransportListing, d: TransportDepartureDetails) =>
  formFromRide({
    ...ride, vehicle_id: d.vehicle_id, drivers_count: d.drivers_count, trip_type: d.trip_type, takes_parcels: d.takes_parcels,
    extra_info: d.extra_info, stops: d.stops, fares: d.fares, upcoming_dates: [d.depart_on],
  })

/** Рейс очима пасажира на дату виїзду; id зупинок — їхні номери від 1. */
export function buildTrip(form: RideForm, departOn: string, account?: CarrierAccount): TransportTrip {
  const stops = form.stops.filter((s) => s.city_id)
  const vehicle = account?.vehicles?.find((v) => v.id === form.vehicleId)
  const profile = account?.profile
  const local = (m: { day: number; time: string } | null) => (m ? `${addDays(departOn, m.day)}T${m.time}` : '')
  const photos = vehicle ? [vehicle.photo_url, ...(vehicle.photos ?? []).map((p) => p.storage_key)] : []
  return {
    ride_id: 0,
    departure_id: 0,
    depart_on: departOn,
    carrier: {
      provider_id: account?.provider_id ?? 0, name: profile?.display_name ?? '', slug: profile?.website_slug ?? '', carrier_type: profile?.carrier_type ?? '',
      experience_years: profile?.experience_years ?? 0, experience_months: profile?.experience_months ?? 0,
      documents_complete: profile?.documents_complete ?? false,
    },
    vehicle: {
      type: vehicle?.vehicle_type ?? '', brand: vehicle?.brand ?? '', model: vehicle?.model ?? '', year: vehicle?.year ?? null,
      seats: vehicle?.seats ?? 0, photos: [...new Set(photos.filter((p): p is string => Boolean(p)))],
    },
    drivers_count: form.drivers,
    trip_type: form.tripType,
    takes_parcels: form.parcels,
    extra_info: form.extraInfo.trim(),
    stops: stops.map((s, i): TransportTripStop => {
      const { arrive, depart } = moments(stops, i)
      return {
        id: i + 1, city_id: s.city_id, city_name: s.city_name, city_slug: '', country_name: '', place: s.place, place_details: s.place_details,
        timezone: s.timezone, arrive_local: local(arrive), depart_local: local(depart), time_approx: s.approx,
        boarding: canBoard(stops, i), alighting: canAlight(stops, i), is_transfer: s.transfer, transfer_note: s.transferNote,
      }
    }),
    segment: null,
    full_fare: null,
  }
}

/** Додає до рейсу обрану пасажиром ділянку. */
export function withSegment(trip: TransportTrip, form: RideForm, pair: { from: StopForm; to: StopForm; key: string }): TransportTrip {
  const stops = form.stops.filter((s) => s.city_id)
  const [a, b] = [stops.indexOf(pair.from), stops.indexOf(pair.to)]
  const [from, to] = [trip.stops[a], trip.stops[b]]
  const [board, alight] = [boardLocal(from), alightLocal(to)]
  const fare = form.fares[pair.key]
  return {
    ...trip,
    segment: {
      from_stop_id: from.id, to_stop_id: to.id, board_on: (board || trip.depart_on).slice(0, 10), board_time_unknown: !board,
      duration_minutes: board && alight && from.timezone && to.timezone
        ? Math.round((localToUtc(alight, to.timezone) - localToUtc(board, from.timezone)) / 60_000)
        : null,
      transfers: trip.stops.slice(a + 1, b).filter((s) => s.is_transfer).length,
      fare: fare && !fare.ask && validAmount(fare.amount) ? { amount: parseAmount(fare.amount), currency: fare.currency, unit: fare.unit } : null,
    },
  }
}

/**
 * Чого бракує для надсилання. Поля названо так само, як у відповіді сервера (transportRideErrors);
 * остаточну перевірку робить він. published — для вже опублікованого рейсу контакти й дати не обовʼязкові.
 */
export function rideErrors(form: RideForm, account: CarrierAccount | undefined, published: boolean, today: string): RideError[] {
  const errors: RideError[] = []
  const add = (field: string, message: string) => errors.push({ field, message })
  if (!published && account?.missing?.length) add('contacts', 'Заповніть у профілі перевізника всі пʼять каналів звʼязку')
  if (!form.vehicleId) add('vehicle_id', 'Оберіть автомобіль')
  if (!form.drivers) add('drivers_count', 'Вкажіть кількість водіїв')
  if (!form.tripType) add('trip_type', 'Оберіть тип поїздки')
  if (form.parcels === null) add('takes_parcels', 'Вкажіть, чи берете посилки')
  if (!published && !form.dates.length) add('departures', 'Додайте хоча б одну майбутню дату виїзду')

  const base = form.dates[0] ?? today
  let previous = -Infinity
  form.stops.forEach((s, i) => {
    const field = `stops.${i + 1}.`
    if (!s.city_id) add(`${field}city`, 'Оберіть місто')
    if (!s.place.trim()) add(`${field}place`, 'Вкажіть вокзал або точну адресу')
    if (!s.time) {
      add(`${field}time`, i === 0 ? 'Вкажіть час відправлення' : i === form.stops.length - 1 ? 'Вкажіть день і час прибуття' : 'Вкажіть день і час зупинки')
    }
    if (s.transfer && !s.transferNote.trim()) add(`${field}transfer_note`, 'Поясніть пасажирам, як відбувається пересадка')
    if (!s.timezone) return
    const { arrive, depart } = moments(form.stops, i)
    const at = [arrive, depart].flatMap((m) => (m ? [localToUtc(`${addDays(base, m.day)}T${m.time}`, s.timezone)] : []))
    if (at.length && (at[0] <= previous || (at[1] ?? at[0]) < at[0])) {
      add(`${field}time`, 'Час має бути пізнішим, ніж на попередній зупинці, з урахуванням часових поясів')
    }
    if (at.length) previous = Math.max(previous, ...at)
  })
  for (const { from, to, key } of allowedPairs(form.stops)) {
    const f = form.fares[key]
    if (f && !f.ask && !validAmount(f.amount)) add(`fares.${key}`, `${pairLabel(from, to)}: вкажіть ціну або оберіть «Уточнити ціну»`)
  }
  return errors
}

/** Міста й тексти, після зміни яких опублікований рейс знову йде на модерацію. */
export const moderatedContent = (form: RideForm) =>
  JSON.stringify([form.extraInfo.trim(), form.stops.map((s) => [s.city_id, s.place.trim(), s.place_details.trim(), s.transfer ? s.transferNote.trim() : ''])])
