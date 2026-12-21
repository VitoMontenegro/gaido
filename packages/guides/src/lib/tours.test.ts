import { describe, expect, it } from 'vitest'
import { countriesCountLabel, daysWord, departureEnd, previewRecurrence, resolveTourCategorySlug, tourCountriesLine } from './tours'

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

describe('tour category aliases', () => {
  it('maps old slugs', () => {
    expect(resolveTourCategorySlug('rizdvyani-novorichni')).toBe('svyatkovi-tury')
    expect(resolveTourCategorySlug('fototury')).toBe('')
    expect(resolveTourCategorySlug('hiking')).toBe('pokhody-velo-sport')
    expect(resolveTourCategorySlug('ekskursiini')).toBe('ekskursiini')
  })
})

describe('tourCountriesLine', () => {
  it('joins up to 4 countries and truncates after', () => {
    expect(tourCountriesLine({ country_name: 'Італія' })).toBe('Італія')
    expect(tourCountriesLine({ countries: [{ id: 1, slug: 'fr', name: 'Франція' }, { id: 2, slug: 'it', name: 'Італія' }, { id: 3, slug: 'ch', name: 'Швейцарія' }] })).toBe(
      'Франція · Італія · Швейцарія',
    )
    expect(
      tourCountriesLine({
        countries: [
          { id: 1, slug: 'a', name: 'A' },
          { id: 2, slug: 'b', name: 'B' },
          { id: 3, slug: 'c', name: 'C' },
          { id: 4, slug: 'd', name: 'D' },
          { id: 5, slug: 'e', name: 'E' },
        ],
      }),
    ).toBe('A · B · C +2')
  })
  it('country count label', () => {
    expect(countriesCountLabel(1)).toBe('1 країна')
    expect(countriesCountLabel(3)).toBe('3 країни')
    expect(countriesCountLabel(5)).toBe('5 країн')
  })
})
