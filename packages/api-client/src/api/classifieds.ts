import { api } from './http'
import type {
  Classified,
  ClassifiedCategory,
  ClassifiedQuery,
  ClassifiedRecommendation,
  ClassifiedRubric,
  ClassifiedStatus,
  ClassifiedSubmit,
  ModeratedClassified,
  OwnClassified,
} from './types/classifieds'
import { buildUploadForm, type UploadFile } from './upload'

export const CLASSIFIEDS_PAGE_SIZE = 24
export const COMPLAINT_REASON_MIN = 3
export const COMPLAINT_REASON_MAX = 1000

const OWN = '/api/v1/account/classifieds'

function queryString(params: Record<string, string | number | undefined>): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '' && value !== 0) sp.set(key, String(value))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export const classifiedsApi = {
  categories: () => api<{ items: ClassifiedCategory[] }>('/api/v1/classifieds/categories'),
  list: (params: ClassifiedQuery, page: { limit?: number; offset?: number } = {}, signal?: AbortSignal) =>
    api<{ items: Classified[]; total: number }>(
      `/api/v1/classifieds${queryString({ ...params, limit: page.limit ?? CLASSIFIEDS_PAGE_SIZE, offset: page.offset })}`,
      { signal },
    ),
  get: (id: number, signal?: AbortSignal) => api<Classified>(`/api/v1/classifieds/${id}`, { signal }),
  recommend: (id: number, on: boolean) =>
    api<ClassifiedRecommendation>(`/api/v1/classifieds/${id}/recommendation`, { method: on ? 'PUT' : 'DELETE' }),
}

export const ownClassifiedsApi = {
  list: () => api<{ items: OwnClassified[] }>(OWN),
  get: (id: number) => api<OwnClassified>(`${OWN}/${id}`),
  create: (body: ClassifiedSubmit) => api<OwnClassified>(OWN, { method: 'POST', body: JSON.stringify(body) }),
  update: (id: number, body: ClassifiedSubmit) =>
    api<OwnClassified>(`${OWN}/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  withdraw: (id: number) => api<OwnClassified>(`${OWN}/${id}/withdraw`, { method: 'POST' }),
  extend: (id: number) => api<OwnClassified>(`${OWN}/${id}/extend`, { method: 'POST' }),
  remove: (id: number) => api<{ status: string }>(`${OWN}/${id}`, { method: 'DELETE' }),
  uploadPhoto: (file: UploadFile) => api<{ public_key: string }>(`${OWN}/media`, { method: 'POST', body: buildUploadForm(file) }),
}

export const complaintsApi = {
  create: (body: { target_type: 'classified' | 'job' | 'provider'; target_id: number; reason: string }) =>
    api<{ id: number; status: string }>('/api/v1/complaints', { method: 'POST', body: JSON.stringify(body) }),
}

export const MODERATION_PAGE_SIZE = 20

/** Межі причини відхилення чи зняття; такі самі на сервері. */
export const REFUSAL_REASON_MIN = 3
export const REFUSAL_REASON_MAX = 500

const MODERATION = '/api/v1/moderator/classifieds'

export type ModerationQuery = {
  status?: ClassifiedStatus
  rubric?: ClassifiedRubric
  q?: string
  limit?: number
  offset?: number
}

/** Модерація: маршрути спільні для модератора й адміна. */
export const classifiedModerationApi = {
  list: (params: ModerationQuery, signal?: AbortSignal) => {
    const sp = new URLSearchParams()
    for (const [key, value] of Object.entries(params)) {
      if (value !== undefined && value !== '' && value !== 0) sp.set(key, String(value))
    }
    const query = sp.toString()
    return api<{ items: ModeratedClassified[]; total: number }>(query ? `${MODERATION}?${query}` : MODERATION, { signal })
  },
  get: (id: number, signal?: AbortSignal) => api<ModeratedClassified>(`${MODERATION}/${id}`, { signal }),
  publish: (id: number, revision: number) =>
    api<ModeratedClassified>(`${MODERATION}/${id}/publish`, { method: 'POST', body: JSON.stringify({ revision }) }),
  reject: (id: number, reason: string) =>
    api<ModeratedClassified>(`${MODERATION}/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) }),
  unpublish: (id: number, reason: string) =>
    api<ModeratedClassified>(`${MODERATION}/${id}/unpublish`, { method: 'POST', body: JSON.stringify({ reason }) }),
}
