import { api, requireAccessToken } from './http'
import { buildUploadForm, type UploadFile } from './upload'
import type { ReviewListResponse, ReviewPhotoListResponse } from './types/reviews'

const PAGE_SIZE = 10

export const reviewsApi = {
  list: (params: { excursion_id?: number; guide_id?: number; tour_id?: number; type?: 'tours'; limit?: number; offset?: number }) => {
    const q = new URLSearchParams()
    if (params.excursion_id) q.set('excursion_id', String(params.excursion_id))
    if (params.guide_id) q.set('guide_id', String(params.guide_id))
    if (params.tour_id) q.set('tour_id', String(params.tour_id))
    if (params.type) q.set('type', params.type)
    q.set('limit', String(params.limit ?? PAGE_SIZE))
    q.set('offset', String(params.offset ?? 0))
    return api<ReviewListResponse>(`/api/v1/reviews?${q}`)
  },

  listPhotos: (params: { excursion_id?: number; guide_id?: number; tour_id?: number; type?: 'tours'; limit?: number; offset?: number }) => {
    const q = new URLSearchParams()
    if (params.excursion_id) q.set('excursion_id', String(params.excursion_id))
    if (params.guide_id) q.set('guide_id', String(params.guide_id))
    if (params.tour_id) q.set('tour_id', String(params.tour_id))
    if (params.type) q.set('type', params.type)
    q.set('limit', String(params.limit ?? PAGE_SIZE))
    q.set('offset', String(params.offset ?? 0))
    return api<ReviewPhotoListResponse>(`/api/v1/reviews/photos?${q}`)
  },

  uploadPhoto: (file: File | UploadFile) => {
    requireAccessToken()
    return api<{ public_key: string }>('/api/v1/reviews/photos', { method: 'POST', body: buildUploadForm(file) })
  },

  create: (body: { excursion_id?: number; tour_id?: number; rating: number; text: string; photos?: string[] }) => {
    requireAccessToken()
    return api('/api/v1/reviews', { method: 'POST', body: JSON.stringify(body) })
  },

  addComment: (reviewId: number, text: string) => {
    requireAccessToken()
    return api(`/api/v1/reviews/${reviewId}/comments`, { method: 'POST', body: JSON.stringify({ text }) })
  },

  dispute: (reviewId: number, text: string) => {
    requireAccessToken()
    return api(`/api/v1/reviews/${reviewId}/dispute`, { method: 'POST', body: JSON.stringify({ text }) })
  },
}

export type FavoriteRef = { target_type: string; target_id: number }

export const favoritesApi = {
  list: () => {
    requireAccessToken()
    return api<{ items: import('./types/catalog').FavoriteItem[] }>('/api/v1/favorites')
  },
  toggle: (body: FavoriteRef) => {
    requireAccessToken()
    return api<{ favorited: boolean }>('/api/v1/favorites', { method: 'POST', body: JSON.stringify(body) })
  },
  importGuest: (items: FavoriteRef[]) => {
    requireAccessToken()
    return api<{ items: import('./types/catalog').FavoriteItem[] }>('/api/v1/favorites/import', {
      method: 'POST',
      body: JSON.stringify({ items }),
    })
  },
  resolve: (items: FavoriteRef[]) =>
    api<{ items: import('./types/catalog').FavoriteItem[] }>('/api/v1/favorites/resolve', {
      method: 'POST',
      body: JSON.stringify({ items }),
    }),
}

export { PAGE_SIZE as REVIEWS_PAGE_SIZE }
