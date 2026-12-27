import { afterEach, describe, expect, it, vi } from 'vitest'
import { classifiedModerationApi, classifiedsApi, complaintsApi, ownClassifiedsApi } from './classifieds'

describe('classified moderation api', () => {
  afterEach(() => vi.unstubAllGlobals())

  const stubFetch = () => {
    const fetch = vi.fn(async () => new Response('{}', { status: 200 }))
    vi.stubGlobal('fetch', fetch)
    return fetch
  }

  it('sends only filled filters', async () => {
    const fetch = stubFetch()
    await classifiedModerationApi.list({ status: 'pending', q: '', rubric: undefined, limit: 20, offset: 0 })
    await classifiedModerationApi.list({})
    expect(fetch).toHaveBeenNthCalledWith(1, '/api/v1/moderator/classifieds?status=pending&limit=20', expect.anything())
    expect(fetch).toHaveBeenNthCalledWith(2, '/api/v1/moderator/classifieds', expect.anything())
  })

  it('publishes the viewed revision and sends the refusal reason', async () => {
    const fetch = stubFetch()
    await classifiedModerationApi.publish(7, 3)
    await classifiedModerationApi.unpublish(7, 'Заборонений товар')
    expect(fetch).toHaveBeenNthCalledWith(
      1,
      '/api/v1/moderator/classifieds/7/publish',
      expect.objectContaining({ method: 'POST', body: '{"revision":3}' }),
    )
    expect(fetch).toHaveBeenNthCalledWith(
      2,
      '/api/v1/moderator/classifieds/7/unpublish',
      expect.objectContaining({ method: 'POST', body: '{"reason":"Заборонений товар"}' }),
    )
  })

  it('builds the public list address and toggles the recommendation by method', async () => {
    const fetch = stubFetch()
    await classifiedsApi.list({ rubric: 'give', category: '', city: 'berlin' }, { offset: 0 })
    await classifiedsApi.recommend(3, true)
    await classifiedsApi.recommend(3, false)
    expect(fetch).toHaveBeenNthCalledWith(1, '/api/v1/classifieds?rubric=give&city=berlin&limit=24', expect.anything())
    expect(fetch).toHaveBeenNthCalledWith(2, '/api/v1/classifieds/3/recommendation', expect.objectContaining({ method: 'PUT' }))
    expect(fetch).toHaveBeenNthCalledWith(3, '/api/v1/classifieds/3/recommendation', expect.objectContaining({ method: 'DELETE' }))
  })

  it('calls the author and complaint routes', async () => {
    const fetch = stubFetch()
    await ownClassifiedsApi.extend(5)
    await complaintsApi.create({ target_type: 'classified', target_id: 5, reason: 'Шахрайство' })
    expect(fetch).toHaveBeenNthCalledWith(1, '/api/v1/account/classifieds/5/extend', expect.objectContaining({ method: 'POST' }))
    expect(fetch).toHaveBeenNthCalledWith(
      2,
      '/api/v1/complaints',
      expect.objectContaining({ body: '{"target_type":"classified","target_id":5,"reason":"Шахрайство"}' }),
    )
  })
})
