import { api } from './http'
import type { ArticleListItem } from './client'

export type InfoCategoryDef = {
  slug: string
  title: string
  description: string
}

export type InfoArticle = {
  id: number
  slug: string
  title: string
  excerpt: string
  body_html?: string
  cover_image_url: string
  info_category: string
  country_id?: number | null
  country_name?: string
  country_slug?: string
  source_url?: string
  source_name?: string
  verified_at?: string | null
  requires_official_check: boolean
  published_at?: string | null
  updated_at: string
}

export type ArticleCityBrief = {
  id: number
  slug: string
  name: string
}

export const infoApi = {
  cityArticles: (citySlug: string, limit = 6) =>
    api<{ items: ArticleListItem[] }>(`/api/v1/cities/${encodeURIComponent(citySlug)}/articles?limit=${limit}`),
  articleCities: (articleSlug: string) =>
    api<{ items: ArticleCityBrief[] }>(`/api/v1/articles/${encodeURIComponent(articleSlug)}/cities`),
  setArticleCities: (articleId: number, city_ids: number[]) =>
    api<{ status: string }>(`/api/v1/admin/articles/${articleId}/cities`, {
      method: 'PUT',
      body: JSON.stringify({ city_ids }),
    }),
  list: (params: { category?: string; country?: string; q?: string; limit?: number; offset?: number } = {}) => {
    const sp = new URLSearchParams()
    if (params.category) sp.set('category', params.category)
    if (params.country) sp.set('country', params.country)
    if (params.q) sp.set('q', params.q)
    if (params.limit) sp.set('limit', String(params.limit))
    if (params.offset) sp.set('offset', String(params.offset))
    const q = sp.toString()
    return api<{ items: InfoArticle[]; categories: InfoCategoryDef[] }>(`/api/v1/info${q ? `?${q}` : ''}`)
  },
  get: (slug: string) => api<InfoArticle>(`/api/v1/info/${encodeURIComponent(slug)}`),
  saveMeta: (
    articleId: number,
    body: {
      kind: 'journal' | 'news' | 'info'
      info_category: string
      country_id?: number | null
      source_url?: string
      source_name?: string
      requires_official_check?: boolean
      mark_verified_now?: boolean
    },
  ) =>
    api<{ status: string }>(`/api/v1/admin/articles/${articleId}/info-meta`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
}
