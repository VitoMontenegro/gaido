import { describe, expect, it } from 'vitest'
import { ApiClientError } from '@gaido/api-client/api/http'
import {
  classifiedErrorMessage,
  classifiedFieldErrors,
  classifiedIdFromRef,
  classifiedPath,
  classifiedSubmitBody,
  forumHref,
  newClassifiedValues,
  priceLabel,
  readForumState,
  rubricFromSlug,
} from './classifieds'

describe('classified addresses', () => {
  it('maps rubrics to slugs and back', () => {
    expect(rubricFromSlug('daruiu')).toBe('give')
    expect(rubricFromSlug('pravyla')).toBeUndefined()
  })

  it('finds the id after the last hyphen', () => {
    expect(classifiedPath({ id: 3, slug: 'dytiachyy-vizok' })).toBe('/forum/ogoloshennia/dytiachyy-vizok-3')
    expect(classifiedIdFromRef('vizok-2-15')).toBe(15)
    expect(classifiedIdFromRef('vizok')).toBe(0)
  })

  it('keeps the whole list state in the address', () => {
    const state = readForumState('sell', new URLSearchParams('category=kids&city=berlin&q=+візок+'))
    expect(forumHref(state)).toBe('/forum/prodam?category=kids&city=berlin&q=%D0%B2%D1%96%D0%B7%D0%BE%D0%BA')
    expect(forumHref({})).toBe('/forum')
  })
})

describe('price', () => {
  it('is free for gifts, absent for searches', () => {
    expect(priceLabel({ rubric: 'give', price: null, currency: null })).toBe('Безкоштовно')
    expect(priceLabel({ rubric: 'seek', price: null, currency: null })).toBe('')
    expect(priceLabel({ rubric: 'sell', price: 120.5, currency: 'EUR' })).toContain('120,50')
  })

  it('is sent only for sales and accepts a comma', () => {
    const values = { ...newClassifiedValues('sell'), price: '1 200,5' }
    expect(classifiedSubmitBody(values).price).toBe(1200.5)
    expect(classifiedSubmitBody({ ...values, rubric: 'give' })).toMatchObject({ price: null, currency: '' })
    expect(classifiedSubmitBody({ ...values, price: 'abc' }).price).toBeNull()
  })
})

describe('errors', () => {
  it('puts server messages next to fields', () => {
    const error = new ApiClientError('VALIDATION_ERROR', 'Validation failed', undefined, {
      fields: [{ field: 'title', message: 'Вкажіть заголовок' }],
    })
    expect(classifiedFieldErrors(error)).toEqual({ title: 'Вкажіть заголовок' })
    expect(classifiedErrorMessage(error)).toBe('Перевірте позначені поля.')
  })

  it('says when the daily limit resets', () => {
    const error = new ApiClientError('CLASSIFIED_DAILY_LIMIT', 'limit', undefined, { retry_at: '2026-12-28T10:30:00Z' })
    expect(classifiedErrorMessage(error)).toMatch(/Нове можна буде додати 28 грудня/)
  })
})
