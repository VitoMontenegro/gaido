import type { TransportReviewStatus } from './transportBooking'
import type { MyTransportListing, TransportReview, TransportRideStatus } from './types/transport'
import { api, apiBlob } from './http'
import type { CarrierDocument, CarrierDocuments } from './types/carrier'
import { buildUploadForm, type UploadFile } from './upload'
import type { SiteContentPayload } from './types/site'
import type { ClassifiedStatus } from './types/classifieds'
import type { OwnServiceReview, ServiceReviewStatus } from './types/discover'

export type AdminGuideDocument = {
  id: number
  type: string
  mime_type: string
  size: number
  filename?: string
}

export type AdminGuide = {
  id: number
  display_name: string
  slug: string
  status: string
  avatar_url: string
  guide_type: string
  type_badge?: string
  catalog_status: string
  created_at?: string
  cities?: string[]
  documents: AdminGuideDocument[]
}

export type AdminUser = {
  id: number
  email: string
  login: string
  first_name: string
  last_name: string
  roles: string[]
  status: string
  created_at: string
}

export type AdminExcursion = {
  id: number
  guide_id: number
  guide_name: string
  title: string
  slug: string
  status: string
  price_from: number | null
  currency: string
  country_name?: string
  country_slug?: string
  created_at?: string
}

export type AdminCarrier = {
  provider_id: number
  display_name: string
  website_slug: string
  carrier_type: string
  status: string
  base_city_id?: number | null
  base_city_name?: string
  phone?: string
  email?: string
  subscription_active?: boolean
  identity_status: string
  ukrainian_status: string
  business_status: string
  documents_status: string
}

/** id є лише в завантаженого документа. */
export type AdminCarrierDocument = CarrierDocument & { id?: number }

export type AdminTransportRide = {
  id: number
  provider_id: number
  provider_name: string
  provider_slug: string
  company_name: string
  driver_names: string
  kind: string
  status: TransportRideStatus
  price_amount: number
  price_currency: string
}

export type AdminReview = {
  id: number
  guide_id: number
  author_id: number
  author_name?: string
  excursion_id: number
  excursion_title?: string
  rating: number
  text: string
  status: string
  dispute?: {
    id: number
    text: string
    status: string
    created_at?: string
  }
}

// Marketplace types
export type AdminProvider = {
  id: number
  user_id: number
  display_name: string
  business_name?: string
  profession?: string
  website_slug: string
  status: string
  rating_avg: number
  rating_count: number
  created_at: string
  updated_at: string
  login: string
  email: string
  roles: string[]
  primary_city_id?: number | null
  primary_city_name?: string
}

export type AdminOffering = {
  id: number
  provider_id: number
  category_id: number
  service_id: number
  title: string
  slug: string
  description: string
  status: string
  has_availability: boolean
  event_at: string | null
  rating_avg: number
  rating_count: number
  created_at: string
  updated_at: string
  provider_name: string
  provider_slug: string
  category_name?: string
  service_name?: string
}

export type AdminComplaint = {
  id: number
  reporter_id: number
  target_type: string
  target_id: number
  reason: string
  status: string
  created_at: string
  reporter_login: string
  reporter_email: string
  /** Лише для classified; null — інший тип або оголошення вже видалено. */
  target: { title: string; slug: string; status: ClassifiedStatus } | null
}

export type MailSettings = {
  enabled: boolean
  host: string
  port: number
  username: string
  from_email: string
  from_name: string
  encryption: 'starttls' | 'tls' | 'none'
  has_password: boolean
  password?: string
}

export type AdminSettings = {
  guide_placement_payments_enabled: boolean
  moderation_enabled: boolean
  body_font: 'roboto' | 'rubik'
  mail: MailSettings
}

export type AdminPaymentRow = {
  id: number
  amount: number
  currency: string
  purpose: string
  status: string
  created_at: string
  payer_name: string
}

export type AdminAnalytics = {
  active_guides: number
  published_excursions: number
  published_reviews: number
  total_users: number
  total_guides: number
  pending_moderation_excursions: number
  draft_excursions: number
  pending_reviews: number
  total_favorites: number
  payments_total: number
  payments_paid: number
  payments_pending: number
  revenue_total: number
  revenue_month: number
  active_subscriptions: number
  featured_guides_active: number
  featured_excursions_active: number
  cities_count: number
  countries_count: number
  total_carriers: number
  published_carriers: number
  pending_carriers: number
  published_rides: number
  pending_rides: number
  transport_bookings: number
  carrier_subscriptions: number
  // Marketplace metrics
  total_providers: number
  published_providers: number
  pending_providers: number
  total_offerings: number
  published_offerings: number
  pending_offerings: number
  total_complaints: number
  pending_complaints: number
  provider_subscriptions: number
  inquiries_total: number
  inquiries_new: number
  inquiries_discussing: number
  inquiries_pending: number
  inquiries_booked: number
  inquiries_done: number
  inquiries_cancelled: number
  inquiry_guides: number
  inquiry_tourists: number
  recent_payments: AdminPaymentRow[]
}

export type DeployInfo = {
  enabled: boolean
  app_slug: string
  git_branch: string
}

export type DeployStatus = {
  status: 'idle' | 'running' | 'success' | 'failed'
  running: boolean
  app: string
  enabled: boolean
  branch: string
  commit: string
  commit_message: string
  started_at: string | null
  finished_at: string | null
  exit_code: number
  duration_sec: number
  log_tail: string
  readyz_ok: boolean
}

export type DeployLogKind = 'deploy' | 'api'

export type DeployLogs = {
  kind: DeployLogKind
  name: string
  lines: number
  total_lines: number
  returned_lines: number
  truncated: boolean
  content: string
}

export type AdminListParams = {
  status?: string
  q?: string
  country_slug?: string
  order?: 'asc' | 'desc'
  limit?: number
  offset?: number
}

export type AdminCountryOption = {
  slug: string
  name: string
}

export type AdminPaged<T> = {
  items: T[]
  total: number
  limit: number
  offset: number
  countries?: AdminCountryOption[]
}

function adminListQuery(params?: AdminListParams): string {
  if (!params) return ''
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === '') continue
    sp.set(key, String(value))
  }
  const q = sp.toString()
  return q ? `?${q}` : ''
}

/** Ролі, які адміністратор може видавати й знімати вручну. */
export type AdminManagedRole = 'ROLE_GUIDE' | 'ROLE_CARRIER' | 'ROLE_PROVIDER'

export type AdminAnalyticsRankingsResponse = {
  days: number
  from: string
  to: string
  summary: {
    country_views: number
    city_views: number
    guide_profile_views: number
    guide_clicks: number
  }
  countries: {
    country_id: number
    country_slug: string
    country_name: string
    views: number
    clicks: number
    unique_sessions: number
    total_actions: number
  }[]
  cities: {
    city_id: number
    city_slug: string
    city_name: string
    country_id: number
    country_name: string
    views: number
    clicks: number
    unique_sessions: number
    total_actions: number
  }[]
  guides: {
    guide_id: number
    display_name: string
    slug: string
    city_name: string
    country_name: string
    profile_views: number
    excursion_views: number
    card_clicks: number
    contact_clicks: number
    inquiries: number
    total_clicks: number
  }[]
}

export type AdminAnalyticsEventRow = {
  id: number
  source: 'catalog' | 'guide'
  event_type: string
  contact_type: string
  created_at: string
  country_id: number
  country_name: string
  country_slug: string
  city_id: number
  city_name: string
  city_slug: string
  guide_id: number
  guide_name: string
  guide_slug: string
  excursion_title: string
  excursion_slug: string
  visitor_country: string
  visitor_city: string
}

export type AdminTransportReview = {
  id: number
  status: TransportReviewStatus
  rating: number
  body: string
  reject_reason: string
  revision: number
  author_name: string
  author_login: string
  carrier_name: string
  carrier_slug: string
  route: TransportReview['route']
  /** null — відгук не підкріплений бронюванням. */
  booking: { id: number; status: string; depart_on: string } | null
  created_at: string
  updated_at: string
}

export type AdminServiceReview = OwnServiceReview & {
  revision: number
  author_name: string
  author_login: string
}

export const adminApi = {
  analytics: () => api<AdminAnalytics>('/api/v1/admin/analytics'),
  analyticsRankings: (days = 28) => api<AdminAnalyticsRankingsResponse>(`/api/v1/admin/analytics/rankings?days=${days}`),
  analyticsEvents: (params: { days?: number; scope?: string; country_id?: number; city_id?: number; guide_id?: number }) => {
    const sp = new URLSearchParams()
    if (params.days) sp.set('days', String(params.days))
    if (params.scope) sp.set('scope', params.scope)
    if (params.country_id) sp.set('country_id', String(params.country_id))
    if (params.city_id) sp.set('city_id', String(params.city_id))
    if (params.guide_id) sp.set('guide_id', String(params.guide_id))
    return api<{ items: AdminAnalyticsEventRow[] }>(`/api/v1/admin/analytics/events?${sp.toString()}`)
  },
  settings: () => api<AdminSettings>('/api/v1/admin/settings'),
  updateSettings: (body: Partial<AdminSettings>) =>
    api<AdminSettings>('/api/v1/admin/settings', { method: 'PUT', body: JSON.stringify(body) }),
  testMail: (to: string) =>
    api<{ status: string }>('/api/v1/admin/settings/test-mail', { method: 'POST', body: JSON.stringify({ to }) }),
  siteContent: () => api<SiteContentPayload>('/api/v1/admin/site-content'),
  saveSiteContent: (body: SiteContentPayload) =>
    api<SiteContentPayload>('/api/v1/admin/site-content', {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  uploadMedia: (file: File | UploadFile) =>
    api<{ public_key: string }>('/api/v1/media', { method: 'POST', body: buildUploadForm(file) }),
  guides: (params?: AdminListParams) =>
    api<AdminPaged<AdminGuide>>(`/api/v1/admin/guides${adminListQuery(params)}`),
  fetchGuideDocument: (id: number) => apiBlob(`/api/v1/admin/guides/documents/${id}`),
  updateGuide: (id: number, body: { avatar_url: string }) =>
    api<AdminGuide>(`/api/v1/admin/guides/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteGuide: (id: number) =>
    api<{ status: string }>(`/api/v1/admin/guides/${id}`, { method: 'DELETE' }),
  users: (params?: AdminListParams) =>
    api<AdminPaged<AdminUser>>(`/api/v1/admin/users${adminListQuery(params)}`),
  deleteUser: (id: number) =>
    api<{ status: string }>(`/api/v1/admin/users/${id}`, { method: 'DELETE' }),
  setUserRole: (id: number, role: AdminManagedRole, enabled: boolean) =>
    api<{ id: number; roles: string[] }>(`/api/v1/admin/users/${id}/roles`, { method: 'PUT', body: JSON.stringify({ role, enabled }) }),
  updateUserLogin: (id: number, login: string) =>
    api<{ status: string; login: string }>(`/api/v1/admin/users/${id}/login`, { method: 'PATCH', body: JSON.stringify({ login }) }),
  updateGuideSlug: (id: number, slug: string) =>
    api<{ status: string; slug: string }>(`/api/v1/admin/guides/${id}/slug`, { method: 'PATCH', body: JSON.stringify({ slug }) }),
  updateProviderSlug: (id: number, slug: string) =>
    api<{ status: string; slug: string }>(`/api/v1/admin/providers/${id}/slug`, { method: 'PATCH', body: JSON.stringify({ slug }) }),
  updateCarrierSlug: (id: number, slug: string) =>
    api<{ status: string; slug: string }>(`/api/v1/admin/carriers/${id}/slug`, { method: 'PATCH', body: JSON.stringify({ slug }) }),
  excursions: (params?: AdminListParams) =>
    api<AdminPaged<AdminExcursion>>(`/api/v1/admin/excursions${adminListQuery(params)}`),
  deleteExcursion: (id: number) =>
    api<{ status: string }>(`/api/v1/admin/excursions/${id}`, { method: 'DELETE' }),
  reviews: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminReview[] }>(`/api/v1/admin/reviews${q}`)
  },
  approveExcursion: (id: number) =>
    api(`/api/v1/moderator/excursions/${id}/approve`, { method: 'POST' }),
  rejectExcursion: (id: number) =>
    api(`/api/v1/moderator/excursions/${id}/reject`, { method: 'POST' }),
  approveReview: (id: number) =>
    api(`/api/v1/moderator/reviews/${id}/approve`, { method: 'POST' }),
  deleteReview: (id: number) =>
    api<{ status: string }>(`/api/v1/admin/reviews/${id}`, { method: 'DELETE' }),
  geoCountries: () =>
    api<{ items: { id: number; slug: string; name: string; cover_image_url: string }[] }>(
      '/api/v1/moderator/geo/countries',
    ),
  createCountry: (body: { slug: string; name: string }) =>
    api<{ id: number }>('/api/v1/moderator/geo/countries', { method: 'POST', body: JSON.stringify(body) }),
  updateCountryCover: (id: number, coverImageURL: string) =>
    api<{ status: string }>(`/api/v1/moderator/geo/countries/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ cover_image_url: coverImageURL }),
    }),
  createRegion: (body: { country_id: number; slug: string; name: string }) =>
    api<{ id: number }>('/api/v1/moderator/geo/regions', { method: 'POST', body: JSON.stringify(body) }),
  createCity: (body: { country_id: number; region_id: number; slug: string; name: string; latitude?: number; longitude?: number }) =>
    api<{ id: number }>('/api/v1/moderator/geo/cities', { method: 'POST', body: JSON.stringify(body) }),
  audit: () =>
    api<{ items: { id: number; actor_id?: number; action: string; entity_type: string; entity_id?: number; created_at: string }[] }>(
      '/api/v1/admin/audit',
    ),
  cookieConsents: () =>
    api<{ items: import('./cookie').CookieConsentRecord[] }>('/api/v1/admin/cookie-consents'),
  plans: () =>
    api<{ items: { id: number; code: string; name: string; plan_type: string }[] }>('/api/v1/admin/plans'),
  bypassGuide: (id: number, planId: number) =>
    api(`/api/v1/admin/guides/${id}/bypass`, { method: 'POST', body: JSON.stringify({ plan_id: planId }) }),
  approveGuide: (id: number, planId?: number) =>
    api<{ status: string; id: number }>(`/api/v1/admin/guides/${id}/approve`, {
      method: 'POST',
      body: JSON.stringify(planId ? { plan_id: planId } : {}),
    }),
  impersonateGuide: (id: number) =>
    api<{ guide_id: number; user_id: number; display_name: string; slug: string; status: string }>(
      `/api/v1/admin/guides/${id}/impersonate`,
      { method: 'POST' },
    ),
  deployInfo: () => api<DeployInfo>('/api/v1/admin/deploy/info'),
  deployStatus: (app: string) =>
    api<DeployStatus>(`/api/v1/admin/deploy/status?app=${encodeURIComponent(app)}`),
  deployLogs: (app: string, kind: DeployLogKind = 'deploy', lines = 1000) =>
    api<DeployLogs>(
      `/api/v1/admin/deploy/logs?app=${encodeURIComponent(app)}&kind=${kind}&lines=${lines}`,
    ),
  clearDeployLogs: (app: string, kind: DeployLogKind, confirm: string) =>
    api<{ status: string; kind: string; name: string }>(
      `/api/v1/admin/deploy/logs?app=${encodeURIComponent(app)}`,
      { method: 'DELETE', body: JSON.stringify({ kind, confirm }) },
    ),
  startDeploy: (app: string, confirm: string) =>
    api<{ status: string; app: string; message: string }>('/api/v1/admin/deploy', {
      method: 'POST',
      body: JSON.stringify({ app, confirm }),
    }),
  clearLoginRateLimit: (body: { login?: string; ip?: string }) =>
    api<{ status: string; login_cleared: boolean; ip_cleared: boolean }>(
      '/api/v1/admin/auth/clear-rate-limit',
      { method: 'POST', body: JSON.stringify(body) },
    ),
  carriers: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminCarrier[] }>(`/api/v1/admin/carriers${q}`)
  },
  carrierDocuments: (id: number) => api<CarrierDocuments<AdminCarrierDocument>>(`/api/v1/admin/carriers/${id}/documents`),
  fetchCarrierDocument: (id: number) => apiBlob(`/api/v1/admin/carriers/documents/${id}/file`),
  updateCarrier: (id: number, body: Partial<Pick<AdminCarrier, 'status' | 'identity_status' | 'ukrainian_status' | 'business_status' | 'documents_status' | 'base_city_id'>>) =>
    api<AdminCarrier>(`/api/v1/admin/carriers/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  bypassCarrier: (id: number, planId?: number) =>
    api<{ status: string }>(`/api/v1/admin/carriers/${id}/bypass`, {
      method: 'POST',
      body: JSON.stringify(planId ? { plan_id: planId } : {}),
    }),
  transportRides: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminTransportRide[] }>(`/api/v1/admin/transport/rides${q}`)
  },
  unpublishTransportRide: (id: number) =>
    api<{ status: string }>(`/api/v1/admin/transport/rides/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ status: 'draft' }),
    }),
  modTransportRides: () => api<{ items: MyTransportListing[] }>('/api/v1/moderator/transport/rides'),
  approveTransportRide: (id: number, revision: number) =>
    api<{ status: string }>(`/api/v1/moderator/transport/rides/${id}/approve`, { method: 'POST', body: JSON.stringify({ revision }) }),
  returnTransportRide: (id: number, reason: string) =>
    api<{ status: string }>(`/api/v1/moderator/transport/rides/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) }),
  // Marketplace (servis) admin API
  providers: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminProvider[] }>(`/api/v1/admin/providers${q}`)
  },
  updateProvider: (id: number, body: { status?: string; primary_city_id?: number }) =>
    api<{ items: AdminProvider[] }>(`/api/v1/admin/providers/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  offerings: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminOffering[] }>(`/api/v1/admin/offerings${q}`)
  },
  updateOffering: (id: number, body: { status: string }) =>
    api<{ items: AdminOffering[] }>(`/api/v1/admin/offerings/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  complaints: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminComplaint[] }>(`/api/v1/admin/complaints${q}`)
  },
  updateComplaint: (id: number, body: { status: string }) =>
    api<{ items: AdminComplaint[] }>(`/api/v1/admin/complaints/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  // Moderator API for marketplace
  modProviders: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminProvider[] }>(`/api/v1/moderator/providers${q}`)
  },
  modUpdateProvider: (id: number, body: { status: string }) =>
    api<{ items: AdminProvider[] }>(`/api/v1/moderator/providers/${id}`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  modOfferings: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminOffering[] }>(`/api/v1/moderator/offerings${q}`)
  },
  modUpdateOffering: (id: number, body: { status: string }) =>
    api<{ items: AdminOffering[] }>(`/api/v1/moderator/offerings/${id}`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  modComplaints: (params?: { status?: string }) => {
    const q = params?.status ? `?status=${encodeURIComponent(params.status)}` : ''
    return api<{ items: AdminComplaint[] }>(`/api/v1/moderator/complaints${q}`)
  },
  modTransportReviews: (params: { status?: TransportReviewStatus; limit: number; offset: number }) => {
    const sp = new URLSearchParams({ limit: String(params.limit), offset: String(params.offset) })
    if (params.status) sp.set('status', params.status)
    return api<{ items: AdminTransportReview[]; total: number }>(`/api/v1/moderator/transport/reviews?${sp}`)
  },
  publishTransportReview: (id: number, revision: number) =>
    api<AdminTransportReview>(`/api/v1/moderator/transport/reviews/${id}/publish`, { method: 'POST', body: JSON.stringify({ revision }) }),
  rejectTransportReview: (id: number, reason: string) =>
    api<AdminTransportReview>(`/api/v1/moderator/transport/reviews/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) }),
  modServiceReviews: (params: { status?: ServiceReviewStatus; limit: number; offset: number }) => {
    const sp = new URLSearchParams({ limit: String(params.limit), offset: String(params.offset) })
    if (params.status) sp.set('status', params.status)
    return api<{ items: AdminServiceReview[]; total: number }>(`/api/v1/moderator/services/reviews?${sp}`)
  },
  publishServiceReview: (id: number, revision: number) =>
    api<AdminServiceReview>(`/api/v1/moderator/services/reviews/${id}/publish`, { method: 'POST', body: JSON.stringify({ revision }) }),
  rejectServiceReview: (id: number, reason: string) =>
    api<AdminServiceReview>(`/api/v1/moderator/services/reviews/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason }) }),
  modUpdateComplaint: (id: number, body: { status: string }) =>
    api<{ items: AdminComplaint[] }>(`/api/v1/moderator/complaints/${id}`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
}
