import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { notificationsApi, type NotificationItem } from '@gaido/api-client/api/notifications'
import { useNotifications } from '@gaido/api-client/hooks/useNotifications'
import { isTransportNotice, transportNotice } from '@gaido/api-client/transportNotice'
import { transportUrl } from '@gaido/site-urls/site'
import { classifiedPath, MY_CLASSIFIEDS_PATH } from '../lib/classifieds'

const LABELS: Record<string, string> = {
  EXCURSION_APPROVED: 'Екскурсію схвалено',
  EXCURSION_REJECTED: 'Екскурсію відхилено',
  SUBSCRIPTION_ACTIVATED: 'Підписку активовано',
  SUBSCRIPTION_EXPIRED: 'Підписка закінчилась',
  NEW_REVIEW: 'Новий відгук',
  INQUIRY_NEW: 'Нова заявка від туриста',
  INQUIRY_MESSAGE: 'Нове повідомлення в заявці',
  INQUIRY_HELP: 'Запит допомоги в чаті',
  REVIEW_COMMENT: 'Відповідь на відгук',
  REVIEW_DISPUTE: 'Оскарження відгуку',
  JOB_EXPIRING: 'Термін вакансії спливає',
  CLASSIFIED_PUBLISHED: 'Оголошення опубліковано',
  CLASSIFIED_REJECTED: 'Оголошення відхилено',
  CLASSIFIED_UNPUBLISHED: 'Оголошення знято з публікації',
  CLASSIFIED_EXPIRING: 'Термін оголошення спливає',
}

type DisputePayload = {
  review_id?: number
  guide_name?: string
  excursion_title?: string
  text_preview?: string
  rating?: number
}

function parsePayload(raw: string): DisputePayload | null {
  try {
    return JSON.parse(raw) as DisputePayload
  } catch {
    return null
  }
}

function JobExpiringBody({ payload }: { payload: string }) {
  const data = parsePayload(payload) as { title?: string } | null
  return (
    <div className="mt-2 space-y-1 text-sm text-ink">
      {data?.title && <p className="wrap-anywhere">{data.title}</p>}
      <Link to="/account/provider#vakansii" className="link-accent text-sm">Відкрити вакансії</Link>
    </div>
  )
}

function ClassifiedBody({ type, payload }: { type: string; payload: string }) {
  const data = parsePayload(payload) as { classified_id?: number; title?: string; slug?: string; reason?: string } | null
  const published = type === 'CLASSIFIED_PUBLISHED' && data?.classified_id
  return (
    <div className="mt-2 space-y-1 text-sm text-ink">
      {data?.title && <p className="wrap-anywhere">{data.title}</p>}
      {data?.reason && <p className="wrap-anywhere">Причина: {data.reason}</p>}
      <Link
        to={published ? classifiedPath({ id: data.classified_id!, slug: data.slug ?? '' }) : MY_CLASSIFIEDS_PATH}
        className="link-accent text-sm"
      >
        {published ? 'Переглянути оголошення' : 'Мої оголошення'}
      </Link>
    </div>
  )
}

function TransportBody({ item }: { item: NotificationItem }) {
  const { lines, path } = transportNotice(item)
  return (
    <div className="mt-2 space-y-1 text-sm text-ink">
      {lines.map((line) => <p key={line} className="whitespace-pre-line [overflow-wrap:anywhere]">{line}</p>)}
      <a href={transportUrl(path)} className="inline-block underline">Відкрити в розділі перевезень</a>
    </div>
  )
}

function NotificationBody({ item }: { item: NotificationItem }) {
  if (isTransportNotice(item)) return <TransportBody item={item} />
  if (item.type.startsWith('CLASSIFIED_')) return <ClassifiedBody type={item.type} payload={item.payload} />
  if (item.type === 'JOB_EXPIRING') return <JobExpiringBody payload={item.payload} />
  if (item.type !== 'REVIEW_DISPUTE') return null
  const data = parsePayload(item.payload)
  if (!data) return null
  return (
    <div className="mt-2 space-y-1 text-sm text-stone-700">
      {data.guide_name && <p>Гід: {data.guide_name}</p>}
      {data.excursion_title && <p>Екскурсія: {data.excursion_title}</p>}
      {typeof data.rating === 'number' && <p>Оцінка: {data.rating} ★</p>}
      {data.text_preview && <p className="whitespace-pre-wrap">{data.text_preview}</p>}
    </div>
  )
}

export default function NotificationsPanel() {
  const { data = [], unread, isLoading } = useNotifications()
  const qc = useQueryClient()
  const mark = useMutation({
    mutationFn: (id: number) => notificationsApi.markRead(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notifications'] }),
  })

  return (
    <div className="card space-y-3">
      <div className="flex items-center justify-between gap-2">
        <h2 className="font-display text-xl font-bold">Сповіщення</h2>
        {unread > 0 && (
          <span className="rounded-full bg-brand-100 px-2 py-0.5 text-xs font-medium text-brand-800">
            {unread} нових
          </span>
        )}
      </div>
      {isLoading && <p className="text-sm text-muted">Завантаження…</p>}
      {!isLoading && data.length === 0 && (
        <p className="text-sm text-muted">Поки немає сповіщень</p>
      )}
      <ul className="space-y-2">
        {data.map((n) => (
          <li
            key={n.id}
            className={`rounded-xl border px-3 py-2 text-sm ${n.read_at ? 'border-border bg-surface' : 'border-brand-200 bg-brand-50/40'}`}
          >
            <div className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="font-medium text-ink">{LABELS[n.type] ?? transportNotice(n).title}</p>
                <NotificationBody item={n} />
                <p className="mt-1 text-xs text-muted">
                  {new Date(n.created_at).toLocaleString('uk-UA')}
                </p>
              </div>
              {!n.read_at && (
                <button
                  type="button"
                  className="min-h-11 shrink-0 text-xs text-teal-deep hover:underline"
                  disabled={mark.isPending}
                  onClick={() => mark.mutate(n.id)}
                >
                  Прочитано
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}
