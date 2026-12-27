import { useEffect, useRef, useState } from 'react'
import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import {
  classifiedModerationApi,
  MODERATION_PAGE_SIZE,
  REFUSAL_REASON_MAX,
  REFUSAL_REASON_MIN,
} from '@gaido/api-client/api/classifieds'
import { formatApiError, getApiErrorCode, ApiClientError, resolveMediaUrl } from '@gaido/api-client/api/http'
import {
  CLASSIFIED_RUBRIC_LABELS,
  CLASSIFIED_STATUS_LABELS,
  type ClassifiedRubric,
  type ClassifiedStatus,
  type ModeratedClassified,
} from '@gaido/api-client/api/types/classifieds'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { ListShell, statusBadge } from './AdminEntityLists'

const LIST_KEY = 'mod-classifieds'
const ITEM_KEY = 'mod-classified'
const NOT_DELETED_HINT = 'Оголошення не знайдено: можливо, автор його видалив.'

/** Список не оновлюється сам: модератор має вирішувати саме про той текст, який бачить. */
const NO_AUTO_REFETCH = { refetchOnWindowFocus: false, refetchOnReconnect: false } as const

type Action = { kind: 'publish'; revision: number } | { kind: 'reject' | 'unpublish'; reason: string }

type Notice = { tone: 'ok' | 'warn'; text: string; key: number }

const STATUS_FILTERS: { id: ClassifiedStatus | undefined; label: string }[] = [
  { id: 'pending', label: CLASSIFIED_STATUS_LABELS.pending },
  { id: 'published', label: 'Опубліковані' },
  { id: 'rejected', label: 'Відхилені' },
  { id: 'archived', label: CLASSIFIED_STATUS_LABELS.archived },
  { id: undefined, label: 'Усі' },
]

const CURRENCY_SYMBOLS: Record<string, string> = { EUR: '€', USD: '$', UAH: '₴', PLN: 'zł' }

function priceLabel(c: ModeratedClassified) {
  if (c.rubric === 'give') return 'Безкоштовно'
  if (c.price == null) return 'Не вказується'
  const currency = c.currency ?? ''
  return `${c.price.toLocaleString('uk-UA', { maximumFractionDigits: 2 })} ${CURRENCY_SYMBOLS[currency] ?? currency}`
}

function dateTime(iso: string | null) {
  return iso ? new Date(iso).toLocaleString('uk-UA', { dateStyle: 'medium', timeStyle: 'short' }) : '—'
}

function errorText(error: unknown) {
  // Обрив мережі — це не відповідь API: текст браузера англійською не показуємо.
  if (!(error instanceof ApiClientError)) return 'немає звʼязку із сервером.'
  const fields = (error.details as { fields?: { message: string }[] } | undefined)?.fields
  return fields?.[0]?.message ?? formatApiError(error)
}

/** Після дії змінюються черга, лічильник і статус цілі у скаргах. */
function refreshLists(qc: QueryClient) {
  return Promise.all([LIST_KEY, 'mod-complaints', 'admin-complaints'].map((key) => qc.invalidateQueries({ queryKey: [key] })))
}

/** Вкладка «Форум»: черга модерації або одне оголошення за id (зі «Скарг» чи після конфлікту версій). */
export default function AdminClassifieds({ focusId, onFocus }: { focusId: number | null; onFocus: (id: number | null) => void }) {
  const [status, setStatus] = useState<ClassifiedStatus | undefined>('pending')
  const [rubric, setRubric] = useState<ClassifiedRubric | ''>('')
  const [search, setSearch] = useState('')
  const [q, setQ] = useState('')
  const [notice, setNotice] = useState<Notice | null>(null)
  const [unreviewedId, setUnreviewedId] = useState<number | null>(null)
  const noticeRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const timer = setTimeout(() => setQ(search.trim()), 300)
    return () => clearTimeout(timer)
  }, [search])

  // Картка після дії зникає, тому фокус переходить на повідомлення про результат.
  useEffect(() => {
    if (notice) noticeRef.current?.focus()
  }, [notice])

  const queue = useQuery({
    queryKey: [LIST_KEY, 'queue'],
    queryFn: ({ signal }) => classifiedModerationApi.list({ status: 'pending', limit: 1 }, signal),
  })

  const list = useInfiniteQuery({
    queryKey: [LIST_KEY, 'list', status ?? '', rubric, q],
    queryFn: ({ pageParam, signal }) =>
      classifiedModerationApi.list(
        { status, rubric: rubric || undefined, q, limit: MODERATION_PAGE_SIZE, offset: pageParam },
        signal,
      ),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((n, page) => n + page.items.length, 0)
      return last.items.length > 0 && loaded < last.total ? loaded : undefined
    },
    enabled: focusId === null,
    ...NO_AUTO_REFETCH,
  })

  // Якщо черга зсунулась між сторінками, той самий запис не показуємо двічі.
  const items = [...new Map((list.data?.pages ?? []).flatMap((p) => p.items).map((c) => [c.id, c])).values()]
  const total = list.data?.pages.at(-1)?.total

  const show = (tone: Notice['tone'], text: string) => setNotice((prev) => ({ tone, text, key: (prev?.key ?? 0) + 1 }))
  const cardEvents = {
    onDone: (text: string) => show('ok', text),
    onConflict: (id: number | null, text: string, newVersion: boolean) => {
      setUnreviewedId(newVersion ? id : null)
      onFocus(id)
      show('warn', text)
    },
  }
  const back = () => {
    setNotice(null)
    setUnreviewedId(null)
    onFocus(null)
  }

  const toolbar = (
    <div className="space-y-3 border-b border-divider px-4 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-stone-600">
          У черзі на перевірку: <strong className="text-ink">{queue.data?.total ?? '…'}</strong>
        </p>
        {focusId === null ? (
          <button type="button" className="btn-secondary text-sm" disabled={list.isFetching} onClick={() => { setNotice(null); void list.refetch(); void queue.refetch() }}>
            Оновити
          </button>
        ) : (
          <button type="button" className="btn-secondary text-sm" onClick={back}>← До списку</button>
        )}
      </div>
      {focusId === null && (
        <>
          <div className="flex flex-wrap gap-2" role="group" aria-label="Статус">
            {STATUS_FILTERS.map((f) => (
              <button
                key={f.label}
                type="button"
                aria-pressed={status === f.id}
                className={`${status === f.id ? 'btn-primary' : 'btn-secondary'} text-sm`}
                onClick={() => { setNotice(null); setStatus(f.id) }}
              >
                {f.label}
              </button>
            ))}
          </div>
          <div className="flex flex-wrap gap-2">
            <select
              className="input w-full py-2 sm:w-auto"
              aria-label="Рубрика"
              value={rubric}
              onChange={(e) => { setNotice(null); setRubric(e.target.value as ClassifiedRubric | '') }}
            >
              <option value="">Усі рубрики</option>
              {Object.entries(CLASSIFIED_RUBRIC_LABELS).map(([id, label]) => (
                <option key={id} value={id}>{label}</option>
              ))}
            </select>
            <input
              type="search"
              className="input w-full py-2 sm:max-w-xs"
              aria-label="Пошук за заголовком або описом"
              placeholder="Пошук за заголовком або описом"
              maxLength={100}
              value={search}
              onChange={(e) => { setNotice(null); setSearch(e.target.value) }}
            />
          </div>
        </>
      )}
    </div>
  )

  return (
    <ListShell title="Форум" count={focusId === null ? total : undefined} toolbar={toolbar}>
      {notice && (
        <div
          ref={noticeRef}
          tabIndex={-1}
          role={notice.tone === 'ok' ? 'status' : 'alert'}
          className={`border-b px-4 py-3 text-sm [overflow-wrap:anywhere] focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ink ${
            notice.tone === 'ok' ? 'border-emerald-200 bg-emerald-50 text-emerald-800' : 'border-amber-200 bg-amber-50 text-amber-900'
          }`}
        >
          {notice.text}
        </div>
      )}

      {focusId !== null ? (
        <FocusedClassified key={focusId} id={focusId} mustReview={unreviewedId === focusId} {...cardEvents} />
      ) : list.isPending ? (
        <p className="px-4 py-6 text-sm text-stone-500">Завантаження…</p>
      ) : (
        <>
          {list.isError && (
            <LoadError error={list.error} onRetry={() => void (list.isFetchNextPageError ? list.fetchNextPage() : list.refetch())} />
          )}
          <ul className="divide-y divide-divider">
            {items.map((c) => (
              <li key={c.id}>
                <ClassifiedCard item={c} {...cardEvents} />
              </li>
            ))}
          </ul>
          {items.length === 0 && !list.isError && (
            <p className="px-4 py-6 text-sm text-stone-500">
              {list.isFetching
                ? 'Завантаження…'
                : status === 'pending' && !rubric && !q
                  ? 'Черга порожня — нових оголошень немає.'
                  : 'Оголошень не знайдено'}
            </p>
          )}
          {list.hasNextPage && (
            <div className="flex flex-wrap items-center justify-between gap-2 border-t border-divider px-4 py-3">
              <p className="text-sm text-stone-500">Показано {items.length} з {total}</p>
              <button type="button" className="btn-secondary" disabled={list.isFetching} onClick={() => void list.fetchNextPage()}>
                {list.isFetchingNextPage ? 'Завантаження…' : 'Показати ще'}
              </button>
            </div>
          )}
        </>
      )}
    </ListShell>
  )
}

function LoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  return (
    <div role="alert" className="flex flex-wrap items-center gap-3 px-4 py-4 text-sm text-red-700">
      <span>
        {getApiErrorCode(error) === 'NOT_FOUND' ? NOT_DELETED_HINT : `Не вдалося завантажити оголошення: ${errorText(error)}`}
      </span>
      {getApiErrorCode(error) !== 'NOT_FOUND' && (
        <button type="button" className="btn-secondary text-sm" onClick={onRetry}>Спробувати ще раз</button>
      )}
    </div>
  )
}

type CardEvents = {
  onDone: (text: string) => void
  onConflict: (id: number | null, text: string, newVersion: boolean) => void
}

function FocusedClassified({ id, mustReview, ...events }: { id: number; mustReview: boolean } & CardEvents) {
  const item = useQuery({
    queryKey: [ITEM_KEY, id],
    queryFn: ({ signal }) => classifiedModerationApi.get(id, signal),
    ...NO_AUTO_REFETCH,
  })
  if (item.isError) return <LoadError error={item.error} onRetry={() => void item.refetch()} />
  // Поки перечитуємо, кешовану версію не показуємо: вона могла застаріти.
  if (!item.data || !item.isFetchedAfterMount) return <p className="px-4 py-6 text-sm text-stone-500">Завантаження…</p>
  return <ClassifiedCard item={item.data} mustReview={mustReview} {...events} />
}

function ClassifiedCard({ item: c, mustReview = false, onDone, onConflict }: { item: ModeratedClassified; mustReview?: boolean } & CardEvents) {
  const qc = useQueryClient()
  const notify = useSaveNotification()
  const [reviewed, setReviewed] = useState(mustReview ? 0 : c.revision)
  const [refusing, setRefusing] = useState(false)
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')
  const [photo, setPhoto] = useState<number | null>(null)
  const busy = useRef(false)
  const refuseButton = useRef<HTMLButtonElement>(null)
  const returnFocus = useRef(false)
  const changed = c.revision !== reviewed
  const refusal = c.status === 'pending' ? 'reject' : c.status === 'published' || c.status === 'archived' ? 'unpublish' : null
  const canPublish = c.status === 'pending' || c.status === 'rejected'

  const action = useMutation({
    mutationFn: (a: Action) =>
      a.kind === 'publish'
        ? classifiedModerationApi.publish(c.id, a.revision)
        : classifiedModerationApi[a.kind](c.id, a.reason),
    onSuccess: async (updated, a) => {
      qc.setQueryData([ITEM_KEY, c.id], updated)
      await refreshLists(qc)
      const done = a.kind === 'publish' ? 'Опубліковано' : a.kind === 'reject' ? 'Відхилено' : 'Знято з публікації'
      setRefusing(false)
      setReason('')
      notify(`${done}: «${updated.title}».`)
      onDone(`${done}: «${updated.title}». Автор отримає сповіщення.`)
    },
    onError: async (err) => {
      const code = getApiErrorCode(err)
      if (code !== 'REVISION_CONFLICT' && code !== 'CLASSIFIED_STATUS' && code !== 'NOT_FOUND') {
        setError(errorText(err))
        return
      }
      let fresh: ModeratedClassified | null = null
      try {
        fresh = await classifiedModerationApi.get(c.id)
        qc.setQueryData([ITEM_KEY, c.id], fresh)
      } catch (loadError) {
        if (getApiErrorCode(loadError) !== 'NOT_FOUND') {
          setError(`${errorText(err)} Не вдалося перечитати оголошення — натисніть «Оновити».`)
          return
        }
      }
      setRefusing(false)
      if (!fresh) {
        onConflict(null, `Оголошення «${c.title}» вже видалено. Вашу дію не виконано.`, false)
      } else if (code === 'REVISION_CONFLICT') {
        onConflict(c.id, `Автор змінив оголошення «${c.title}», поки ви його переглядали. Нічого не опубліковано — перегляньте нову версію.`, true)
      } else {
        onConflict(c.id, `Статус оголошення «${fresh.title}» вже змінився: зараз «${CLASSIFIED_STATUS_LABELS[fresh.status]}». Вашу дію не виконано.`, false)
      }
      await refreshLists(qc)
    },
    onSettled: () => {
      busy.current = false
    },
  })

  // Після «Скасувати» кнопка зʼявляється знову лише після перемальовування.
  useEffect(() => {
    if (refusing || !returnFocus.current) return
    returnFocus.current = false
    refuseButton.current?.focus()
  }, [refusing])

  // Блокування через ref: друге натискання встигає до того, як кнопка стане disabled.
  const run = (a: Action) => {
    if (busy.current) return
    busy.current = true
    setError('')
    action.mutate(a)
  }

  const reasonShort = reason.trim().length < REFUSAL_REASON_MIN

  return (
    <article className="space-y-3 px-4 py-4 [overflow-wrap:anywhere]" aria-label={c.title}>
      <div className="flex flex-wrap items-center gap-2 text-xs">
        <span className={`rounded-full px-2 py-0.5 font-medium ${statusBadge(c.status === 'pending' ? 'PENDING_MODERATION' : c.status.toUpperCase())}`}>
          {CLASSIFIED_STATUS_LABELS[c.status]}
        </span>
        <span className="rounded-md bg-sand-100 px-2 py-0.5 font-medium">{CLASSIFIED_RUBRIC_LABELS[c.rubric]}</span>
        <span className="text-stone-500">{c.category.name} · №{c.id}</span>
      </div>
      <h3 className="text-lg font-bold normal-case">{c.title}</h3>

      {changed && (
        <div role="alert" className="flex flex-wrap items-center gap-3 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
          <span>Це нова версія тексту. Перегляньте її перед рішенням.</span>
          <button type="button" className="btn-secondary text-sm" onClick={() => setReviewed(c.revision)}>Нову версію переглянуто</button>
        </div>
      )}
      {c.reject_reason && (
        <p className="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">
          {c.status === 'rejected' ? 'Причина відмови' : 'Попередня причина відмови'}: {c.reject_reason}
        </p>
      )}
      {c.status === 'published' && !c.is_visible && (
        <p className="text-sm text-amber-800">Відвідувачі зараз не бачать це оголошення: термін минув або акаунт автора неактивний.</p>
      )}

      <p className="whitespace-pre-wrap text-sm text-stone-700">{c.description}</p>

      {c.photos.length > 0 ? (
        <ul className="flex flex-wrap gap-2" aria-label="Фото">
          {c.photos.map((key, i) => (
            <li key={key}>
              <button
                type="button"
                className="block overflow-hidden rounded-xl border border-border focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
                aria-label={`Збільшити фото ${i + 1} з ${c.photos.length}`}
                onClick={() => setPhoto(i)}
              >
                <img src={resolveMediaUrl(key)} alt="" loading="lazy" className="h-24 w-24 object-cover" />
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm text-stone-500">Без фото</p>
      )}

      <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
        <Field label="Ціна">{priceLabel(c)}</Field>
        <Field label="Місто">{c.city_name || 'Місто видалено'}</Field>
        <Field label="Автор">{c.author.name} · {c.author_login} · id {c.user_id}</Field>
        <Field label="Контакти">
          {c.contact_text && <span className="block">{c.contact_text}</span>}
          {c.contact_url && (
            <a href={c.contact_url} className="link-accent block text-sm" target="_blank" rel="noreferrer noopener">{c.contact_url}</a>
          )}
          {!c.contact_text && !c.contact_url && '—'}
        </Field>
        <Field label="Створено">{dateTime(c.created_at)}</Field>
        <Field label="Оновлено">{dateTime(c.updated_at)}</Field>
        {c.published_at && <Field label="Опубліковано">{dateTime(c.published_at)}</Field>}
        {c.expires_at && <Field label="Діє до">{dateTime(c.expires_at)}</Field>}
      </dl>

      {error && <p role="alert" className="text-sm text-red-700">{error}</p>}

      {refusing && refusal ? (
        <form
          className="space-y-2"
          onSubmit={(e) => {
            e.preventDefault()
            if (!reasonShort) run({ kind: refusal, reason: reason.trim() })
          }}
        >
          <label className="block text-sm font-medium" htmlFor={`reason-${c.id}`}>
            {refusal === 'reject' ? 'Причина відхилення' : 'Причина зняття'} (її побачить автор)
          </label>
          <textarea
            id={`reason-${c.id}`}
            className="input min-h-24 py-2"
            autoFocus
            required
            maxLength={REFUSAL_REASON_MAX}
            aria-describedby={`reason-hint-${c.id}`}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          />
          <p id={`reason-hint-${c.id}`} className="text-xs text-stone-500">
            Від {REFUSAL_REASON_MIN} до {REFUSAL_REASON_MAX} символів · {reason.length}/{REFUSAL_REASON_MAX}
          </p>
          <div className="flex flex-wrap gap-2">
            <button type="submit" className="btn-primary" disabled={reasonShort || action.isPending}>
              {action.isPending ? 'Надсилаємо…' : refusal === 'reject' ? 'Підтвердити відхилення' : 'Підтвердити зняття'}
            </button>
            <button
              type="button"
              className="btn-secondary"
              disabled={action.isPending}
              onClick={() => {
                returnFocus.current = true
                setRefusing(false)
                setError('')
              }}
            >
              Скасувати
            </button>
          </div>
        </form>
      ) : (
        <div className="flex flex-wrap gap-2">
          {canPublish && (
            <button type="button" className="btn-primary" disabled={action.isPending || changed} onClick={() => run({ kind: 'publish', revision: c.revision })}>
              {action.isPending ? 'Надсилаємо…' : 'Опублікувати'}
            </button>
          )}
          {refusal && (
            <button ref={refuseButton} type="button" className="btn-secondary text-red-700" disabled={action.isPending || changed} onClick={() => setRefusing(true)}>
              {refusal === 'reject' ? 'Відхилити' : 'Зняти з публікації'}
            </button>
          )}
        </div>
      )}

      {photo !== null && c.photos[photo] && (
        <PhotoDialog photos={c.photos} index={photo} title={c.title} onIndex={setPhoto} onClose={() => setPhoto(null)} />
      )}
    </article>
  )
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-stone-500">{label}</dt>
      <dd className="text-ink">{children}</dd>
    </div>
  )
}

/** Нативний dialog сам тримає фокус, закривається через Esc і повертає фокус на мініатюру. */
function PhotoDialog({
  photos,
  index,
  title,
  onIndex,
  onClose,
}: {
  photos: string[]
  index: number
  title: string
  onIndex: (index: number) => void
  onClose: () => void
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    if (!ref.current?.open) ref.current?.showModal()
  }, [])
  const step = (delta: number) => onIndex((index + delta + photos.length) % photos.length)

  return (
    <dialog
      ref={ref}
      className="m-auto w-[min(56rem,calc(100vw-1.5rem))] rounded-3xl bg-surface p-3 backdrop:bg-ink/70"
      aria-label={`Фото оголошення «${title}»`}
      onClose={onClose}
      onClick={(e) => {
        if (e.target === ref.current) ref.current?.close()
      }}
      onKeyDown={(e) => {
        if (photos.length > 1 && e.key === 'ArrowRight') step(1)
        if (photos.length > 1 && e.key === 'ArrowLeft') step(-1)
      }}
    >
      <img src={resolveMediaUrl(photos[index]!)} alt={`Фото ${index + 1} з ${photos.length}`} className="max-h-[75dvh] w-full object-contain" />
      <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm text-stone-500">{index + 1} з {photos.length}</span>
        <div className="flex gap-2">
          {photos.length > 1 && (
            <>
              <button type="button" className="btn-secondary" aria-label="Попереднє фото" onClick={() => step(-1)}>←</button>
              <button type="button" className="btn-secondary" aria-label="Наступне фото" onClick={() => step(1)}>→</button>
            </>
          )}
          <button type="button" className="btn-primary" autoFocus onClick={() => ref.current?.close()}>Закрити</button>
        </div>
      </div>
    </dialog>
  )
}
