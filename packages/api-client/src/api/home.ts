import { api, ApiClientError } from './http'
import { buildUploadForm, type UploadFile } from './upload'
import type {
  BannerPage,
  HomeImage,
  HomeConflict,
  HomeDraft,
  HomeFeed,
  HomeFieldError,
  HomePageContent,
  HomePagePayload,
  HomeSettings,
  HomeVersion,
} from './types/home'

const ADMIN = '/api/v1/admin/home'

export const homeApi = {
  banner: (page: Exclude<BannerPage, 'home'>) => api<HomeImage>(`/api/v1/home/banners/${page}`),
  page: () => api<HomePagePayload>('/api/v1/home'),
  /** Записи підбірок і відгуки для блоків опублікованої головної. */
  feed: () => api<HomeFeed>('/api/v1/home/feed'),
}

export function pageEditorApi(page: BannerPage) {
  const base = page === 'home' ? ADMIN : `${ADMIN}/banners/${page}`
  return {
    draft: () => api<HomeDraft>(`${base}/draft`),
    saveDraft: (revision: number, content: HomePageContent) =>
      api<HomeDraft>(`${base}/draft`, { method: 'PUT', body: JSON.stringify({ revision, content }) }),
    publish: (revision: number) =>
      api<HomeDraft>(`${base}/publish`, { method: 'POST', body: JSON.stringify({ revision }) }),
    versions: () => api<{ items: HomeVersion[] }>(`${base}/versions`),
    /** Копіює версію в чернетку. Сайт зміниться лише після publish. */
    restore: (id: number, revision: number) =>
      api<HomeDraft>(`${base}/versions/${id}/restore`, { method: 'POST', body: JSON.stringify({ revision }) }),
  }
}

export const homeAdminApi = {
  ...pageEditorApi('home'),
  /** Та сама стрічка, що homeApi.feed, але за збереженою чернеткою. */
  feed: () => api<HomeFeed>(`${ADMIN}/feed`),
  /** Фото головної: сервер зберігає файл без змін і без позначки в кутку. */
  uploadPhoto: (file: UploadFile) =>
    api<{ public_key: string }>(`${ADMIN}/media`, { method: 'POST', body: buildUploadForm(file) }),
  settings: () => api<HomeSettings>(`${ADMIN}/settings`),
  saveSettings: (body: HomeSettings) =>
    api<HomeSettings>(`${ADMIN}/settings`, { method: 'PUT', body: JSON.stringify(body) }),
}

/** Помилки полів із відповіді 422 HOME_INVALID. */
export function getHomeFieldErrors(error: unknown): HomeFieldError[] {
  if (!(error instanceof ApiClientError) || error.code !== 'HOME_INVALID') return []
  const errors = (error.details as { errors?: HomeFieldError[] } | undefined)?.errors
  return Array.isArray(errors) ? errors : []
}

/** Хто змінив головну раніше за вас; null — помилка не про конфлікт правок. */
export function getHomeConflict(error: unknown): HomeConflict | null {
  if (!(error instanceof ApiClientError) || error.code !== 'REVISION_CONFLICT') return null
  return (error.details as HomeConflict | undefined) ?? null
}
