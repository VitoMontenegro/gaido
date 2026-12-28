import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import { serviceReviewsApi } from '@gaido/api-client/api/discover'

const HOME_COUNT = 9

export function useHomeReviews() {
  return useQuery({
    queryKey: ['service-reviews', 'home'],
    queryFn: () => serviceReviewsApi.list({ limit: HOME_COUNT }),
    staleTime: 60_000,
  })
}

/** Опубліковані відгуки порціями; providerId — лише про один бізнес. */
export function useServiceReviews(pageSize: number, providerId?: number) {
  const query = useInfiniteQuery({
    queryKey: ['service-reviews', 'list', providerId ?? 0, pageSize],
    queryFn: ({ pageParam }) => serviceReviewsApi.list({ provider_id: providerId, limit: pageSize, offset: pageParam }),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
  })
  // Поки гортають, нові відгуки зсувають сторінки — повтори прибираємо.
  const items = [...new Map(query.data?.pages.flatMap((page) => page.items).map((r) => [r.id, r])).values()]
  return { ...query, items, total: query.data?.pages.at(-1)?.total ?? 0 }
}
