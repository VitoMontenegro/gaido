import { describe, expect, it } from 'vitest'
import { fromIso, mergeDates, toIso, weekdayName, weeklyDates } from './departureDates'

describe('weeklyDates', () => {
  it('понеділки й середи з 1 по 14 лютого 2027 року', () => {
    const dates = weeklyDates('2027-02-01', '2027-02-14', [1, 3])
    expect(dates).toEqual(['2027-02-01', '2027-02-03', '2027-02-08', '2027-02-10'])
    expect(dates.filter((d) => d !== '2027-02-03')).toHaveLength(3)
  })

  it('не губить дні біля переведення годинника і межі року', () => {
    expect(weeklyDates('2027-03-26', '2027-03-30', [7, 1])).toEqual(['2027-03-28', '2027-03-29'])
    expect(weeklyDates('2026-12-30', '2027-01-03', [5])).toEqual(['2027-01-01'])
    expect(weeklyDates('2027-02-10', '2027-02-01', [1])).toEqual([])
    expect(weeklyDates('', '2027-02-01', [1])).toEqual([])
  })
})

describe('дати', () => {
  it('обʼєднує без дублів і за порядком', () => {
    expect(mergeDates(['2027-01-22', '2027-01-15'], ['2027-01-18', '2027-01-15'])).toEqual(['2027-01-15', '2027-01-18', '2027-01-22'])
  })

  it('переводить дату календаря без зсуву', () => {
    expect(toIso(fromIso('2027-01-15'))).toBe('2027-01-15')
    expect(weekdayName('2027-01-18')).toBe('Пн')
  })
})
