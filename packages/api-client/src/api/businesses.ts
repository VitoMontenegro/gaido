import { api } from './http'
import type { BusinessListItem, BusinessMapPoint, BusinessQuery } from './types/businesses'

export const BUSINESSES_PAGE_SIZE = 24

export function businessQueryString(params: BusinessQuery & { limit?: number; offset?: number }): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') sp.set(key, String(value))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export const businessesApi = {
  list: (params: BusinessQuery, page: { limit?: number; offset?: number } = {}, signal?: AbortSignal) =>
    api<{ items: BusinessListItem[]; total: number }>(
      `/api/v1/businesses${businessQueryString({ ...params, limit: page.limit ?? BUSINESSES_PAGE_SIZE, offset: page.offset || undefined })}`,
      { signal },
    ),
  mapPoints: (params: BusinessQuery, signal?: AbortSignal) =>
    api<{ items: BusinessMapPoint[] }>(`/api/v1/businesses/map-points${businessQueryString(params)}`, { signal }),
}
