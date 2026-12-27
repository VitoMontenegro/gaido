import { useQuery } from '@tanstack/react-query'
import { api, formatApiError } from '../api/http'

export type ContactTarget = 'guide' | 'tour' | 'carrier' | 'ride' | 'provider' | 'job' | 'classified'

export type ContactChannel =
  | 'phone'
  | 'email'
  | 'telegram'
  | 'whatsapp'
  | 'viber'
  | 'instagram'
  | 'facebook'
  | 'website'

export type RevealedContacts = Partial<Record<ContactChannel, string>>

/**
 * Контакти приходять окремим запитом після кліку, а не разом зі сторінкою.
 * Результат спільний для всіх блоків сторінки з тією самою ціллю.
 */
export function useRevealContacts(type: ContactTarget, id?: number) {
  const query = useQuery({
    queryKey: ['contacts', type, id],
    queryFn: () =>
      api<RevealedContacts>('/api/v1/contacts/reveal', {
        method: 'POST',
        body: JSON.stringify({ type, id }),
      }),
    enabled: false,
    retry: false,
    staleTime: Infinity,
  })
  return {
    contacts: query.data,
    loading: query.isFetching,
    error: query.isError
      ? formatApiError(query.error, { RATE_LIMITED: 'Ви відкрили забагато контактів. Спробуйте за годину.' })
      : '',
    reveal: () => {
      if (id && !query.isFetching && !query.data) void query.refetch()
    },
  }
}
