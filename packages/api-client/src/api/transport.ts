import { api } from './http'
import type { MyTransportListing, TransportDepartureDetails, TransportDepartureInput, TransportDepartureScope, TransportNoticeSettings, TransportListing, TransportListingInput, TransportPopularRoute, TransportRideStatus, TransportReview, TransportSegmentSearchParams, TransportSegmentSearchResult } from './types/transport'

function qs(params: Record<string, string | number | undefined>) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

function buildUploadForm(file: File) {
  const fd = new FormData()
  fd.append('file', file)
  return fd
}

export const transportApi = {
  search: (params: Record<string, string | number | undefined>) =>
    api<{ items: TransportListing[]; total: number }>(`/api/v1/transport/rides${qs(params)}`),
  /** Пошук ділянок A → B за місцевою датою посадки. */
  searchSegments: (params: TransportSegmentSearchParams) =>
    api<TransportSegmentSearchResult>(`/api/v1/transport/search${qs(params)}`),
  popularRoutes: () => api<{ items: TransportPopularRoute[] }>('/api/v1/transport/popular-routes'),
  reviews: (params: { provider_id?: number; limit?: number; offset?: number } = {}) =>
    api<{ items: TransportReview[]; total: number }>(`/api/v1/transport/reviews${qs(params)}`),
  /** Без зупинок — найближчий виїзд; змінена або недоступна ділянка — помилка 409 SEGMENT_UNAVAILABLE. */
  get: (id: number, trip: { fromStop?: number; toStop?: number; departure_id?: number; passengers?: number } = {}) =>
    api<TransportListing>(`/api/v1/transport/rides/${id}${qs(trip)}`),
  myRides: () => api<{ items: MyTransportListing[] }>('/api/v1/account/transport/rides'),
  create: (body: TransportListingInput) =>
    api<{ id: number; status: TransportRideStatus }>('/api/v1/account/transport/rides', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  update: (id: number, body: TransportListingInput) =>
    api<{ status: TransportRideStatus }>(`/api/v1/account/transport/rides/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  remove: (id: number) =>
    api<{ status: string }>(`/api/v1/account/transport/rides/${id}`, { method: 'DELETE' }),
  /** Бронювання лишаються чинними. */
  unpublish: (id: number) =>
    api<{ status: TransportRideStatus }>(`/api/v1/account/transport/rides/${id}/unpublish`, { method: 'POST' }),
  /** Скасовує й активні бронювання; якщо вони є, без confirm — 409 RIDE_BOOKINGS_CONFIRM. */
  cancel: (id: number, confirm = false) =>
    api<{ status: TransportRideStatus }>(`/api/v1/account/transport/rides/${id}/cancel`, {
      method: 'POST',
      body: JSON.stringify({ confirm_bookings: confirm }),
    }),
  departures: (id: number) =>
    api<{ items: TransportDepartureDetails[] }>(`/api/v1/account/transport/rides/${id}/departures`),
  addDepartures: (id: number, dates: string[]) =>
    api<{ added: number }>(`/api/v1/account/transport/rides/${id}/departures`, { method: 'POST', body: JSON.stringify({ dates }) }),
  updateDeparture: (id: number, departureId: number, body: TransportDepartureInput) =>
    api<{ status: TransportRideStatus }>(`/api/v1/account/transport/rides/${id}/departures/${departureId}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  cancelDeparture: (id: number, departureId: number, scope: TransportDepartureScope, confirm: boolean) =>
    api<{ cancelled: string[] }>(`/api/v1/account/transport/rides/${id}/departures/${departureId}/cancel`, {
      method: 'POST',
      body: JSON.stringify({ scope, confirm_bookings: confirm }),
    }),
  noticeSettings: () => api<TransportNoticeSettings>('/api/v1/account/transport/notification-settings'),
  saveNoticeSettings: (body: TransportNoticeSettings) =>
    api<TransportNoticeSettings>('/api/v1/account/transport/notification-settings', { method: 'PUT', body: JSON.stringify(body) }),
  uploadPhoto: (file: File) =>
    api<{ public_key: string }>('/api/v1/media', { method: 'POST', body: buildUploadForm(file) }),
}
