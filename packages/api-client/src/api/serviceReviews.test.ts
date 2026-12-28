import { afterEach, describe, expect, it, vi } from 'vitest'
import { adminApi } from './admin'
import { serviceReviewsApi } from './discover'

function mockFetch() {
  const fetchMock = vi.fn(async (..._args: unknown[]) => new Response(JSON.stringify({ items: [], total: 0 }), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  return () => {
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit | undefined]
    return [init?.method ?? 'GET', String(url), init?.body ? JSON.parse(String(init.body)) : undefined]
  }
}

describe('service reviews', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('lists public and own reviews', async () => {
    let call = mockFetch()
    await serviceReviewsApi.list({ limit: 3, offset: 0 })
    expect(call()).toEqual(['GET', '/api/v1/services/reviews?limit=3&offset=0', undefined])
    call = mockFetch()
    await serviceReviewsApi.mine({ provider_id: 7 })
    expect(call()).toEqual(['GET', '/api/v1/account/services/reviews?provider_id=7', undefined])
  })

  it('sends a review', async () => {
    const call = mockFetch()
    const body = { target_type: 'provider', target_id: 7, rating: 5, body: 'Дуже задоволені' } as const
    await serviceReviewsApi.save(body)
    expect(call()).toEqual(['POST', '/api/v1/platform-reviews', body])
  })

  it('moderates reviews', async () => {
    let call = mockFetch()
    await adminApi.modServiceReviews({ status: 'PENDING', limit: 20, offset: 0 })
    expect(call()).toEqual(['GET', '/api/v1/moderator/services/reviews?limit=20&offset=0&status=PENDING', undefined])
    call = mockFetch()
    await adminApi.publishServiceReview(4, 2)
    expect(call()).toEqual(['POST', '/api/v1/moderator/services/reviews/4/publish', { revision: 2 }])
    call = mockFetch()
    await adminApi.rejectServiceReview(4, 'Реклама')
    expect(call()).toEqual(['POST', '/api/v1/moderator/services/reviews/4/reject', { reason: 'Реклама' }])
  })
})
