import { ApiClientError } from '@gaido/api-client/api/http'
import type { ProviderAccount, PublicProvider } from '@gaido/api-client/api/types/discover'
import { describe, expect, it } from 'vitest'
import { businessFieldErrors, businessFormValues, firstErrorField, submitErrorMessage } from './businessForm'

const profile = {
  display_name: 'Салон',
  about: 'Опис',
  phone: '+4930111222',
  telegram: '@nick',
  primary_city_id: 3,
} as PublicProvider

describe('businessFormValues', () => {
  it('бере з кабінету все, що відправка могла б стерти', () => {
    const values = businessFormValues({
      profile,
      category: { slug: 'beauty', name: 'Краса' },
      city_id: 5,
      formats: ['on_site', 'online'],
      photos: ['a.jpg', 'b.jpg'],
    })
    expect(values).toMatchObject({
      name: 'Салон',
      category: 'beauty',
      city_id: 5,
      description: 'Опис',
      phone: '+4930111222',
      telegram: '@nick',
      formats: ['on_site', 'online'],
      photos: ['a.jpg', 'b.jpg'],
    })
  })

  it('заповнюється з чернетки перевізника без ролі автора', () => {
    const account: ProviderAccount = { profile: null, draft: { profile, formats: [], photos: [] } }
    expect(businessFormValues(account)).toMatchObject({ phone: '+4930111222', city_id: 3, formats: ['on_site'] })
  })

  it('новому авторові пропонує лише імʼя', () => {
    const values = businessFormValues({ profile: null, identity_hint: { display_name: 'Олена', website_slug: '' } })
    expect(values).toMatchObject({ name: 'Олена', phone: '', city_id: null, photos: [] })
  })
})

describe('помилки відправки', () => {
  const invalid = new ApiClientError('VALIDATION_ERROR', 'Некоректний e-mail', '', {
    fields: [
      { field: 'email', message: 'Некоректний e-mail' },
      { field: 'name', message: 'Вкажіть назву' },
      { field: 'unknown', message: 'x' },
    ],
  })

  it('розкладає за полями й знаходить першу в порядку форми', () => {
    const errors = businessFieldErrors(invalid)
    expect(errors).toEqual({ email: 'Некоректний e-mail', name: 'Вкажіть назву' })
    expect(firstErrorField(errors)).toBe('name')
    expect(submitErrorMessage(invalid)).toBe('Перевірте позначені поля.')
  })

  it('пояснює відмови українською', () => {
    for (const code of ['PROVIDER_BLOCKED', 'ROLE_REVOKED', 'RATE_LIMITED', 'TURNSTILE_FAILED', 'TURNSTILE_UNAVAILABLE']) {
      expect(submitErrorMessage(new ApiClientError(code, 'Too many requests'))).toMatch(/[а-яіїє]/i)
    }
    expect(submitErrorMessage(new TypeError('Failed to fetch'))).toMatch(/інтернет/)
  })
})
