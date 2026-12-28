export type CarrierType = 'company' | 'fop' | 'private' | 'individual'

/** Умови рейсу в картці каталогу: найближчий виїзд із такими умовами; null — ще не вказано. */
export type CarrierCatalogTrip = {
  ride_id: number
  departure_id: number
  depart_on: string
  from: { name: string; slug: string }
  to: { name: string; slug: string }
  trip_type: 'regular' | 'occasional' | null
  takes_parcels: boolean | null
  extra_info: string
}

export type CarrierProfile = {
  provider_id: number
  carrier_type: CarrierType
  citizenship: string
  base_city_id?: number
  base_city_name?: string
  base_city_slug?: string
  about?: string
  experience_years: number
  experience_months: number
  trips_count: number
  trust_level: string
  identity_status: string
  ukrainian_status: string
  business_status: string
  /** Завантажено весь комплект документів — значок «Перевірений перевізник». */
  documents_complete?: boolean
  /** Лише в каталозі: спершу найближчий виїзд. */
  trips?: CarrierCatalogTrip[]
  hours_text?: string
  contact_person?: string
  status: string
  display_name?: string
  business_name?: string
  website_slug?: string
  avatar_url?: string
  rating_avg?: number
  rating_count?: number
  subscription_active?: boolean
  contacts_unlocked?: boolean
  contact_channels?: string[]
  verified_ukrainian?: boolean
  preview?: boolean
  phone?: string
  email?: string
  telegram?: string
  whatsapp?: string
  viber?: string
  vehicles?: CarrierVehicle[]
  rides?: import('./transport').TransportListing[]
  reviews?: CarrierReview[]
}

export type CarrierDocumentType = 'passport' | 'vehicle_registration' | 'fop_registration' | 'company_registration' | 'transport_license'

export type CarrierDocument = {
  type: CarrierDocumentType
  /** Входить у комплект для поточного статусу. */
  required: boolean
  uploaded: boolean
  mime_type?: string
  size_bytes?: number
  uploaded_at?: string
}

export type CarrierDocuments<T extends CarrierDocument = CarrierDocument> = {
  carrier_type: CarrierType
  complete: boolean
  items: T[]
  max_bytes: number
}

export type CarrierVehicle = {
  id: number
  brand: string
  model: string
  year?: number
  vehicle_type: string
  seats: number
  photo_url?: string
  description?: string
  verification_status: string
  is_primary: boolean
  photos?: CarrierVehiclePhoto[]
  /** Дати майбутніх виїздів з цим авто — лише в кабінеті. */
  future_dates?: string[]
}

export type CarrierVehiclePhoto = {
  storage_key: string
  is_primary: boolean
}

export type CarrierContactChannel = 'phone' | 'email' | 'telegram' | 'whatsapp' | 'viber'

export type CarrierReview = {
  id: number
  rating: number
  body: string
  author_name?: string
  created_at?: string
}

export type CarrierProfileInput = {
  carrier_type: CarrierType
  citizenship?: string
  base_city_id?: number
  about?: string
  experience_years?: number
  experience_months?: number
  trips_count?: number
  hours_text?: string
  contact_person?: string
  status?: string
  display_name?: string
  website_slug?: string
  business_name?: string
  phone?: string
  email?: string
  telegram?: string
  whatsapp?: string
  viber?: string
}

export type CarrierVehicleInput = {
  brand: string
  model: string
  year?: number
  vehicle_type: string
  seats?: number
  description?: string
  is_primary?: boolean
  photos?: string[]
  cover?: string
}

export type CarrierAccount = {
  provider_id?: number
  website_slug?: string
  subscription_active?: boolean
  identity_hint?: { display_name: string; website_slug: string }
  profile?: CarrierProfile | null
  vehicles?: CarrierVehicle[]
  /** Канали звʼязку, яких бракує для публікації нового рейсу. */
  missing?: CarrierContactChannel[]
}
