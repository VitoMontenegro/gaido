/** Ціна за місце або за весь автомобіль. */
export type TransportPriceUnit = 'seat' | 'vehicle'

export type TransportTripType = 'regular' | 'occasional'

/**
 * Місце, розклад і правила зупинки. Час місцевий, HH:MM; день — зсув від дати старту.
 * Якщо у зупинці передано хоч одне з цих полів, сервер замінює їх усі.
 */
export type TransportStopDetails = {
  place: string
  place_details: string
  /** Лише для читання: визначається за містом. */
  timezone?: string
  arrive_day: number | null
  arrive_time: string
  depart_day: number | null
  depart_time: string
  time_approx: boolean
  boarding: boolean
  alighting: boolean
  is_transfer: boolean
  transfer_note: string
}

/** Тариф ділянки між зупинками з указаним sort_order; amount: null — «Уточнити ціну у перевізника». */
export type TransportFare = {
  from_order: number
  to_order: number
  from_stop_id?: number
  to_stop_id?: number
  amount: number | null
  currency: string
  unit: TransportPriceUnit
}

/** Умови поїздки; null — перевізник ще не вказав. */
export type TransportTerms = {
  trip_type: TransportTripType | null
  takes_parcels: boolean | null
  extra_info: string | null
  drivers_count: number | null
  vehicle_id: number | null
}

export type TransportStop = {
  id?: number
  city_id: number
  city_name?: string
  city_slug?: string
  country_name?: string
  sort_order: number
}

export type TransportDeparture = {
  id?: number
  depart_on: string
  arrive_on?: string
  /** Лише в кабінеті: публічні відповіді залишок місць не віддають. */
  seats_left?: number | null
  /** Лише в запиті: повернути скасований виїзд. */
  restore?: boolean
}

export type TransportListing = {
  id: number
  provider_id: number
  kind: 'regular' | 'occasional'
  company_name: string
  driver_names: string
  vehicle_brand: string
  vehicle_photo_url?: string
  phone?: string
  email?: string
  telegram?: string
  whatsapp?: string
  viber?: string
  price_amount: number
  price_currency: string
  price_unit: TransportPriceUnit
  seats_total: number
  parcels_accepted: boolean
  parcels_terms?: string
  depart_time: string
  arrive_time_approx?: string
  status: string
  provider_name?: string
  provider_slug?: string
  contacts_unlocked: boolean
  contact_channels?: string[]
  subscription_active?: boolean
  logged_in?: boolean
  carrier_type?: string
  verified_ukrainian?: boolean
  documents_complete?: boolean
  description?: string
  /** Лише у списку за парою міст: ділянка, якої стосується ціна, якщо це не весь маршрут. */
  segment?: TransportRouteEnds
  /** Лише у списку за парою міст: зупинки виїзду для посилання на цю ділянку. */
  segment_stops?: { from_stop_id: number; to_stop_id: number }
  /** Лише в публічних списках: найближчий виїзд, з якого взято ціну, час, тип поїздки й посилки. */
  next_departure_id?: number
  trip_type?: TransportTripType | null
  takes_parcels?: boolean | null
  /** Лише на сторінці рейсу; null — немає доступних виїздів. */
  trip?: TransportTrip | null
  stops: TransportStop[]
  departures: TransportDeparture[]
}

export type TransportRideStatus = 'draft' | 'pending' | 'needs_changes' | 'published' | 'cancelled'

/** Рейс у кабінеті перевізника або в модератора: з розкладом зупинок, умовами й тарифами ділянок. */
export type MyTransportListing = Omit<TransportListing, 'stops' | 'status'> &
  TransportTerms & {
    status: TransportRideStatus
    /** Причина повернення на доопрацювання. */
    reject_reason: string
    /** Зростає з кожним збереженням: схвалюють саме переглянуту версію. */
    revision: number
    /** Сьогоднішні й майбутні нескасовані виїзди; порожньо в опублікованого — рейс завершено. */
    upcoming_dates: string[]
    /** Скасовані виїзди, дати яких ще не минули. */
    cancelled_dates: string[]
    /** Лише в модератора: майбутні виїзди, змінені окремо. */
    customized_departures?: TransportDepartureDetails[] | null
    stops: Array<TransportStop & TransportStopDetails>
    fares: TransportFare[]
  }

/** Виїзд рейсу з власним розкладом, умовами й тарифами. */
export type TransportDepartureDetails = TransportTerms & {
  id: number
  depart_on: string
  status: 'scheduled' | 'cancelled'
  /** Змінено окремо: збереження рейсу його не переписує. */
  customized: boolean
  /** Автобус із пасажирами вже вирушив. */
  departed: boolean
  bookings: number
  stops: Array<TransportStop & TransportStopDetails>
  fares: TransportFare[]
}

export type TransportDepartureScope = 'this' | 'following'

export type TransportDepartureInput = Partial<TransportTerms> & {
  scope: TransportDepartureScope
  confirm_bookings?: boolean
  stops: Array<{ id?: number; city_id: number; sort_order: number } & Partial<TransportStopDetails>>
  fares: TransportFare[]
}

export type TransportDateBookings = { date: string; bookings: number }

/** Подробиці помилки 409 RIDE_BOOKINGS_CONFIRM: дати виїздів, пасажирів яких зачепить зміна. */
export type TransportBookingsConfirm = { cancelled: TransportDateBookings[] | null; changed: TransportDateBookings[] | null }

export type TransportNoticeSettings = { moderation_email: boolean; cancellation_email: boolean }

/** Поля, яких немає в запиті, лишаються без змін (крім stops і departures). */
export type TransportListingInput = Partial<TransportTerms> & {
  /** draft — зберегти чернетку, pending — надіслати; остаточний статус повертає сервер. */
  status: 'draft' | 'pending'
  fares?: TransportFare[]
  seats_total?: number
  /** Перевізник знає, що зміна зачепить бронювання; без цього сервер відповість 409 RIDE_BOOKINGS_CONFIRM. */
  confirm_bookings?: boolean
  stops: Array<{ id?: number; city_id: number; sort_order: number } & Partial<TransportStopDetails>>
  departures: TransportDeparture[]
}

export type TransportRouteEnds = { from: { name: string; slug: string }; to: { name: string; slug: string } }

export type TransportPrice = { amount: number; currency: string; unit: TransportPriceUnit }

/** Зупинка виїзду. Час місцевий, YYYY-MM-DDTHH:MM; порожній — невідомий. */
export type TransportTripStop = {
  id: number
  city_id: number
  city_name: string
  city_slug: string
  country_name: string
  place: string
  place_details: string
  timezone: string
  arrive_local: string
  depart_local: string
  time_approx: boolean
  boarding: boolean
  alighting: boolean
  is_transfer: boolean
  transfer_note: string
}

export type TransportSegment = {
  from_stop_id: number
  to_stop_id: number
  /** Місцева дата посадки; якщо board_time_unknown — дата виїзду рейсу, показувати з «час уточнюйте». */
  board_on: string
  board_time_unknown: boolean
  /** null — час посадки або висадки невідомий. */
  duration_minutes: number | null
  transfers: number
  /** null — «Уточнити ціну у перевізника». */
  fare: TransportPrice | null
}

type TransportTripInfo = {
  ride_id: number
  departure_id: number
  depart_on: string
  carrier: { provider_id: number; name: string; slug: string; carrier_type: string; experience_years: number; experience_months: number; documents_complete: boolean }
  /** seats — загальна місткість, а не залишок місць. */
  vehicle: { type: string; brand: string; model: string; year: number | null; seats: number; photos: string[] }
  drivers_count: number | null
  trip_type: TransportTripType | null
  takes_parcels: boolean | null
  extra_info: string
}

export type TransportSearchItem = TransportTripInfo & {
  segment: TransportSegment
  from: TransportTripStop
  to: TransportTripStop
  /** Кінцеві міста рейсу; null — пасажир їде весь маршрут. */
  full_route: TransportRouteEnds | null
}

export type TransportTrip = TransportTripInfo & {
  stops: TransportTripStop[]
  segment: TransportSegment | null
  /** Тариф «перша → остання зупинка»; null — «Уточнити ціну у перевізника». */
  full_fare: TransportPrice | null
}

export type TransportSegmentSearchParams = {
  from_city_id: number
  to_city_id: number
  date: string
  passengers?: number
  depart_from?: string
  depart_to?: string
  transfers?: 'direct' | 'transfer'
  provider_id?: number
  sort?: 'departure' | 'duration' | 'price'
  limit?: number
  offset?: number
}

export type TransportSegmentSearchResult = {
  items: TransportSearchItem[]
  total: number
  /** Усі перевізники на цю дату, без урахування фільтрів. */
  carriers: Array<{ provider_id: number; name: string }>
}

export type TransportPopularRoute = {
  from: { name: string; slug: string; country_code?: string }
  to: { name: string; slug: string }
  /** Мінімуми окремо для кожної валюти та одиниці; порожній масив — «Уточнити ціну». */
  prices: TransportPrice[]
}

export type TransportReview = {
  id: number
  /** Імʼя та ініціал прізвища. */
  author_name: string
  initials: string
  route: { from: { name: string; slug: string }; to: { name: string; slug: string } } | null
  body: string
  rating: number | null
  created_at: string
}
