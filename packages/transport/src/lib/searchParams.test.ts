import { describe, expect, it } from 'vitest'
import { buildSearch, parseSearch, ridePath, validateSearch } from './searchParams'

const parse = (query: string) => parseSearch(new URLSearchParams(query))

describe('searchParams', () => {
  it('зберігає всі умови в адресі', () => {
    const query =
      'from_city_id=1&to_city_id=2&date=2027-01-16&passengers=3&depart_from=06%3A00&depart_to=12%3A00&transfers=direct&provider_id=7&sort=price'
    expect(buildSearch(parse(query)).toString()).toBe(query)
  })

  it('не пише значення за замовчуванням і відкидає некоректні', () => {
    const state = parse('from_city_id=x&passengers=0&sort=departure&transfers=any&depart_from=25:00&date=16.01.2027')
    expect(buildSearch(state).toString()).toBe('')
  })

  it('читає дату зі старого посилання', () => {
    expect(parse('date_from=2027-01-16').date).toBe('2027-01-16')
  })

  it('перевіряє міста та дату', () => {
    expect(validateSearch(parse('from_city_id=1&to_city_id=1&date=2027-01-10'), '2027-01-16')).toEqual({
      to_city_id: 'Міста відправлення та прибуття мають відрізнятися',
      date: 'Ця дата вже минула. Оберіть іншу',
    })
    expect(validateSearch(parse('from_city_id=1&to_city_id=2&date=2027-01-15'), '2027-01-16')).toEqual({})
    expect(Object.keys(validateSearch(parse(''), '2027-01-16'))).toEqual(['from_city_id', 'to_city_id', 'date'])
  })

  it('веде на маршрут з обраною ділянкою', () => {
    const item = { ride_id: 5, segment: { from_stop_id: 11, to_stop_id: 13 } }
    expect(ridePath(item, 1)).toBe('/rides/5?fromStop=11&toStop=13')
    expect(ridePath(item, 2)).toBe('/rides/5?fromStop=11&toStop=13&passengers=2')
  })
})
