import type { BusinessQuery, BusinessSort } from '@gaido/api-client/api/types/businesses'

/** Повний каталог без категорії. Головна розділу («/») — окрема сторінка. */
export const CATALOG_PATH = '/katalog'

/**
 * Стан каталогу. Повністю живе в адресі:
 * /katalog або /<категорія чи група>/<місто>, далі ?country=…&q=…&verified=1&online=1&jobs=1&sort=…&map=1
 */
export type CatalogState = {
  /** Slug категорії або групи категорій. */
  category: string
  city: string
  /** Slug країни. Разом із містом лише уточнює, про яке місто йдеться. */
  country: string
  q: string
  verified: boolean
  online: boolean
  jobs: boolean
  sort: BusinessSort
  map: boolean
}

export type CatalogRoute = { category?: string; city?: string }

export const SEARCH_MAX_LENGTH = 100

/** Розділи старого каталогу (?section=). «places» веде на однойменну категорію. */
const LEGACY_SECTIONS: Record<string, string> = {
  transport: 'transport-taxi',
  places: 'ukrainian-places',
  help: 'help-ukrainians',
}

const LEGACY_PARAMS = ['category', 'section', 'format', 'availability'] as const

/** Параметри, з якими колишня головна була каталогом. Інші (utm_… тощо) лишають людину на головній. */
const CATALOG_PARAMS = ['q', 'city', 'country', 'verified', 'online', 'jobs', 'sort', 'map', ...LEGACY_PARAMS] as const

/** Адреси розділу, які не є категоріями («legal» — категорія, тому її тут немає). */
const RESERVED_SEGMENTS = new Set([
  'katalog',
  'account',
  'admin',
  'moderator',
  'login',
  'register',
  'forgot-password',
  'reset-password',
  'provider',
  'vakansii',
  'forum',
  'discover',
  'guides',
  'guide',
  'search',
  'map',
  'journal',
  'excursion',
  'downloads',
  'deploy',
])

const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

export function readCatalogState(route: CatalogRoute, params: URLSearchParams): CatalogState {
  const sort = params.get('sort')
  return {
    category: route.category ?? '',
    city: route.city ?? params.get('city')?.trim() ?? '',
    country: params.get('country')?.trim() ?? '',
    q: (params.get('q') ?? '').trim().slice(0, SEARCH_MAX_LENGTH),
    verified: params.get('verified') === '1',
    online: params.get('online') === '1',
    jobs: params.get('jobs') === '1',
    sort: sort === 'new' || sort === 'nearest' ? sort : 'recommended',
    map: params.get('map') === '1',
  }
}

/** Шлях сторінки без фільтрів: саме він канонічний. Місто без категорії живе в ?city=. */
export function catalogPath(category: string, city: string): string {
  if (!category) return CATALOG_PATH
  const base = `/${encodeURIComponent(category)}`
  return city ? `${base}/${encodeURIComponent(city)}` : base
}

export function catalogHref(state: Partial<CatalogState>): string {
  const { category = '', city = '', country = '', q = '', verified, online, jobs, sort, map } = state
  const params = new URLSearchParams()
  if (city && !category) params.set('city', city)
  if (country) params.set('country', country)
  if (q.trim()) params.set('q', q.trim())
  if (verified) params.set('verified', '1')
  if (online) params.set('online', '1')
  if (jobs) params.set('jobs', '1')
  if (sort && sort !== 'recommended') params.set('sort', sort)
  if (map) params.set('map', '1')
  const search = params.toString()
  return `${catalogPath(category, city)}${search ? `?${search}` : ''}`
}

/** Нова адреса для старих посилань або null, якщо переводити нічого. */
export function legacyCatalogHref(route: CatalogRoute, params: URLSearchParams): string | null {
  const oldCategory = params.get('category')?.trim() ?? ''
  const category =
    route.category || (SLUG.test(oldCategory) && !RESERVED_SEGMENTS.has(oldCategory) ? oldCategory : '') || LEGACY_SECTIONS[params.get('section') ?? ''] || ''
  const cityInQuery = Boolean(category) && params.has('city')
  if (!cityInQuery && !LEGACY_PARAMS.some((key) => params.has(key))) return null

  const next = new URLSearchParams(params)
  if (params.get('format') === 'online') next.set('online', '1')
  for (const key of LEGACY_PARAMS) next.delete(key)
  if (category) next.delete('city')
  const search = next.toString()
  return `${catalogPath(category, route.city || params.get('city')?.trim() || '')}${search ? `?${search}` : ''}`
}

/** Куди веде старе посилання на головну чи /discover з параметрами каталогу; null — це справді головна. */
export function legacyHomeHref(params: URLSearchParams): string | null {
  if (!CATALOG_PARAMS.some((key) => params.has(key))) return null
  return legacyCatalogHref({}, params) ?? `${CATALOG_PATH}?${params}`
}

/** Чи змінено щось, крім сторінки категорії або міста. */
export function hasExtraFilters(state: CatalogState): boolean {
  return Boolean(state.country || state.q || state.verified || state.online || state.jobs)
}

/** isGroup — перший сегмент адреси є групою категорій, а не категорією. */
export function businessQuery(state: CatalogState, point: { lat: number; lng: number } | null, isGroup = false): BusinessQuery {
  return {
    [isGroup ? 'group' : 'category']: state.category || undefined,
    country: state.country || undefined,
    city: state.city || undefined,
    q: state.q || undefined,
    verified: state.verified ? '1' : undefined,
    online: state.online ? '1' : undefined,
    jobs: state.jobs ? '1' : undefined,
    sort: state.sort === 'recommended' ? undefined : state.sort,
    ...(state.sort === 'nearest' && point ? { lat: point.lat, lng: point.lng } : {}),
  }
}
