import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { TransportNoticeSettings } from '@gaido/api-client/api/types/transport'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { IdentitiesCard } from '@gaido/ui-primitives/AuthForms'
import { pageTitle } from '@gaido/site-urls/brand'
import { Seo } from '../../lib/seo'

const EMAILS: { id: keyof TransportNoticeSettings; name: string }[] = [
  { id: 'moderation_email', name: 'Рішення модератора щодо рейсу' },
  { id: 'cancellation_email', name: 'Підтвердження скасування рейсу або виїздів' },
]

function NoticeSettings() {
  const qc = useQueryClient()
  const key = ['transport-notice-settings']
  const { data, isError, error } = useQuery({ queryKey: key, queryFn: () => transportApi.noticeSettings() })
  const save = useMutation({
    mutationFn: (s: TransportNoticeSettings) => transportApi.saveNoticeSettings(s),
    onSuccess: (s) => qc.setQueryData(key, s),
  })
  const failed = error ?? save.error
  return (
    <section className="card space-y-2 p-5 text-sm">
      <h2 className="font-medium">Листи на пошту</h2>
      {EMAILS.map((e) => (
        <label key={e.id} className="flex min-h-11 items-center gap-3">
          <input
            type="checkbox"
            className="h-5 w-5 accent-teal-deep"
            checked={(save.isPending ? save.variables : data)?.[e.id] ?? false}
            disabled={!data || save.isPending}
            onChange={(ev) => save.mutate({ ...data!, [e.id]: ev.target.checked })}
          />
          {e.name}
        </label>
      ))}
      <p className="text-muted">Сповіщення на сайті надходять завжди. Пасажирам ми завжди пишемо про скасування та зміни їхніх поїздок.</p>
      {(isError || save.isError) && <p role="alert" className="text-red-700">{formatApiError(failed)}</p>}
    </section>
  )
}

export default function SettingsAccountPage() {
  const { data: me } = useMe()
  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <Seo title={pageTitle('Налаштування')} path="/account/settings" noIndex />
      <h1 className="section-title-sm">Налаштування</h1>
      <section className="card space-y-1 p-5 text-sm">
        <h2 className="font-medium">Дані входу</h2>
        <p className="break-words">
          <span className="text-muted">Email: </span>
          {me?.email}
        </p>
      </section>
      {me?.roles?.includes('ROLE_CARRIER') && <NoticeSettings />}
      <IdentitiesCard />
    </div>
  )
}
