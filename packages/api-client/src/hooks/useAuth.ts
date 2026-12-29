import { useQuery, useQueryClient } from '@tanstack/react-query'
import { authApi, type MeUser } from '../api/auth'
import { getAccessToken, setAccessToken, ApiClientError, bootstrapAuth } from '../api/http'

export function useMe() {
  const qc = useQueryClient()
  return useQuery({
    queryKey: ['me'],
    queryFn: async () => {
      try {
        return await authApi.me()
      } catch (error) {
        if (error instanceof ApiClientError && error.code === 'UNAUTHORIZED') {
          setAccessToken(null)
        }
        // Сесію не вдалося оновити через збій: людина досі увійшла, показуємо відоме.
        const known = qc.getQueryData<MeUser>(['me'])
        if (known && error instanceof ApiClientError && error.code === 'SESSION_UNAVAILABLE') return known
        throw error
      }
    },
    retry: false,
    enabled: !!getAccessToken(),
  })
}

export function useBootstrapAuth() {
  return useQuery({
    queryKey: ['auth-bootstrap'],
    queryFn: bootstrapAuth,
    staleTime: Infinity,
    retry: false,
  })
}

export function useHasRole(role: string) {
  const { data: me } = useMe()
  if (!me?.roles) return false
  if (me.roles.includes(role)) return true
  // ROLE_ADMIN має доступ до модераторських UI/API (Casbin g, ROLE_ADMIN, ROLE_MODERATOR)
  if (role === 'ROLE_MODERATOR' && me.roles.includes('ROLE_ADMIN')) return true
  return false
}
