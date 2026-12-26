import { afterEach, describe, expect, it, vi } from 'vitest'
import { businessesApi, businessQueryString } from './businesses'
import { seoApi } from './seo'

function mockFetch() {
  const fetchMock = vi.fn(async (..._args: unknown[]) => new Response(JSON.stringify({ items: [], total: 0 }), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  return () => String(fetchMock.mock.calls[0]?.[0])
}

describe('businessesApi', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('skips empty params and keeps zero coordinates', () => {
    expect(businessQueryString({ category: 'beauty', q: '', city: undefined, lat: 0, lng: 0 })).toBe('?category=beauty&lat=0&lng=0')
    expect(businessQueryString({})).toBe('')
  })

  it('requests a page with limit and offset', async () => {
    const url = mockFetch()
    await businessesApi.list({ city: 'berlin', verified: '1' }, { offset: 24 })
    expect(url()).toBe('/api/v1/businesses?city=berlin&verified=1&limit=24&offset=24')
  })

  it('encodes the page path', async () => {
    const url = mockFetch()
    await seoApi.pageMeta('/servis/beauty', 'localhost')
    expect(url()).toBe('/api/v1/seo/page-meta?path=%2Fservis%2Fbeauty&host=localhost')
  })
})
