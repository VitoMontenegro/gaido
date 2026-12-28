import { api } from './http'
import { buildUploadForm } from './upload'
import type {
  CarrierAccount,
  CarrierDocuments,
  CarrierDocumentType,
  CarrierProfile,
  CarrierProfileInput,
  CarrierVehicleInput,
} from './types/carrier'

function qs(params: Record<string, string | number | undefined | boolean>) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') sp.set(k, String(v))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export const carrierApi = {
  list: (params: Record<string, string | number | undefined | boolean> = {}) =>
    api<{ items: CarrierProfile[]; total: number }>(`/api/v1/carriers${qs(params)}`),
  get: (slug: string) => api<CarrierProfile>(`/api/v1/carriers/${slug}`),
  account: () => api<CarrierAccount>('/api/v1/account/carrier'),
  saveProfile: (body: CarrierProfileInput) =>
    api<{ status: string }>('/api/v1/account/carrier/profile', {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  createVehicle: (body: CarrierVehicleInput) =>
    api<{ id: number }>('/api/v1/account/carrier/vehicles', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  updateVehicle: (id: number, body: CarrierVehicleInput) =>
    api<{ status: string }>(`/api/v1/account/carrier/vehicles/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  /** replacementId = 0 — без заміни; тоді на авто не повинно бути майбутніх виїздів. */
  archiveVehicle: (id: number, replacementId = 0) =>
    api<{ status: string }>(`/api/v1/account/carrier/vehicles/${id}/archive`, {
      method: 'POST',
      body: JSON.stringify({ replacement_id: replacementId }),
    }),
  documents: () => api<CarrierDocuments>('/api/v1/account/carrier/documents'),
  uploadDocument: (type: CarrierDocumentType, file: File) =>
    api<CarrierDocuments>(`/api/v1/account/carrier/documents/${type}`, { method: 'PUT', body: buildUploadForm(file) }),
  deleteDocument: (type: CarrierDocumentType) =>
    api<CarrierDocuments>(`/api/v1/account/carrier/documents/${type}`, { method: 'DELETE' }),
}
