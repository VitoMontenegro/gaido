import { describe, expect, it } from 'vitest'
import { businessFormPending, forgetBusinessForm, rememberBusinessForm } from './returnTo'

function memory() {
  const data = new Map<string, string>()
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
    removeItem: (k: string) => void data.delete(k),
  }
}

describe('повернення до форми бізнесу', () => {
  it('памʼятає намір годину й забуває після використання', () => {
    const store = memory()
    expect(businessFormPending(store, 1000)).toBe(false)
    rememberBusinessForm(store, 1000)
    expect(businessFormPending(store, 1000 + 59 * 60_000)).toBe(true)
    expect(businessFormPending(store, 1000 + 61 * 60_000)).toBe(false)
    forgetBusinessForm(store)
    expect(businessFormPending(store, 2000)).toBe(false)
  })
})
