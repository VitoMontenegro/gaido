import { describe, expect, it } from 'vitest'
import { matchOptions, resolveOption } from './suggest'

const options = [
  { key: '1', label: 'Нова Каховка' },
  { key: '2', label: 'Відень', hint: 'Австрія', keywords: 'vienna' },
  { key: '3', label: 'Каховка' },
  { key: '4', label: 'Кінгстон', hint: 'Ямайка' },
  { key: '5', label: 'Кінгстон', hint: 'Острів Норфолк' },
  { key: '6', label: 'Камʼянець' },
]
const labels = (text: string, limit?: number) => matchOptions(options, text, limit).map((o) => o.label)

describe('matchOptions', () => {
  it('puts names that start with the text first', () => {
    expect(labels('ках')).toEqual(['Каховка', 'Нова Каховка'])
  })
  it('ignores case, spaces and the kind of apostrophe', () => {
    expect(labels("  КАМ'ян ")).toEqual(['Камʼянець'])
  })
  it('finds by keywords and respects the limit', () => {
    expect(labels('vien')).toEqual(['Відень'])
    expect(labels('к', 2)).toHaveLength(2)
    expect(labels('  ')).toEqual([])
  })
})

describe('resolveOption', () => {
  it('accepts an exact name or the only match', () => {
    expect(resolveOption(options, 'каховка')?.key).toBe('3')
    expect(resolveOption(options, 'віде')?.key).toBe('2')
  })
  it('does not guess between equal names', () => {
    expect(resolveOption(options, 'Кінгстон')).toBeNull()
    expect(resolveOption(options, 'Атлантида')).toBeNull()
  })
})
