import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { notificationsApi } from '@gaido/api-client/api/notifications'
import { useNotifications } from '@gaido/api-client/hooks/useNotifications'
import { isTransportBookingNotice, isTransportNotice, transportNotice } from '@gaido/api-client/transportNotice'

const SHORT = 3

/** Нові сповіщення пасажира (bookings) або перевізника; прочитані — за кнопкою. */
export default function TransportNotices({ kind }: { kind: 'bookings' | 'rides' }) {
  const { data = [] } = useNotifications()
  const qc = useQueryClient()
  const [all, setAll] = useState(false)
  const mark = useMutation({
    mutationFn: (id: number) => notificationsApi.markRead(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notifications'] }),
  })
  const items = data
    .filter((n) => isTransportNotice(n) && isTransportBookingNotice(n) === (kind === 'bookings'))
    .sort((a, b) => b.id - a.id)
  if (!items.length) return null
  const shown = all ? items : items.filter((n) => !n.read_at).slice(0, SHORT)
  return (
    <section className="space-y-3" aria-label="Сповіщення">
      <h2 className="font-medium text-ink">Сповіщення</h2>
      <ul className="space-y-2">
        {shown.map((n) => {
          const { title, lines, path } = transportNotice(n)
          return (
            <li key={n.id} className={`card flex flex-wrap items-start justify-between gap-3 p-4 text-sm ${n.read_at ? '' : 'border-teal'}`}>
              <div className="min-w-0 space-y-1 [overflow-wrap:anywhere]">
                <p className="font-medium text-ink">{!n.read_at && <span className="sr-only">Нове: </span>}{title}</p>
                {lines.map((l) => <p key={l} className="whitespace-pre-line">{l}</p>)}
                <p className="text-xs text-muted">{new Date(n.created_at).toLocaleString('uk-UA', { dateStyle: 'short', timeStyle: 'short' })}</p>
                {path.endsWith('/edit') && <Link to={path} className="inline-flex min-h-11 items-center text-brand-700 hover:underline">Редагувати рейс</Link>}
              </div>
              {!n.read_at && (
                <button type="button" className="min-h-11 text-brand-700 hover:underline" disabled={mark.isPending} onClick={() => mark.mutate(n.id)}>Прочитано</button>
              )}
            </li>
          )
        })}
      </ul>
      {(all || items.length > shown.length) && (
        <button type="button" className="min-h-11 text-sm text-brand-700 hover:underline" onClick={() => setAll((v) => !v)}>
          {all ? 'Згорнути' : `Показати всі: ${items.length}`}
        </button>
      )}
    </section>
  )
}
