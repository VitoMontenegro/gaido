import { describe, expect, it } from 'vitest'
import type { MyTransportListing } from '@gaido/api-client/api/types/transport'
import { allowedPairs, buildTrip, newStop, pairKey, rideErrors, type RideForm, toInput, withSegment } from './rideEditor'
import { localToUtc } from './tripFormat'

const stop = (city_id: number, city_name: string, timezone: string, day: number, time: string) =>
  ({ ...newStop(), city_id, keyCity: city_id, city_name, timezone, day, time, place: 'Вокзал' })

// Контрольний рейс із ТЗ.
function control(): RideForm {
  return {
    vehicleId: 1, drivers: 2, tripType: 'regular', parcels: true, extraInfo: '', dates: ['2027-01-15', '2027-01-18'], fares: {},
    stops: [
      stop(1, 'Київ', 'Europe/Kyiv', 0, '21:30'), stop(2, 'Львів', 'Europe/Kyiv', 1, '07:00'),
      stop(3, 'Будапешт', 'Europe/Budapest', 1, '17:00'), stop(4, 'Відень', 'Europe/Vienna', 1, '20:30'),
    ],
  }
}
const errors = (form: RideForm) => rideErrors(form, undefined, false, '2027-01-01').map((e) => e.field)

describe('ride editor', () => {
  it('builds six pairs and respects closed stops', () => {
    const form = control()
    expect(allowedPairs(form.stops)).toHaveLength(6)
    form.stops[1].boarding = false
    expect(allowedPairs(form.stops).map((p) => `${p.from.city_id}-${p.to.city_id}`)).toEqual(['1-2', '1-3', '1-4', '3-4'])
  })

  it('shows Львів → Будапешт as 11 hours with its own fare only', () => {
    const form = control()
    const pair = allowedPairs(form.stops).find((p) => p.from.city_id === 2 && p.to.city_id === 3)!
    form.fares[pairKey(form.stops[0], form.stops[3])] = { ask: false, amount: '2500', currency: 'UAH', unit: 'seat', label: '' }
    const segment = withSegment(buildTrip(form, '2027-01-15'), form, pair).segment!
    expect(segment).toMatchObject({ board_on: '2027-01-16', duration_minutes: 660, fare: null, transfers: 0 })
    form.fares[pair.key] = { ask: false, amount: '1 200,50', currency: 'UAH', unit: 'seat', label: '' }
    expect(withSegment(buildTrip(form, '2027-01-15'), form, pair).segment!.fare).toEqual({ amount: 1200.5, currency: 'UAH', unit: 'seat' })
  })

  it('keeps fares of unchanged pairs when stops are reordered and drops the rest', () => {
    const form = control()
    const [kyiv, lviv, budapest, wien] = form.stops
    const fare = (amount: string) => ({ ask: false, amount, currency: 'EUR', unit: 'seat' as const, label: '' })
    form.fares = { [pairKey(kyiv, wien)]: fare('90'), [pairKey(lviv, budapest)]: fare('40') }
    form.stops = [kyiv, budapest, lviv, wien]
    expect(toInput(form, 'draft').fares).toEqual([{ from_order: 1, to_order: 4, amount: 90, currency: 'EUR', unit: 'seat' }])
  })

  it('checks required fields and chronology in UTC', () => {
    expect(errors(control())).toEqual([])
    const form = control()
    // 07:59 у Будапешті — це 08:59 у Львові.
    form.stops[1].time = '09:00'
    form.stops[2].time = '07:59'
    expect(errors(form)).toEqual(['stops.3.time'])
    form.stops[2].time = '08:01'
    form.tripType = null
    form.parcels = null
    form.dates = []
    expect(errors(form)).toEqual(['trip_type', 'takes_parcels', 'departures'])
  })

  it('restores a cancelled date chosen again and accepts a draft without departures', () => {
    const saved = { vehicle_id: 1, departures: null, cancelled_dates: ['2027-01-18'] } as unknown as MyTransportListing
    expect(toInput(control(), 'pending', undefined, saved).departures.map((d) => d.restore)).toEqual([undefined, true])
  })

  it('does not send stops without a city', () => {
    const form = control()
    form.stops.splice(1, 0, newStop())
    expect(toInput(form, 'draft').stops.map((s) => s.sort_order)).toEqual([1, 2, 3, 4])
  })

  it('converts local time around the clock change', () => {
    expect(new Date(localToUtc('2027-03-28T04:30', 'Europe/Kyiv')).toISOString()).toBe('2027-03-28T01:30:00.000Z')
    expect(new Date(localToUtc('2027-03-28T02:30', 'Europe/Kyiv')).toISOString()).toBe('2027-03-28T00:30:00.000Z')
  })
})
