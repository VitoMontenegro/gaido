import { describe, expect, it } from 'vitest'
import { ApiClientError } from '@gaido/api-client/api/http'
import type { OwnJob } from '@gaido/api-client/api/types/jobs'
import {
  firstJobErrorField,
  jobErrorMessage,
  jobFieldErrors,
  jobFormValues,
  jobIdFromRef,
  jobListHref,
  jobPath,
  jobPlace,
  jobSubmitBody,
} from './jobs'

describe('job address', () => {
  it('takes the id after the last hyphen', () => {
    expect(jobIdFromRef('volonter-koordynator-5')).toBe(5)
    expect(jobIdFromRef('smm-2-0-12')).toBe(12)
    expect(jobIdFromRef('7')).toBe(7)
    for (const bad of ['', 'perukar', 'perukar-', 'perukar-0', 'perukar5', 'perukar-5x']) expect(jobIdFromRef(bad)).toBe(0)
  })

  it('builds page and filter addresses', () => {
    expect(jobPath({ id: 5, slug: 'perukar' })).toBe('/vakansii/perukar-5')
    expect(jobListHref({ category: '', city: '' })).toBe('/vakansii')
    expect(jobListHref({ category: 'beauty', city: 'berlin' })).toBe('/vakansii?category=beauty&city=berlin')
  })
})

describe('job form', () => {
  const job = {
    title: 'Перукар',
    category: { slug: 'beauty', name: 'Краса' },
    work_format: 'office',
    city_id: 4,
    description: 'Опис',
    requirements: '',
    conditions: '',
    schedule_text: '',
    salary_text: '',
    language: 'uk',
    contact_text: '',
    contact_url: '',
  } as OwnJob

  it('keeps every saved value and omits an unchanged term', () => {
    const values = jobFormValues(job)
    expect(values).toMatchObject({ category: 'beauty', city_id: 4, language: 'Українська' })
    expect(jobSubmitBody(values)).not.toHaveProperty('term_days')
    expect(jobSubmitBody({ ...values, term_days: 14 }).term_days).toBe(14)
  })

  it('sends the candidate country only for remote work and shows it', () => {
    const values = { ...jobFormValues(job), country_id: 7 }
    expect(jobSubmitBody(values).country_id).toBeNull()
    expect(jobSubmitBody({ ...values, work_format: 'remote' }).country_id).toBe(7)
    expect(jobPlace({ city_name: '', work_format: 'remote', country_name: 'Польща' })).toBe('Віддалено · кандидати з країни: Польща')
    expect(jobPlace({ city_name: 'Берлін', work_format: 'office', country_name: 'Польща' })).toBe('Берлін · На місці')
  })

  it('maps field errors in form order', () => {
    const error = new ApiClientError('VALIDATION_ERROR', 'x', undefined, {
      fields: [
        { field: 'city_id', message: 'Місто' },
        { field: 'title', message: 'Посада' },
        { field: 'unknown', message: '?' },
      ],
    })
    expect(jobFieldErrors(error)).toEqual({ city_id: 'Місто', title: 'Посада' })
    expect(firstJobErrorField(jobFieldErrors(error))).toBe('title')
    expect(jobErrorMessage(error)).toBe('Перевірте позначені поля.')
    expect(jobErrorMessage(new ApiClientError('PROVIDER_REQUIRED', 'x'))).toBe('Спочатку додайте свій бізнес у каталог.')
  })
})
