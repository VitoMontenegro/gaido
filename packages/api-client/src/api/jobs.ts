import { api } from './http'
import type { Job, JobQuery, JobSubmit, OwnJob } from './types/jobs'

export const JOBS_PAGE_SIZE = 24

const OWN = '/api/v1/account/provider/jobs'

export function jobQueryString(params: JobQuery & { limit?: number; offset?: number }): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') sp.set(key, String(value))
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

export const jobsApi = {
  list: (params: JobQuery, page: { limit?: number; offset?: number } = {}, signal?: AbortSignal) =>
    api<{ items: Job[]; total: number }>(
      `/api/v1/jobs${jobQueryString({ ...params, limit: page.limit ?? JOBS_PAGE_SIZE, offset: page.offset || undefined })}`,
      { signal },
    ),
  get: (id: number, signal?: AbortSignal) => api<Job>(`/api/v1/jobs/${id}`, { signal }),
}

export const ownJobsApi = {
  list: () => api<{ items: OwnJob[] }>(OWN),
  get: (id: number) => api<OwnJob>(`${OWN}/${id}`),
  create: (body: JobSubmit) => api<OwnJob>(OWN, { method: 'POST', body: JSON.stringify(body) }),
  update: (id: number, body: JobSubmit) => api<OwnJob>(`${OWN}/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  close: (id: number) => api<OwnJob>(`${OWN}/${id}/close`, { method: 'POST' }),
  extend: (id: number) => api<OwnJob>(`${OWN}/${id}/extend`, { method: 'POST' }),
  remove: (id: number) => api<{ status: string }>(`${OWN}/${id}`, { method: 'DELETE' }),
}
