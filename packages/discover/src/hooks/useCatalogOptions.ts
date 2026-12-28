import { useMemo } from 'react'
import { useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { discoverApi } from '@gaido/api-client/api/discover'
import type { City } from '@gaido/api-client/api/types/catalog'
import type { SuggestOption } from '@gaido/ui-primitives/suggest'

const POPULAR_COUNTRY_SLUGS = ['de', 'pl', 'czechia', 'ua', 'at', 'lt', 'lv', 'ee']
const GEO_STALE = 300_000

export type PlaceOption = SuggestOption & {
  /** Slug країни; у міста — лише коли назва адреси є в кількох країнах. */
  country: string
  city: City | null
}

export function useCategories() {
  return useQuery({ queryKey: ['categories'], queryFn: () => discoverApi.categories(), staleTime: 60_000 })
}

export function useCategoryGroups() {
  return useQuery({ queryKey: ['category-groups'], queryFn: () => discoverApi.categoryGroups(), staleTime: 60_000 })
}

/** Країни й міста одним списком для поля «Місто або країна». */
export function usePlaceOptions() {
  const countries = useQuery({ queryKey: ['countries'], queryFn: () => catalogApi.countries(), staleTime: GEO_STALE })
  const cities = useQuery({ queryKey: ['all-cities'], queryFn: () => catalogApi.cities(), staleTime: GEO_STALE })

  const options = useMemo<PlaceOption[]>(() => {
    const countryItems = countries.data?.items ?? []
    const cityItems = cities.data?.items ?? []
    const byId = new Map(countryItems.map((c) => [c.id, c]))
    const slugs = new Map<string, number>()
    for (const c of cityItems) slugs.set(c.slug, (slugs.get(c.slug) ?? 0) + 1)
    return [
      ...countryItems.map((c) => ({ key: `country:${c.id}`, label: c.name, hint: 'країна', keywords: c.slug, country: c.slug, city: null })),
      ...cityItems.map((c) => {
        const country = byId.get(c.country_id ?? 0)
        return {
          key: `city:${c.id}`,
          label: c.name,
          hint: country?.name,
          keywords: c.slug,
          country: (slugs.get(c.slug) ?? 0) > 1 ? (country?.slug ?? '') : '',
          city: c,
        }
      }),
    ]
  }, [countries.data, cities.data])

  const popular = useMemo(
    () => POPULAR_COUNTRY_SLUGS.flatMap((slug) => options.find((o) => !o.city && o.country === slug) ?? []),
    [options],
  )

  const failed = countries.isError || cities.isError
  return {
    options,
    popular,
    loading: countries.isPending || cities.isPending,
    failed,
    retry: () => {
      if (countries.isError) void countries.refetch()
      if (cities.isError) void cities.refetch()
    },
  }
}

/** Запис списку, що відповідає місцю з адреси. */
export function findPlace(options: readonly PlaceOption[], city: string, country: string): PlaceOption | undefined {
  if (city) {
    const same = options.filter((o) => o.city?.slug === city)
    return same.find((o) => o.country === country) ?? same[0]
  }
  return country ? options.find((o) => !o.city && o.country === country) : undefined
}
