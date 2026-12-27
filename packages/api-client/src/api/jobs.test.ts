import { afterEach, describe, expect, it, vi } from 'vitest'
import { jobQueryString, jobsApi, ownJobsApi } from './jobs'

describe('jobs api', () => {
  afterEach(() => vi.unstubAllGlobals())

  const stubFetch = () => {
    const fetch = vi.fn(async () => new Response('{}', { status: 200 }))
    vi.stubGlobal('fetch', fetch)
    return fetch
  }

  it('skips empty filters', () => {
    expect(jobQueryString({ category: '', city: undefined })).toBe('')
    expect(jobQueryString({ category: 'beauty', provider: 4 })).toBe('?category=beauty&provider=4')
  })

  it('pages the public list', async () => {
    const fetch = stubFetch()
    await jobsApi.list({ city: 'berlin' }, { offset: 24 })
    expect(fetch).toHaveBeenCalledWith('/api/v1/jobs?city=berlin&limit=24&offset=24', expect.anything())
  })

  it('uses the cabinet routes and methods', async () => {
    const fetch = stubFetch()
    await ownJobsApi.extend(7)
    await ownJobsApi.remove(7)
    expect(fetch).toHaveBeenNthCalledWith(1, '/api/v1/account/provider/jobs/7/extend', expect.objectContaining({ method: 'POST' }))
    expect(fetch).toHaveBeenNthCalledWith(2, '/api/v1/account/provider/jobs/7', expect.objectContaining({ method: 'DELETE' }))
  })
})
