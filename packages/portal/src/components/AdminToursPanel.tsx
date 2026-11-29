import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toursApi, type AdminTour, type TourCategory, type TourFields } from '@gaido/api-client/api/tours'
import { formatApiError } from '@gaido/api-client/api/http'
import { guidesUrl } from '@gaido/site-urls/site'

type Sub = 'review' | 'all' | 'categories' | 'organizers'

const QUEUES = [
  { id: 'review', label: 'На погодженні' },
  { id: 'published', label: 'Опубліковані' },
  { id: 'draft', label: 'Чернетки' },
  { id: 'rejected', label: 'Відхилені' },
  { id: 'all', label: 'Усі' },
] as const

const STATUS_LABEL: Record<string, string> = {
  DRAFT: 'Чернетка',
  PENDING: 'На погодженні',
  PUBLISHED: 'Опубліковано',
  REJECTED: 'Відхилено',
}

function fmtDate(s?: string | null) {
  if (!s) return ''
  return new Date(s).toLocaleDateString('uk-UA', { day: 'numeric', month: 'short', year: 'numeric' })
}

function fmtRange(a: string, b: string) {
  const o: Intl.DateTimeFormatOptions = { timeZone: 'UTC', day: 'numeric', month: 'short', year: 'numeric' }
  return `${new Date(`${a}T00:00:00Z`).toLocaleDateString('uk-UA', o)} – ${new Date(`${b}T00:00:00Z`).toLocaleDateString('uk-UA', o)}`
}

/**
 * Тури в адмінці: ручне погодження після офлайн-домовленості про платне розміщення,
 * довідник категорій і організатори.
 */
export default function AdminToursPanel() {
  const [sub, setSub] = useState<Sub>('review')
  const [queue, setQueue] = useState<string>('review')
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2">
        {(
          [
            ['review', 'Тури'],
            ['categories', 'Категорії'],
            ['organizers', 'Організатори'],
          ] as const
        ).map(([id, label]) => (
          <button key={id} type="button" className={sub === id ? 'btn-primary text-sm' : 'btn-secondary text-sm'} onClick={() => setSub(id)}>
            {label}
          </button>
        ))}
      </div>
      {sub === 'review' && (
        <>
          <div className="flex flex-wrap gap-2">
            {QUEUES.map((q) => (
              <button key={q.id} type="button" className={queue === q.id ? 'rounded-xl bg-ink px-3 py-1.5 text-sm text-white' : 'rounded-xl border border-border px-3 py-1.5 text-sm'} onClick={() => setQueue(q.id)}>
                {q.label}
              </button>
            ))}
          </div>
          <p className="text-xs text-stone-500">
            Розміщення платне; оплата й умови узгоджуються поза сайтом. Погоджуйте тур після домовленості з організатором.
          </p>
          <ToursQueue queue={queue} />
        </>
      )}
      {sub === 'categories' && <CategoriesEditor />}
      {sub === 'organizers' && <OrganizersList />}
    </div>
  )
}

function ToursQueue({ queue }: { queue: string }) {
  const [openId, setOpenId] = useState<number | null>(null)
  const { data, isLoading, isError, error } = useQuery({ queryKey: ['admin-tours', queue], queryFn: () => toursApi.adminList(queue) })
  const items = data?.items ?? []
  if (isLoading) return <div className="card text-sm text-stone-500">Завантаження…</div>
  if (isError) return <div className="card text-sm text-red-600">{formatApiError(error)}</div>
  if (!items.length) return <div className="card text-sm text-stone-500">Немає турів у цій черзі.</div>
  return (
    <ul className="space-y-2">
      {items.map((t) => (
        <li key={t.id} className="card space-y-2">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="min-w-0">
              <p className="font-medium">{t.title}</p>
              <p className="text-sm text-stone-600">
                {t.organizer_name} · {STATUS_LABEL[t.status] ?? t.status}
                {t.changes_status === 'pending' && ' · зміни на погодженні'}
                {t.pending_departures > 0 && ` · нових дат на погодженні: ${t.pending_departures}`}
                {t.submitted_at && ` · надіслано ${fmtDate(t.submitted_at)}`}
              </p>
            </div>
            <button type="button" className="btn-secondary text-sm" onClick={() => setOpenId(openId === t.id ? null : t.id)}>
              {openId === t.id ? 'Згорнути' : 'Розглянути'}
            </button>
          </div>
          {openId === t.id && <TourReview id={t.id} />}
        </li>
      ))}
    </ul>
  )
}

function FieldsSummary({ f, title }: { f: TourFields; title: string }) {
  return (
    <div className="rounded-xl border border-border p-3 text-sm">
      <p className="mb-1 font-medium">{title}</p>
      <dl className="grid gap-1">
        <Row k="Назва" v={f.title} />
        <Row k="Тривалість" v={`${f.duration_days} дн.`} />
        <Row k="Ціна" v={`${f.price} ${f.currency}`} />
        <Row k="Учасників" v={String(f.max_participants)} />
        <Row k="Напрямок" v={f.destination || '—'} />
        <Row k="Маршрут" v={`${f.content?.start_city || '—'} → ${f.content?.end_city || '—'}`} />
        <Row k="Умови бронювання" v={f.content?.booking_terms ? 'є' : 'немає'} />
        <Row k="Фото (мін. 3)" v={String(f.content?.gallery?.length ?? 0)} />
        <Row k="Програма" v={`${f.content?.program?.length ?? 0} дн.`} />
        <Row k="Короткий опис" v={f.content?.summary || '—'} />
      </dl>
    </div>
  )
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-stone-500">{k}</dt>
      <dd className="text-right">{v}</dd>
    </div>
  )
}

function TourReview({ id }: { id: number }) {
  const qc = useQueryClient()
  const [note, setNote] = useState('')
  const { data: t, isLoading } = useQuery({ queryKey: ['admin-tour', id], queryFn: () => toursApi.adminGet(id) })
  const done = (res: AdminTour) => {
    qc.setQueryData(['admin-tour', id], res)
    void qc.invalidateQueries({ queryKey: ['admin-tours'] })
    setNote('')
  }
  const approve = useMutation({ mutationFn: () => toursApi.adminApprove(id), onSuccess: done })
  const reject = useMutation({ mutationFn: () => toursApi.adminReject(id, note), onSuccess: done })
  const unpublish = useMutation({ mutationFn: () => toursApi.adminUnpublish(id, note), onSuccess: done })
  const err = approve.error ?? reject.error ?? unpublish.error
  if (isLoading || !t) return <p className="text-sm text-stone-500">Завантаження…</p>

  const reviewable = t.status === 'PENDING' || t.changes_status === 'pending' || t.pending_departures > 0
  const deps = (t.departures ?? []).filter((d) => d.status !== 'cancelled')
  const previewHref = guidesUrl(`/tour/${t.slug || t.id}?preview=1`)

  return (
    <div className="space-y-3 border-t border-divider pt-3">
      <div className="grid gap-3 md:grid-cols-2">
        {t.live && <FieldsSummary f={t.live} title={t.status === 'PUBLISHED' ? 'Опублікована версія' : 'Поточна версія'} />}
        {t.draft && <FieldsSummary f={t.draft} title="Зміни на погодженні" />}
      </div>
      {t.organizer && (
        <p className="text-sm">
          Організатор: <span className="font-medium">{t.organizer.name}</span> ({t.organizer.kind === 'organization' ? 'організація' : 'приватна особа'})
          {[t.organizer.phone, t.organizer.email, t.organizer.telegram].filter(Boolean).length > 0 && ` · ${[t.organizer.phone, t.organizer.email, t.organizer.telegram].filter(Boolean).join(' · ')}`}
        </p>
      )}
      <div className="text-sm">
        <p className="font-medium">Заїзди</p>
        <ul className="mt-1 space-y-0.5">
          {deps.length === 0 && <li className="text-stone-500">Немає</li>}
          {deps.map((d) => (
            <li key={d.id} className={d.status === 'pending' ? 'font-medium text-amber-800' : ''}>
              {fmtRange(d.start_date, d.end_date)} · {d.status === 'pending' ? 'на погодженні' : d.status === 'approved' ? 'погоджено' : 'чернетка'} · місць {d.seats_available}
            </li>
          ))}
        </ul>
      </div>
      <a href={previewHref} target="_blank" rel="noreferrer" className="inline-block text-sm text-teal hover:underline">
        Відкрити попередній перегляд →
      </a>
      <textarea className="input min-h-20" placeholder="Коментар для організатора (обовʼязковий для відмови)" value={note} onChange={(e) => setNote(e.target.value)} />
      <div className="flex flex-wrap gap-2">
        {reviewable && (
          <>
            <button type="button" className="btn-primary text-sm" disabled={approve.isPending} onClick={() => approve.mutate()}>
              Погодити й опублікувати
            </button>
            <button type="button" className="btn-secondary text-sm" disabled={reject.isPending || note.trim().length < 3} onClick={() => reject.mutate()}>
              Відхилити
            </button>
          </>
        )}
        {t.status === 'PUBLISHED' && (
          <button type="button" className="rounded-xl border border-red-200 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50" disabled={unpublish.isPending} onClick={() => window.confirm('Зняти тур з публікації?') && unpublish.mutate()}>
            Зняти з публікації
          </button>
        )}
      </div>
      {err && <p className="text-sm text-red-600">{formatApiError(err)}</p>}
    </div>
  )
}

const EMPTY_CAT: Partial<TourCategory> = { name: '', slug: '', group: 'main', sort_order: 100, is_active: true, seo_title: '', seo_description: '', intro: '' }

function CategoriesEditor() {
  const qc = useQueryClient()
  const { data, isLoading } = useQuery({ queryKey: ['admin-tour-categories'], queryFn: () => toursApi.adminCategories() })
  const [edit, setEdit] = useState<Partial<TourCategory> | null>(null)
  const save = useMutation({
    mutationFn: (c: Partial<TourCategory>) => toursApi.adminSaveCategory(c),
    onSuccess: () => {
      setEdit(null)
      void qc.invalidateQueries({ queryKey: ['admin-tour-categories'] })
      void qc.invalidateQueries({ queryKey: ['tour-categories'] })
    },
  })
  const remove = useMutation({
    mutationFn: (id: number) => toursApi.adminDeleteCategory(id),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin-tour-categories'] }),
  })
  const groups = data?.groups ?? []
  const items = data?.items ?? []
  if (isLoading) return <div className="card text-sm text-stone-500">Завантаження…</div>
  return (
    <div className="space-y-4">
      <p className="text-sm text-stone-600">
        Категорії керують фільтрами каталогу й тематичними добірками (/tours/адреса). Їх можна додавати й змінювати без змін коду. Вимкнена
        категорія зникає з фільтрів і організаторів, але привʼязки турів зберігаються.
      </p>
      <button type="button" className="btn-primary text-sm" onClick={() => setEdit({ ...EMPTY_CAT })}>
        Додати категорію
      </button>
      {edit && (
        <form
          className="card space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate(edit)
          }}
        >
          <div className="grid gap-3 sm:grid-cols-2">
            <label className="text-sm">
              <span className="mb-1 block">Назва *</span>
              <input className="input" value={edit.name ?? ''} onChange={(e) => setEdit({ ...edit, name: e.target.value })} />
            </label>
            <label className="text-sm">
              <span className="mb-1 block">Адреса (slug)</span>
              <input className="input" value={edit.slug ?? ''} onChange={(e) => setEdit({ ...edit, slug: e.target.value })} placeholder="з назви, латиницею" />
            </label>
            <label className="text-sm">
              <span className="mb-1 block">Група *</span>
              <select className="input" value={edit.group} onChange={(e) => setEdit({ ...edit, group: e.target.value as TourCategory['group'] })}>
                {groups.map((g) => (
                  <option key={g.code} value={g.code}>
                    {g.label}
                  </option>
                ))}
              </select>
            </label>
            <label className="text-sm">
              <span className="mb-1 block">Порядок</span>
              <input className="input" inputMode="numeric" value={edit.sort_order ?? 0} onChange={(e) => setEdit({ ...edit, sort_order: Number(e.target.value) || 0 })} />
            </label>
            <label className="text-sm sm:col-span-2">
              <span className="mb-1 block">SEO-заголовок добірки</span>
              <input className="input" value={edit.seo_title ?? ''} onChange={(e) => setEdit({ ...edit, seo_title: e.target.value })} />
            </label>
            <label className="text-sm sm:col-span-2">
              <span className="mb-1 block">SEO-опис</span>
              <input className="input" value={edit.seo_description ?? ''} onChange={(e) => setEdit({ ...edit, seo_description: e.target.value })} maxLength={400} />
            </label>
            <label className="text-sm sm:col-span-2">
              <span className="mb-1 block">Вступний текст сторінки добірки</span>
              <textarea className="input min-h-24" value={edit.intro ?? ''} onChange={(e) => setEdit({ ...edit, intro: e.target.value })} />
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={edit.is_active ?? true} onChange={(e) => setEdit({ ...edit, is_active: e.target.checked })} />
              Активна
            </label>
          </div>
          {save.isError && <p className="text-sm text-red-600">{formatApiError(save.error)}</p>}
          <div className="flex gap-2">
            <button type="submit" className="btn-primary text-sm" disabled={save.isPending}>
              Зберегти
            </button>
            <button type="button" className="btn-secondary text-sm" onClick={() => setEdit(null)}>
              Скасувати
            </button>
          </div>
        </form>
      )}
      {groups.map((g) => (
        <section key={g.code} className="space-y-1">
          <h3 className="font-medium">{g.label}</h3>
          <ul className="divide-y divide-divider rounded-xl border border-border bg-white">
            {items
              .filter((c) => c.group === g.code)
              .map((c) => (
                <li key={c.id} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-sm">
                  <span>
                    {c.name} <span className="text-stone-500">/{c.slug}</span>
                    {!c.is_active && <span className="ml-2 text-amber-700">вимкнена</span>}
                    <span className="ml-2 text-stone-500">турів у каталозі: {c.tour_count ?? 0}</span>
                  </span>
                  <span className="flex gap-2">
                    <button type="button" className="text-teal hover:underline" onClick={() => setEdit(c)}>
                      Змінити
                    </button>
                    <button type="button" className="text-red-700 hover:underline" onClick={() => window.confirm(`Видалити категорію «${c.name}»? Привʼязки турів буде видалено.`) && remove.mutate(c.id)}>
                      Видалити
                    </button>
                  </span>
                </li>
              ))}
          </ul>
        </section>
      ))}
    </div>
  )
}

function OrganizersList() {
  const qc = useQueryClient()
  const { data, isLoading } = useQuery({ queryKey: ['admin-tour-organizers'], queryFn: () => toursApi.adminOrganizers() })
  const setStatus = useMutation({
    mutationFn: ({ id, status }: { id: number; status: 'active' | 'blocked' }) => toursApi.adminSetOrganizerStatus(id, status),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['admin-tour-organizers'] }),
  })
  if (isLoading) return <div className="card text-sm text-stone-500">Завантаження…</div>
  const items = data?.items ?? []
  if (!items.length) return <div className="card text-sm text-stone-500">Організаторів поки немає.</div>
  return (
    <ul className="space-y-2">
      {items.map((o) => (
        <li key={o.id} className="card flex flex-wrap items-start justify-between gap-3 text-sm">
          <div>
            <p className="font-medium">
              {o.name} <span className="text-stone-500">· {o.kind === 'organization' ? 'організація' : 'приватна особа'}</span>
              {o.guide_id ? <span className="ml-2 rounded-full bg-sand-100 px-2 py-0.5 text-xs">гід</span> : null}
            </p>
            <p className="text-stone-600">{[o.phone, o.email, o.telegram, o.website].filter(Boolean).join(' · ') || 'контакти не вказано'}</p>
            <p className="text-xs text-stone-500">
              Турів: {o.tour_count ?? 0} · з {fmtDate(o.created_at)}
            </p>
          </div>
          {o.status === 'active' ? (
            <button type="button" className="rounded-xl border border-red-200 px-3 py-1.5 text-red-700 hover:bg-red-50" onClick={() => window.confirm(`Заблокувати кабінет «${o.name}»? Його тури зникнуть з каталогу.`) && setStatus.mutate({ id: o.id, status: 'blocked' })}>
              Заблокувати
            </button>
          ) : (
            <button type="button" className="btn-secondary text-sm" onClick={() => setStatus.mutate({ id: o.id, status: 'active' })}>
              Розблокувати
            </button>
          )}
        </li>
      ))}
    </ul>
  )
}
