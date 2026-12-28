import { describe, expect, it } from 'vitest'
import { businessQuery, catalogHref, hasExtraFilters, legacyCatalogHref, legacyHomeHref, readCatalogState } from './catalogUrl'

const p = (search: string) => new URLSearchParams(search)

describe('catalog state in the URL', () => {
  it('survives a round trip', () => {
    const state = readCatalogState({ category: 'beauty', city: 'berlin' }, p('country=de&q=манікюр&verified=1&online=1&jobs=1&sort=new&map=1'))
    expect(state).toEqual({ category: 'beauty', city: 'berlin', country: 'de', q: 'манікюр', verified: true, online: true, jobs: true, sort: 'new', map: true })
    const url = new URL(catalogHref(state), 'http://x')
    expect(url.pathname).toBe('/beauty/berlin')
    expect(readCatalogState({ category: 'beauty', city: 'berlin' }, url.searchParams)).toEqual(state)
  })

  it('keeps the city in the query while there is no category', () => {
    expect(catalogHref({ city: 'berlin' })).toBe('/katalog?city=berlin')
    expect(readCatalogState({}, p('city=berlin')).city).toBe('berlin')
    expect(catalogHref({})).toBe('/katalog')
  })

  it('ignores unknown values', () => {
    const state = readCatalogState({}, p('sort=price&verified=yes'))
    expect(state.sort).toBe('recommended')
    expect(state.verified).toBe(false)
    expect(hasExtraFilters(state)).toBe(false)
  })

  it('keeps the vacancy filter', () => {
    const state = readCatalogState({}, p('jobs=1'))
    expect(hasExtraFilters(state)).toBe(true)
    expect(catalogHref(state)).toBe('/katalog?jobs=1')
    expect(businessQuery(state, null)).toMatchObject({ jobs: '1' })
  })

  it('filters by country on any catalog page', () => {
    const state = readCatalogState({ category: 'beauty' }, p('country=de'))
    expect(catalogHref(state)).toBe('/beauty?country=de')
    expect(catalogHref({ country: 'de' })).toBe('/katalog?country=de')
    expect(hasExtraFilters(state)).toBe(true)
    expect(businessQuery(state, null)).toMatchObject({ category: 'beauty', country: 'de' })
  })

  it('asks for a group instead of a category on group pages', () => {
    const query = businessQuery(readCatalogState({ category: 'transport', city: 'berlin' }, p('')), null, true)
    expect(query).toMatchObject({ group: 'transport', city: 'berlin' })
    expect(query).not.toHaveProperty('category')
  })

  it('sends coordinates only when sorting by distance', () => {
    const point = { lat: 52.5, lng: 13.4 }
    expect(businessQuery(readCatalogState({}, p('')), point)).not.toHaveProperty('lat')
    expect(businessQuery(readCatalogState({}, p('sort=nearest')), point)).toMatchObject({ sort: 'nearest', lat: 52.5, lng: 13.4 })
  })
})

describe('legacyCatalogHref', () => {
  it.each([
    ['section=transport', '/transport-taxi'],
    ['section=places', '/ukrainian-places'],
    ['section=help&q=житло', '/help-ukrainians?q=%D0%B6%D0%B8%D1%82%D0%BB%D0%BE'],
    ['section=unknown', '/katalog'],
    ['category=beauty&section=help', '/beauty'],
    ['category=beauty&city=berlin&verified=1', '/beauty/berlin?verified=1'],
    ['format=online&availability=1', '/katalog?online=1'],
    ['format=mobile', '/katalog'],
    ['category=//evil.example', '/katalog'],
    ['category=forum&q=x', '/katalog?q=x'],
  ])('%s → %s', (search, expected) => {
    expect(legacyCatalogHref({}, p(search))).toBe(expected)
  })

  it('leaves current addresses alone', () => {
    expect(legacyCatalogHref({}, p('city=berlin&verified=1'))).toBeNull()
    expect(legacyCatalogHref({ category: 'legal' }, p('sort=new'))).toBeNull()
  })

  it('cleans old params on a category page', () => {
    expect(legacyCatalogHref({ category: 'beauty' }, p('section=help&sort=nearest'))).toBe('/beauty?sort=nearest')
    expect(legacyCatalogHref({ category: 'beauty' }, p('city=berlin'))).toBe('/beauty/berlin')
  })
})

describe('legacyHomeHref', () => {
  it.each([
    ['q=лікар', '/katalog?q=%D0%BB%D1%96%D0%BA%D0%B0%D1%80'],
    ['city=berlin&sort=new', '/katalog?city=berlin&sort=new'],
    ['map=1', '/katalog?map=1'],
    ['jobs=1&verified=1&online=1&utm_source=tg', '/katalog?jobs=1&verified=1&online=1&utm_source=tg'],
    ['category=beauty', '/beauty'],
    ['category=beauty&city=berlin&q=x', '/beauty/berlin?q=x'],
    ['section=transport&city=berlin', '/transport-taxi/berlin'],
  ])('%s → %s', (search, expected) => {
    expect(legacyHomeHref(p(search))).toBe(expected)
  })

  it('keeps the home page for other params', () => {
    expect(legacyHomeHref(p(''))).toBeNull()
    expect(legacyHomeHref(p('utm_source=tg&gclid=1'))).toBeNull()
  })
})
