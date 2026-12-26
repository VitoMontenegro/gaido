import { api } from './http'
import { buildUploadForm, type UploadFile } from './upload'

/** Багатоденні збірні тури: каталог, кабінет організатора, заявки, адміністрування. */

export type TourCategoryGroup = 'main' | 'theme' | 'audience' | 'occasion' | 'format'

export type TourCategory = {
  id: number
  slug: string
  name: string
  group: TourCategoryGroup
  sort_order?: number
  is_active?: boolean
  seo_title?: string
  seo_description?: string
  intro?: string
  image_url?: string
  tour_count?: number
}

export type TourCountry = {
  id: number
  slug: string
  name: string
  position?: number
}

export type TourGroupInfo = { code: TourCategoryGroup; label: string }

export type TourProgramDay = { day: number; title: string; description: string }
export type TourExtraSection = { title: string; body: string }

export type TourContent = {
  /** Старт із міста (текст). */
  start_city: string
  /** Закінчення в місті (текст). */
  end_city: string
  /** Умови бронювання та оплати. */
  booking_terms: string
  summary: string
  description_html: string
  route: string
  route_points: string[]
  program: TourProgramDay[]
  accommodation: string
  meals: string
  price_includes: string[]
  price_excludes: string[]
  not_included: string[]
  price_notes: string
  transfer: string
  documents: string
  packing_list: string[]
  difficulty: string
  age_info: string
  gallery: string[]
  extra_sections: TourExtraSection[]
}

export type TourFields = {
  title: string
  country_id: number | null
  country_ids?: number[]
  multi_country?: boolean
  start_city_id: number | null
  destination: string
  duration_days: number
  price: number
  currency: string
  max_participants: number
  cover_image_url: string
  category_ids: number[]
  content: TourContent
}

export type TourDepartureStatus = 'draft' | 'pending' | 'approved' | 'cancelled'

export type TourDeparture = {
  id: number
  tour_id?: number
  start_date: string
  end_date: string
  seats_available: number
  seats_manual_at?: string | null
  status?: TourDepartureStatus
  series_id?: string
  booked_count?: number
  open_inquiries?: number
  is_full?: boolean
}

export type TourOrganizerContacts = {
  phone?: string
  email?: string
  telegram?: string
  viber?: string
  whatsapp?: string
  website?: string
  channels?: string[]
}

export type TourOrganizerPublic = {
  id: number
  kind: 'organization' | 'individual'
  name: string
  about: string
  logo_url: string
  guide_slug?: string
  is_guide?: boolean
  contacts: TourOrganizerContacts
}

export type TourCard = {
  id: number
  slug: string
  title: string
  country_name: string
  country_slug: string
  countries?: TourCountry[]
  start_city_name: string
  start_city?: string
  end_city?: string
  destination: string
  duration_days: number
  price: number
  currency: string
  max_participants: number
  cover_image_url: string
  summary: string
  categories: TourCategory[]
  organizer_name: string
  organizer_logo_url?: string
  upcoming_count: number
  next_departure?: TourDeparture
  published_at?: string | null
  is_new?: boolean
}

export type TourDetail = {
  id: number
  slug: string
  status: string
  title: string
  country_id: number | null
  country_ids?: number[]
  countries?: TourCountry[]
  country_name: string
  country_slug: string
  start_city_name: string
  destination: string
  duration_days: number
  price: number
  currency: string
  max_participants: number
  cover_image_url: string
  content: TourContent
  categories: TourCategory[]
  departures: TourDeparture[]
  organizer: TourOrganizerPublic | null
  published_at?: string | null
  updated_at?: string
  preview?: boolean
  can_edit?: boolean
  has_unpublished_changes?: boolean
  changes_status?: string
}

export type TourOrganizer = {
  id: number
  user_id: number
  kind: 'organization' | 'individual'
  name: string
  about: string
  logo_url: string
  phone: string
  email: string
  telegram: string
  viber: string
  whatsapp: string
  website: string
  guide_id?: number | null
  guide_slug?: string
  status: 'active' | 'blocked'
  created_at: string
  updated_at: string
  tour_count?: number
}

export type TourOrganizerInput = Pick<
  TourOrganizer,
  'kind' | 'name' | 'about' | 'logo_url' | 'phone' | 'email' | 'telegram' | 'viber' | 'whatsapp' | 'website'
>

export type OrganizerAccount = {
  organizer: TourOrganizer | null
  guide?: {
    id: number
    display_name: string
    about: string
    avatar_url?: string
    phone: string
    email: string
    telegram: string
    viber: string
    whatsapp: string
    website_slug: string
  }
  inquiry_counts?: Record<string, number>
  unread?: number
}

/** draft — чернетка; pending — на погодженні; rejected — відхилено; no_dates — опубліковано без майбутніх дат (прихований); published — у каталозі. */
export type TourOwnerState = 'draft' | 'pending' | 'rejected' | 'no_dates' | 'published'

export type OwnerTour = {
  id: number
  slug: string
  status: 'DRAFT' | 'PENDING' | 'PUBLISHED' | 'REJECTED'
  state: TourOwnerState
  changes_status: '' | 'editing' | 'pending' | 'rejected'
  has_unpublished_changes: boolean
  review_note: string
  submitted_at?: string | null
  published_at?: string | null
  updated_at: string
  upcoming_count: number
  pending_departures: number
  draft_departures: number
  country_name: string
  start_city_name: string
  fields: TourFields
  categories: TourCategory[]
  title: string
  cover_image_url: string
  duration_days: number
  price: number
  currency: string
  next_departure?: TourDeparture
  departures?: TourDeparture[]
  live_duration_days: number
  live_max_participants: number
  organizer_name?: string
  organizer_id?: number
}

export type AdminTour = OwnerTour & {
  live?: TourFields
  draft?: TourFields
  draft_categories?: TourCategory[]
  organizer?: TourOrganizer
}

export type TourRecurrence = {
  start_date: string
  frequency: 'once' | 'weekly' | 'monthly'
  interval: number
  weekdays?: number[]
  until?: string
}

export type SeatsMode = 'set' | 'full' | 'offline' | 'return'

export type TourInquiryStatus = 'new' | 'discussing' | 'pending' | 'booked' | 'done' | 'cancelled'

export type TourInquiry = {
  id: number
  tour_id: number
  departure_id: number
  organizer_id: number
  tourist_user_id: number
  status: TourInquiryStatus
  party_size: number
  seats_reserved: number
  phone: string
  telegram?: string
  notes: string
  cancel_reason?: string
  cancelled_by?: string
  created_at: string
  updated_at: string
  tour_title: string
  tour_slug: string
  tour_status: string
  tour_price?: number
  tour_currency?: string
  start_date: string
  end_date: string
  seats_available: number
  organizer_name: string
  organizer_user_id: number
  tourist_name: string
  unread: number
  peer_last_read_id: number
  last_message_at?: string | null
  last_preview?: string
}

export type TourInquiryMessage = {
  id: number
  inquiry_id: number
  author_user_id?: number | null
  author_role: 'tourist' | 'organizer' | 'admin' | 'system'
  author_name?: string
  kind: 'text' | 'system'
  body: string
  created_at: string
}

export type TourSeatLogEntry = {
  id: number
  departure_id: number
  inquiry_id?: number | null
  delta: number
  seats_after: number
  reason: string
  note: string
  created_at: string
}

export type TourCatalogParams = {
  q?: string
  category?: string[]
  cat?: string
  country?: string
  date_from?: string
  date_to?: string
  from?: string
  to?: string
  price_min?: string
  price_max?: string
  price?: string
  days_min?: string
  days_max?: string
  dur?: string
  sort?: string
  limit?: number
  offset?: number
}

function qs(params: Record<string, string | number | string[] | undefined>) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '') continue
    if (Array.isArray(v)) {
      if (v.length) sp.set(k, v.join(','))
    } else {
      sp.set(k, String(v))
    }
  }
  const s = sp.toString()
  return s ? `?${s}` : ''
}

const json = (method: string, body?: unknown): RequestInit => ({
  method,
  body: body === undefined ? undefined : JSON.stringify(body),
})

export const EMPTY_TOUR_CONTENT: TourContent = {
  start_city: '',
  end_city: '',
  booking_terms: '',
  summary: '',
  description_html: '',
  route: '',
  route_points: [],
  program: [],
  accommodation: '',
  meals: '',
  price_includes: [],
  price_excludes: [],
  not_included: [],
  price_notes: '',
  transfer: '',
  documents: '',
  packing_list: [],
  difficulty: '',
  age_info: '',
  gallery: [],
  extra_sections: [],
}

/** Нормалізує контент з API (поля можуть бути null). */
export function normalizeTourContent(c?: Partial<TourContent> | null): TourContent {
  const src = c ?? {}
  return {
    ...EMPTY_TOUR_CONTENT,
    ...Object.fromEntries(Object.entries(src).filter(([, v]) => v !== null && v !== undefined)),
  } as TourContent
}

export const toursApi = {
  // Публічні
  list: (params: TourCatalogParams = {}) =>
    api<{ items: TourCard[]; total: number }>(`/api/v1/tours${qs(params)}`),
  get: (slug: string, preview = false) =>
    api<TourDetail>(`/api/v1/tours/${encodeURIComponent(slug)}${preview ? '?preview=1' : ''}`),
  categories: () => api<{ items: TourCategory[]; groups: TourGroupInfo[] }>('/api/v1/tour-categories'),
  category: (slug: string) => api<TourCategory>(`/api/v1/tour-categories/${encodeURIComponent(slug)}`),
  countries: () => api<{ items: { slug: string; name: string; tour_count: number }[] }>('/api/v1/tour-countries'),

  // Кабінет організатора
  account: () => api<OrganizerAccount>('/api/v1/account/organizer'),
  saveProfile: (body: TourOrganizerInput) =>
    api<{ organizer: TourOrganizer }>('/api/v1/account/organizer/profile', json('PUT', body)),
  uploadMedia: (file: File | UploadFile) =>
    api<{ public_key: string }>('/api/v1/account/organizer/media', { method: 'POST', body: buildUploadForm(file) }),
  myTours: () => api<{ items: OwnerTour[] }>('/api/v1/account/organizer/tours'),
  myTour: (id: number) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}`),
  create: (fields: TourFields) => api<OwnerTour>('/api/v1/account/organizer/tours', json('POST', fields)),
  update: (id: number, fields: TourFields) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}`, json('PUT', fields)),
  remove: (id: number) => api<{ status: string }>(`/api/v1/account/organizer/tours/${id}`, json('DELETE')),
  submit: (id: number) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}/submit`, json('POST')),
  withdraw: (id: number) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}/withdraw`, json('POST')),
  discardChanges: (id: number) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}/discard-changes`, json('POST')),
  unpublish: (id: number) => api<OwnerTour>(`/api/v1/account/organizer/tours/${id}/unpublish`, json('POST')),
  addDepartures: (id: number, body: { start_dates?: string[]; recurrence?: TourRecurrence }) =>
    api<{ created: string[]; skipped: string[]; departures: TourDeparture[] }>(
      `/api/v1/account/organizer/tours/${id}/departures`,
      json('POST', body),
    ),
  moveDeparture: (id: number, depId: number, start_date: string) =>
    api<{ departures: TourDeparture[] }>(`/api/v1/account/organizer/tours/${id}/departures/${depId}`, json('PUT', { start_date })),
  removeDeparture: (id: number, depId: number) =>
    api<{ departures: TourDeparture[] }>(`/api/v1/account/organizer/tours/${id}/departures/${depId}`, json('DELETE')),
  adjustSeats: (id: number, depId: number, body: { mode: SeatsMode; value?: number; note?: string }) =>
    api<TourDeparture>(`/api/v1/account/organizer/tours/${id}/departures/${depId}/seats`, json('POST', body)),
  seatLog: (id: number, depId: number) =>
    api<{ items: TourSeatLogEntry[] }>(`/api/v1/account/organizer/tours/${id}/departures/${depId}/seat-log`),
  organizerInquiries: (status?: string, departureId?: number) =>
    api<{ items: TourInquiry[]; counts?: Record<string, number> }>(
      `/api/v1/account/organizer/inquiries${qs({ status, departure_id: departureId })}`,
    ),

  // Заявки
  myChat: (tourId: number) => api<{ inquiry: TourInquiry | null }>(`/api/v1/tours/${tourId}/my-chat`),
  createInquiry: (body: {
    tour_id: number
    departure_id?: number
    party_size?: number
    phone?: string
    telegram?: string
    notes?: string
    chat_only?: boolean
  }) => api<TourInquiry>('/api/v1/tour-inquiries', json('POST', body)),
  trackContact: (body: { tour_id: number; channel: string; session_key?: string }) =>
    api('/api/v1/tours/contact-events', json('POST', body)).catch(() => undefined),
  myInquiries: (status?: string) => api<{ items: TourInquiry[] }>(`/api/v1/tour-inquiries${qs({ status })}`),
  inquiry: (id: number) => api<{ inquiry: TourInquiry; role: 'tourist' | 'organizer' | 'admin' }>(`/api/v1/tour-inquiries/${id}`),
  patchInquiry: (id: number, body: { status?: TourInquiryStatus; cancel_reason?: string; party_size?: number }) =>
    api<{ inquiry: TourInquiry; role: string }>(`/api/v1/tour-inquiries/${id}`, json('PATCH', body)),
  messages: (id: number, after = 0) =>
    api<{ items: TourInquiryMessage[]; peer_last_read_id: number }>(`/api/v1/tour-inquiries/${id}/messages?after=${after}`),
  send: (id: number, body: string) => api<TourInquiryMessage>(`/api/v1/tour-inquiries/${id}/messages`, json('POST', { body })),
  read: (id: number, last_id: number) => api(`/api/v1/tour-inquiries/${id}/read`, json('POST', { last_id })),

  // Адміністрування
  adminList: (queue = 'review') => api<{ items: AdminTour[] }>(`/api/v1/admin/tours?queue=${queue}`),
  adminGet: (id: number) => api<AdminTour>(`/api/v1/admin/tours/${id}`),
  adminApprove: (id: number) => api<AdminTour>(`/api/v1/admin/tours/${id}/approve`, json('POST')),
  adminReject: (id: number, note: string) => api<AdminTour>(`/api/v1/admin/tours/${id}/reject`, json('POST', { note })),
  adminUnpublish: (id: number, note: string) => api<AdminTour>(`/api/v1/admin/tours/${id}/unpublish`, json('POST', { note })),
  adminCategories: () => api<{ items: TourCategory[]; groups: TourGroupInfo[] }>('/api/v1/admin/tour-categories'),
  adminSaveCategory: (c: Partial<TourCategory>) =>
    c.id
      ? api<TourCategory>(`/api/v1/admin/tour-categories/${c.id}`, json('PUT', c))
      : api<TourCategory>('/api/v1/admin/tour-categories', json('POST', c)),
  adminDeleteCategory: (id: number) => api(`/api/v1/admin/tour-categories/${id}`, json('DELETE')),
  adminOrganizers: () => api<{ items: TourOrganizer[]; total: number }>('/api/v1/admin/tour-organizers'),
  adminSetOrganizerStatus: (id: number, status: 'active' | 'blocked') =>
    api(`/api/v1/admin/tour-organizers/${id}/status`, json('POST', { status })),
  adminLongExcursionsDryRun: () =>
    api<{ candidates: LongExcursionCandidate[]; needs_review: LongExcursionCandidate[] }>('/api/v1/admin/excursions/long/dry-run'),
  adminMigrateLongExcursions: (excursion_ids: number[]) =>
    api<{ migrated: { excursion_id: number; tour_id: number; title: string; skipped?: boolean }[] }>(
      '/api/v1/admin/excursions/long/migrate',
      json('POST', { excursion_ids }),
    ),
  adminRollbackLongExcursion: (migration_id: number) =>
    api<{ status: string }>('/api/v1/admin/excursions/long/rollback', json('POST', { migration_id })),
  adminLongExcursionsHistory: () =>
    api<{ items: ExcursionMigrationHistoryRow[] }>('/api/v1/admin/excursions/long/history'),
}

export type LongExcursionCandidate = {
  id: number
  title: string
  slug: string
  status: string
  duration_minutes: number
  duration_days: number
  city_name: string
  country_name: string
  guide_id: number
  guide_name: string
  price_from: number
  currency: string
  decision: 'migrate' | 'review'
}

export type ExcursionMigrationHistoryRow = {
  id: number
  excursion_id: number
  excursion_title: string
  tour_id: number
  tour_title: string
  tour_slug: string
  prev_excursion_status: string
  status: 'migrated' | 'rolled_back'
  duration_minutes: number
  created_at: string
  rolled_back_at?: string | null
}
