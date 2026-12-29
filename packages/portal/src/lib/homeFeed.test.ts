import { describe, expect, it } from 'vitest'
import { formatDays, formatPriceFrom } from './homeFeed'

const plain = (value: string | null) => value?.replace(/\s/g, ' ')

describe('картки головної', () => {
  it('ціна зі знаком валюти', () => {
    expect(plain(formatPriceFrom({ amount: 200, currency: 'EUR' }))).toBe('від 200 €')
    expect(plain(formatPriceFrom({ amount: 4800, currency: 'UAH' }))).toBe('від 4 800 ₴')
    expect(formatPriceFrom(null)).toBeNull()
  })

  it('невідомий код валюти не ламає картку', () => {
    expect(plain(formatPriceFrom({ amount: 5, currency: '' }))).toBe('від 5')
  })

  it('дні відмінюються', () => {
    expect([1, 3, 5, 11, 21, 22].map(formatDays)).toEqual(['1 день', '3 дні', '5 днів', '11 днів', '21 день', '22 дні'])
    expect(formatDays(0)).toBe('')
  })
})
