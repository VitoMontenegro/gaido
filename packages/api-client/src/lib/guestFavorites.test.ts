import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { clearGuestFavorites, GUEST_FAVORITES_KEY, readGuestFavorites, toggleGuestFavorite } from './guestFavorites'

beforeEach(() => {
  const store = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => store.get(key) ?? null,
    setItem: (key: string, value: string) => void store.set(key, value),
    removeItem: (key: string) => void store.delete(key),
  })
  vi.stubGlobal('window', new EventTarget())
})

afterEach(() => vi.unstubAllGlobals())

describe('guest favorites', () => {
  it('keeps the storage key that guests already have', () => {
    expect(GUEST_FAVORITES_KEY).toBe('gaido_favorites')
  })

  it('removes a business without touching guides and excursions with the same id', () => {
    toggleGuestFavorite({ target_type: 'GUIDE', target_id: 7 })
    toggleGuestFavorite({ target_type: 'EXCURSION', target_id: 7 })
    expect(toggleGuestFavorite({ target_type: 'PROVIDER', target_id: 7 })).toBe(true)
    expect(toggleGuestFavorite({ target_type: 'PROVIDER', target_id: 7 })).toBe(false)
    expect(readGuestFavorites()).toEqual([
      { target_type: 'EXCURSION', target_id: 7 },
      { target_type: 'GUIDE', target_id: 7 },
    ])
    clearGuestFavorites()
    expect(readGuestFavorites()).toEqual([])
  })
})
