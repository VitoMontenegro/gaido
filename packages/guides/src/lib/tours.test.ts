import { describe, expect, it } from 'vitest'
import { daysWord, departureEnd, previewRecurrence } from './tours'

// Ті самі випадки, що й у backend/internal/tour/rules_test.go — щоб розклад на клієнті і сервері збігався.
describe('previewRecurrence', () => {
  const today = '2026-11-29'
  it('weekly', () => {
    expect(previewRecurrence({ start_date: '2026-12-05', frequency: 'weekly', interval: 1, until: '2026-12-31' }, today)).toEqual([
      '2026-12-05',
      '2026-12-12',
      '2026-12-19',
      '2026-12-26',
    ])
  })
  it('every 2 weeks on Sat and Sun', () => {
    expect(
      previewRecurrence({ start_date: '2026-12-05', frequency: 'weekly', interval: 2, weekdays: [6, 0], until: '2026-12-31' }, today),
    ).toEqual(['2026-12-05', '2026-12-06', '2026-12-19', '2026-12-20'])
  })
  it('monthly skips short months', () => {
    expect(previewRecurrence({ start_date: '2027-01-31', frequency: 'monthly', interval: 1, until: '2027-05-31' }, today)).toEqual([
      '2027-01-31',
      '2027-03-31',
      '2027-05-31',
    ])
  })
  it('too many', () => {
    expect(
      previewRecurrence({ start_date: '2026-12-01', frequency: 'weekly', interval: 1, weekdays: [0, 1, 2, 3, 4, 5, 6], until: '2027-12-01' }, today),
    ).toBeNull()
  })
  it('past start gives nothing', () => {
    expect(previewRecurrence({ start_date: '2026-11-01', frequency: 'once', interval: 1 }, today)).toEqual([])
  })
})

describe('dates', () => {
  it('end = start + days - 1', () => {
    expect(departureEnd('2026-12-30', 4)).toBe('2027-01-02')
  })
  it('days word', () => {
    expect([1, 2, 5, 11, 21, 22].map(daysWord)).toEqual(['день', 'дні', 'днів', 'днів', 'день', 'дні'])
  })
})
