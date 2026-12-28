import { useState } from 'react'
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { adminApi, type AdminTransportReview } from '@gaido/api-client/api/admin'
import { REFUSAL_REASON_MAX, REFUSAL_REASON_MIN } from '@gaido/api-client/api/classifieds'
import { formatApiError } from '@gaido/api-client/api/http'
import type { TransportReviewStatus } from '@gaido/api-client/api/transportBooking'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { ListShell, statusBadge } from './AdminEntityLists'

const LIST_KEY = 'mod-transport-reviews'
const PAGE_SIZE = 20

const STATUS_LABELS: Record<TransportReviewStatus, string> = {
  PENDING: 'На модерації',
  PUBLISHED: 'Опубліковано',
  REJECTED: 'Відхилено',
}

const FILTERS: { id: TransportReviewStatus | undefined; label: string }[] = [
  { id: 'PENDING', label: 'На модерації' },
  { id: 'PUBLISHED', label: 'Опубліковані' },
  { id: 'REJECTED', label: 'Відхилені' },
  { id: undefined, label: 'Усі' },
]

type Action = { kind: 'publish' } | { kind: 'reject'; reason: string }

/** Черга відгуків пасажирів про перевізників. */
export default function AdminTransportReviews() {
  const [status, setStatus] = useState<TransportReviewStatus | undefined>('PENDING')
  const list = useInfiniteQuery({
    queryKey: [LIST_KEY, status ?? ''],
    queryFn: ({ pageParam }) => adminApi.modTransportReviews({ status, limit: PAGE_SIZE, offset: pageParam }),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
    // Список не оновлюється сам: модератор вирішує саме про той текст, який бачить.
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
  // Якщо черга зсунулась між сторінками, той самий відгук не показуємо двічі.
  const items = [...new Map((list.data?.pages ?? []).flatMap((p) => p.items).map((r) => [r.id, r])).values()]

  return (
    <ListShell
      title="Відгуки про перевезення"
      count={list.data?.pages.at(-1)?.total}
      toolbar={
        <div className="flex flex-wrap gap-2 border-b border-divider px-4 py-3">
          {FILTERS.map((f) => (
            <button
              key={f.label}
              type="button"
              aria-pressed={status === f.id}
              className={status === f.id ? 'btn-primary' : 'btn-secondary'}
              onClick={() => setStatus(f.id)}
            >
              {f.label}
            </button>
          ))}
        </div>
      }
      footer={list.hasNextPage && (
        <div className="border-t border-divider px-4 py-3">
          <button type="button" className="btn-secondary" disabled={list.isFetchingNextPage} onClick={() => void list.fetchNextPage()}>
            {list.isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}
          </button>
        </div>
      )}
    >
      {list.isPending && <p className="px-4 py-4 text-sm text-muted">Завантаження…</p>}
      {list.isError && <p role="alert" className="px-4 py-4 text-sm text-red-700">Не вдалося завантажити відгуки: {formatApiError(list.error)}</p>}
      {list.isSuccess && items.length === 0 && <p className="px-4 py-4 text-sm text-muted">Відгуків немає</p>}
      <div className="divide-y divide-divider">
        {items.map((r) => <ReviewCard key={`${r.id}-${r.revision}-${r.status}`} review={r} />)}
      </div>
    </ListShell>
  )
}

function ReviewCard({ review: r }: { review: AdminTransportReview }) {
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [rejecting, setRejecting] = useState(false)
  const [reason, setReason] = useState('')

  const action = useMutation({
    mutationFn: (a: Action) =>
      a.kind === 'publish' ? adminApi.publishTransportReview(r.id, r.revision) : adminApi.rejectTransportReview(r.id, a.reason),
    onSuccess: (_, a) => notify(a.kind === 'publish' ? 'Відгук опубліковано.' : 'Відгук відхилено.'),
    onError: (error) => notify(formatApiError(error), 'error'),
    // Після конфлікту версій список показує новий текст автора.
    onSettled: () => qc.invalidateQueries({ queryKey: [LIST_KEY] }),
  })
  const reasonId = `transport-review-reason-${r.id}`

  return (
    <article className="space-y-3 px-4 py-4 text-sm [overflow-wrap:anywhere]" aria-label={`Відгук №${r.id}`}>
      <div className="flex flex-wrap items-center gap-2 text-xs">
        <span className={`rounded-full px-2 py-0.5 font-medium ${statusBadge(r.status)}`}>{STATUS_LABELS[r.status]}</span>
        <span className="font-medium">{r.rating} з 5</span>
        <span className="text-stone-500">№{r.id} · {new Date(r.updated_at).toLocaleString('uk-UA', { dateStyle: 'medium', timeStyle: 'short' })}</span>
      </div>
      <p>
        <strong>{r.author_name || r.author_login}</strong> ({r.author_login}) про перевізника <strong>{r.carrier_name}</strong>
      </p>
      <p className="text-stone-600">
        {r.route ? `${r.route.from.name} → ${r.route.to.name}` : 'Маршрут невідомий'}
        {r.booking && ` · бронювання №${r.booking.id}${r.booking.depart_on ? `, виїзд ${r.booking.depart_on}` : ''}`}
      </p>
      {!r.booking && <p className="text-amber-800">Бронювання немає: поїздку не підтверджено або рейс видалено.</p>}
      <p className="whitespace-pre-wrap text-stone-700">{r.body || 'Без тексту'}</p>
      {r.reject_reason && <p className="text-red-700">Причина відмови: {r.reject_reason}</p>}

      {rejecting ? (
        <form
          className="space-y-2"
          onSubmit={(e) => {
            e.preventDefault()
            if (!action.isPending) action.mutate({ kind: 'reject', reason: reason.trim() })
          }}
        >
          <label htmlFor={reasonId} className="font-medium">Причина (її побачить автор)</label>
          <textarea
            id={reasonId}
            className="input min-h-20"
            value={reason}
            maxLength={REFUSAL_REASON_MAX}
            required
            autoFocus
            onChange={(e) => setReason(e.target.value)}
          />
          <div className="flex flex-wrap gap-2">
            <button type="submit" className="btn-primary" disabled={action.isPending || reason.trim().length < REFUSAL_REASON_MIN}>
              {r.status === 'PUBLISHED' ? 'Зняти з публікації' : 'Відхилити'}
            </button>
            <button type="button" className="btn-secondary" onClick={() => setRejecting(false)}>Скасувати</button>
          </div>
        </form>
      ) : (
        <div className="flex flex-wrap gap-2">
          {r.status !== 'PUBLISHED' && (
            <button type="button" className="btn-primary" disabled={action.isPending} onClick={() => action.mutate({ kind: 'publish' })}>Опублікувати</button>
          )}
          {r.status !== 'REJECTED' && (
            <button type="button" className="btn-secondary" disabled={action.isPending} onClick={() => setRejecting(true)}>
              {r.status === 'PUBLISHED' ? 'Зняти з публікації' : 'Відхилити'}
            </button>
          )}
        </div>
      )}
    </article>
  )
}
