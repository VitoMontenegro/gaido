import { useQuery } from '@tanstack/react-query'
import { homeApi } from '@gaido/api-client/api/home'
import { queryKeys } from '@gaido/api-client/api/queryKeys'

/** Опублікована головна: спільний запит сторінки та шапки порталу. */
export function useHomePage() {
  return useQuery({ queryKey: queryKeys.home, queryFn: homeApi.page, staleTime: 60_000 })
}

/** Записи підбірок і відгуки. Окремий запит: головна показується, не чекаючи на каталоги. */
export function useHomeFeed() {
  return useQuery({ queryKey: queryKeys.homeFeed, queryFn: homeApi.feed, staleTime: 60_000 })
}
