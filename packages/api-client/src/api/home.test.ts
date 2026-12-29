import { afterEach, describe, expect, it, vi } from 'vitest'
import { getHomeConflict, getHomeFieldErrors, homeAdminApi, homeApi } from './home'
import { ApiClientError } from './http'
import type { HomeBlock, HomeFeedCollection, HomePageContent } from './types/home'

afterEach(() => vi.unstubAllGlobals())

describe('homeAdminApi', () => {
  it('sends the revision with the draft and with a restore', async () => {
    const fetchMock = vi.fn(async (_url: string, _init: RequestInit) => new Response('{}', { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)
    const content = { blocks: [] } as unknown as HomePageContent
    await homeAdminApi.saveDraft(3, content)
    await homeAdminApi.restore(7, 4)
    const calls = fetchMock.mock.calls.map(([url, init]) => [url, init.method, JSON.parse(String(init.body))])
    expect(calls).toEqual([
      ['/api/v1/admin/home/draft', 'PUT', { revision: 3, content }],
      ['/api/v1/admin/home/versions/7/restore', 'POST', { revision: 4 }],
    ])
  })
})

describe('home errors', () => {
  it('reads field errors and conflicts only from their own codes', () => {
    const field = { block_id: 'tiles', block_type: 'tiles', item_id: 'tours', field: 'url', code: 'required', message: 'm' }
    const invalid = new ApiClientError('HOME_INVALID', 'm', undefined, { errors: [field] })
    const conflict = new ApiClientError('REVISION_CONFLICT', 'm', undefined, { revision: 2, author: 'A', updated_at: '' })
    expect(getHomeFieldErrors(invalid)).toEqual([field])
    expect(getHomeFieldErrors(conflict)).toEqual([])
    expect(getHomeConflict(conflict)?.revision).toBe(2)
    expect(getHomeConflict(invalid)).toBeNull()
  })
})

it('narrows block data by type', () => {
  const read = (b: HomeBlock) => (b.type === 'quote' ? b.data.text : b.id)
  expect(read({ id: 'quote', type: 'quote', visible: true, data: { background: 'mint', text: 'т' } })).toBe('т')
})

it('loads the feed and narrows cards by source', async () => {
  const collections: HomeFeedCollection[] = [
    { id: 'routes', source: 'routes', failed: false, items: [{ id: 1, url: '/vezu/rides/1', title: 'Київ → Варшава', from: 'Київ', to: 'Варшава', carrier: 'Т', vehicle_type: 'bus', vehicle_label: 'Автобус' }] },
  ]
  const fetchMock = vi.fn(async (_url: string) => new Response(JSON.stringify({ collections, reviews: null }), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  const feed = await homeApi.feed()
  expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/home/feed')
  const labels = feed.collections.flatMap((c) => (c.source === 'routes' ? c.items.map((i) => i.vehicle_label) : []))
  expect(labels).toEqual(['Автобус'])
})
