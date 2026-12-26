import { NextResponse, type NextRequest } from 'next/server'

const SECTION_ROOTS = new Set(['/svit', '/servis', '/vezu'])
const SECTION_ROOT_SLASH = new Set(['/svit/', '/servis/', '/vezu/'])

const RESERVED_SVIT_SEGMENTS = new Set([
  'guides',
  'countries',
  'city',
  'guide',
  'excursion',
  'excursions',
  'tour',
  'tours',
  'search',
  'journal',
  'info',
  'forums',
  'about',
  'login',
  'register',
  'forgot-password',
  'reset-password',
  'favorites',
  'map',
  'discover',
  'provider',
  'jobs',
  'places',
  'help',
  'looking',
  'ukrainians-in',
  'legal',
  'account',
  'admin',
  'moderator',
  'downloads',
  'deploy',
  'news',
])

const CITY_TAIL = /^\/svit\/city\/([^/]+)\/(guides|excursions)\/?$/
const SHORT_CITY = /^\/svit\/([^/]+)\/?$/
const EXCURSION_PAGE = /^\/svit\/excursion\/([^/]+)\/?$/
const TOUR_PAGE = /^\/svit\/tour\/([^/]+)\/?$/
const PROFILE_PAGES: Array<{ re: RegExp; space: string; path: (slug: string, prefix: string) => string }> = [
  { re: /^(\/(?:svit\/)?)guide\/([^/]+)\/?$/, space: 'guide', path: (slug, prefix) => `${prefix}guide/${slug}` },
  { re: /^(\/(?:servis\/)?)provider\/([^/]+)\/?$/, space: 'provider', path: (slug, prefix) => `${prefix}provider/${slug}` },
  { re: /^(\/(?:vezu\/)?)carriers\/([^/]+)\/?$/, space: 'carrier', path: (slug, prefix) => `${prefix}carriers/${slug}` },
]

const CATEGORY_SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

/** Адреси розділу /servis, які не є категоріями («legal» — категорія, тому її тут немає). */
const RESERVED_SERVIS_SEGMENTS = new Set([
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

/** Старе посилання /servis/?category=<slug> → /servis/<slug>; решта параметрів зберігається. */
function legacyCategoryTarget(pathname: string, search: string): { pathname: string; search: string } | null {
  if (pathname !== '/servis' && pathname !== '/servis/') return null
  const params = new URLSearchParams(search)
  const category = (params.get('category') || '').trim()
  if (!CATEGORY_SLUG.test(category) || RESERVED_SERVIS_SEGMENTS.has(category)) return null
  params.delete('category')
  const rest = params.toString()
  return { pathname: `/servis/${category}`, search: rest ? `?${rest}` : '' }
}

function apiOrigin(): string {
  return (
    process.env.API_INTERNAL_URL?.replace(/\/$/, '') ||
    process.env.NEXT_PUBLIC_API_URL?.replace(/\/$/, '') ||
    'http://127.0.0.1:8091'
  )
}

function publicURL(request: NextRequest, pathname: string, search: string): string {
  const { protocol } = request.nextUrl
  const forwardedHost = request.headers.get('x-forwarded-host')
  const proto = (
    forwardedHost
      ? request.headers.get('x-forwarded-proto') || 'https'
      : protocol.replace(/:$/, '') || 'http'
  )
    .split(',')[0]
    .trim()
  if (forwardedHost) {
    let publicHost = forwardedHost.split(',')[0].trim().replace(/:\d+$/, '').toLowerCase()
    if (publicHost === 'www.gaido-ua.com') publicHost = 'gaido-ua.com'
    return `${proto}://${publicHost}${pathname}${search}`
  }
  const origin = request.nextUrl.origin.replace(/\/$/, '')
  if (origin.includes('://www.gaido-ua.com')) {
    return `${origin.replace('://www.gaido-ua.com', '://gaido-ua.com')}${pathname}${search}`
  }
  return `${origin}${pathname}${search}`
}

async function canonicalExcursionRedirect(ref: string): Promise<{ kind: 'excursion' | 'tour'; slug: string } | null> {
  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), 1500)
  try {
    const res = await fetch(`${apiOrigin()}/api/v1/excursions/${encodeURIComponent(ref)}`, {
      signal: ctrl.signal,
      cache: 'no-store',
    })
    if (res.status === 301) {
      const moved = (res.headers.get('x-moved-to-tour') || '').trim()
      if (moved) return { kind: 'tour', slug: moved }
      const data = (await res.json().catch(() => ({}))) as { migrated_tour_slug?: string }
      if (data.migrated_tour_slug) return { kind: 'tour', slug: data.migrated_tour_slug }
      return null
    }
    if (!res.ok) return null
    const data = (await res.json()) as { slug?: string }
    const slug = (data.slug || '').trim()
    return slug ? { kind: 'excursion', slug } : null
  } catch {
    return null
  } finally {
    clearTimeout(timer)
  }
}

async function canonicalTourSlug(ref: string): Promise<string | null> {
  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), 1500)
  try {
    const res = await fetch(`${apiOrigin()}/api/v1/tours/${encodeURIComponent(ref)}`, {
      signal: ctrl.signal,
      cache: 'no-store',
    })
    if (!res.ok) return null
    const data = (await res.json()) as { slug?: string }
    const slug = (data.slug || '').trim()
    return slug || null
  } catch {
    return null
  } finally {
    clearTimeout(timer)
  }
}

async function canonicalProfileSlug(space: string, slug: string): Promise<string | null> {
  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), 1500)
  try {
    const res = await fetch(
      `${apiOrigin()}/api/v1/seo/profile-alias?space=${encodeURIComponent(space)}&slug=${encodeURIComponent(slug)}`,
      { signal: ctrl.signal, cache: 'no-store' },
    )
    if (!res.ok) return null
    const data = (await res.json()) as { redirect?: boolean; current_slug?: string }
    const current = (data.current_slug || '').trim()
    if (!data.redirect || !current || current === slug) return null
    return current
  } catch {
    return null
  } finally {
    clearTimeout(timer)
  }
}

async function isActiveCitySlug(slug: string): Promise<boolean> {
  const ctrl = new AbortController()
  const timer = setTimeout(() => ctrl.abort(), 1500)
  try {
    const res = await fetch(`${apiOrigin()}/api/v1/geo/cities/${encodeURIComponent(slug)}`, {
      signal: ctrl.signal,
      cache: 'no-store',
    })
    return res.ok
  } catch {
    return false
  } finally {
    clearTimeout(timer)
  }
}

/**
 * Sitemap and Go canonicals use a trailing slash only on /, /svit/, /servis/, /vezu/.
 * Nested pages stay without a slash so the URL that returns 200 is the canonical.
 * Short /svit/{city} and phantom /svit/city/{slug}/guides|excursions redirect to the city page.
 */
export async function middleware(request: NextRequest) {
  if (request.method !== 'GET' && request.method !== 'HEAD') {
    return NextResponse.next()
  }
  const host = (request.headers.get('host') || '').replace(/:\d+$/, '').toLowerCase()
  const { pathname, search } = request.nextUrl

  const category = legacyCategoryTarget(pathname, search)
  if (category) {
    return NextResponse.redirect(publicURL(request, category.pathname, category.search), 301)
  }

  const tail = pathname.match(CITY_TAIL)
  if (tail) {
    return NextResponse.redirect(publicURL(request, `/svit/city/${tail[1]}`, search), 308)
  }

  for (const rule of PROFILE_PAGES) {
    const match = pathname.match(rule.re)
    if (!match) continue
    const prefix = match[1]
    const slug = match[2]
    const canonical = await canonicalProfileSlug(rule.space, slug)
    if (canonical && canonical !== slug) {
      return NextResponse.redirect(publicURL(request, rule.path(canonical, prefix), search), 301)
    }
  }

  const excursion = pathname.match(EXCURSION_PAGE)
  if (excursion) {
    const resolved = await canonicalExcursionRedirect(excursion[1])
    if (resolved?.kind === 'tour') {
      return NextResponse.redirect(publicURL(request, `/svit/tour/${resolved.slug}`, search), 301)
    }
    if (resolved?.kind === 'excursion' && /^\d+$/.test(excursion[1]) && resolved.slug !== excursion[1]) {
      return NextResponse.redirect(publicURL(request, `/svit/excursion/${resolved.slug}`, search), 308)
    }
  }

  const tour = pathname.match(TOUR_PAGE)
  if (tour && /^\d+$/.test(tour[1])) {
    const canonical = await canonicalTourSlug(tour[1])
    if (canonical && canonical !== tour[1]) {
      return NextResponse.redirect(publicURL(request, `/svit/tour/${canonical}`, search), 301)
    }
  }

  const short = pathname.match(SHORT_CITY)
  if (short && !RESERVED_SVIT_SEGMENTS.has(short[1].toLowerCase())) {
    if (await isActiveCitySlug(short[1])) {
      return NextResponse.redirect(publicURL(request, `/svit/city/${short[1]}`, search), 308)
    }
  }

  let pathnameOut = pathname
  let changed = false
  if (SECTION_ROOTS.has(pathname)) {
    pathnameOut = `${pathname}/`
    changed = true
  } else if (pathname.length > 1 && pathname.endsWith('/') && !SECTION_ROOT_SLASH.has(pathname)) {
    pathnameOut = pathname.replace(/\/+$/, '') || '/'
    changed = true
  }
  let publicHost = host
  if (publicHost === 'www.gaido-ua.com') {
    publicHost = 'gaido-ua.com'
    changed = true
  }
  if (!changed) return NextResponse.next()
  return NextResponse.redirect(publicURL(request, pathnameOut, search), 308)
}

export const config = {
  matcher: [
    '/((?!api/|_next/|fonts/|images/|favicon\\.png|apple-touch-icon\\.png|icons\\.svg|logo(?:-mark)?\\.svg|robots\\.txt|sitemap\\.xml).*)',
  ],
}
