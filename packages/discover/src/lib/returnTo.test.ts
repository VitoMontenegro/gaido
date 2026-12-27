import { describe, expect, it } from 'vitest'
import { forgetReturn, pendingReturn, rememberReturn } from './returnTo'

function memory() {
  const data = new Map<string, string>()
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
    removeItem: (k: string) => void data.delete(k),
  }
}

describe('повернення після входу', () => {
  it('памʼятає адресу годину й забуває після використання', () => {
    const store = memory()
    expect(pendingReturn(store, 1000)).toBeNull()
    rememberReturn('/account/ogoloshennia/nove?rubric=give', store, 1000)
    expect(pendingReturn(store, 1000 + 59 * 60_000)).toBe('/account/ogoloshennia/nove?rubric=give')
    expect(pendingReturn(store, 1000 + 61 * 60_000)).toBeNull()
    forgetReturn(store)
    expect(pendingReturn(store, 2000)).toBeNull()
  })

  it('не веде на чужий сайт і не падає на зіпсованому записі', () => {
    const store = memory()
    rememberReturn('//example.com', store, 1000)
    expect(pendingReturn(store, 1000)).toBeNull()
    store.setItem('gaido.servis.return-to', 'не json')
    expect(pendingReturn(store, 1000)).toBeNull()
  })
})
