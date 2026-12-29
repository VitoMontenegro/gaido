import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { ownClassifiedsApi } from '@gaido/api-client/api/classifieds'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { CLASSIFIED_STATUS_LABELS, type OwnClassified } from '@gaido/api-client/api/types/classifieds'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../../components/catalog/focusRing'
import {
  classifiedDate,
  classifiedErrorMessage,
  classifiedPath,
  FORUM_PATH,
  MY_CLASSIFIEDS_PATH,
  NEW_CLASSIFIED_PATH,
  priceLabel,
  rubricLabel,
} from '../../lib/classifieds'
import { Seo } from '../../lib/seo'

type Action = 'withdraw' | 'extend' | 'remove'

const DONE: Record<Action, string> = {
  withdraw: 'Оголошення знято з публікації. Воно в архіві.',
  extend: 'Оголошення опубліковано на 30 днів від сьогодні.',
  remove: 'Оголошення видалено.',
}

export default function MyClassifiedsPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const location = useLocation()
  const noticeRef = useRef<HTMLDivElement>(null)
  const [notice, setNotice] = useState(() => (location.state as { notice?: string } | null)?.notice ?? '')
  const list = useQuery({ queryKey: ['own-classifieds'], queryFn: () => ownClassifiedsApi.list(), retry: false, refetchOnMount: 'always' })

  // Повідомлення з форми показуємо один раз: після перезавантаження воно зайве.
  useEffect(() => {
    if (location.state) navigate(location.pathname, { replace: true, state: null })
  }, [location.state, location.pathname, navigate])

  // Форма чи видалений запис зникають разом із фокусом — переносимо його на повідомлення.
  useEffect(() => {
    if (!notice) return
    noticeRef.current?.focus({ preventScroll: true })
    noticeRef.current?.scrollIntoView({ block: 'center' })
  }, [notice])

  const changed = (id: number, text: string) => {
    for (const key of ['own-classifieds', 'classifieds', 'classified']) void qc.invalidateQueries({ queryKey: [key] })
    qc.removeQueries({ queryKey: ['contacts', 'classified', id] })
    setNotice(text)
  }

  const items = list.data?.items ?? []

  return (
    <div className="space-y-4">
      <Seo title={pageTitle('Мої оголошення')} path={MY_CLASSIFIEDS_PATH} noIndex />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="section-title-sm">Мої оголошення</h1>
        <Link to={NEW_CLASSIFIED_PATH} className={cn('btn-primary px-5 max-sm:w-full', FOCUS_RING)}>Додати оголошення</Link>
      </div>

      <div ref={noticeRef} role="status" tabIndex={-1} className="scroll-mt-24 outline-none">
        {notice && <p className="rounded-xl border border-teal bg-surface px-4 py-3 text-ink">{notice}</p>}
      </div>

      {list.isPending ? (
        <div className="h-32 animate-pulse rounded-3xl bg-sand-100" aria-label="Завантаження" />
      ) : list.isError ? (
        <div className="card-flat space-y-3 p-4" role="alert">
          <p className="text-muted">{classifiedErrorMessage(list.error)}</p>
          <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void list.refetch()}>Спробувати ще раз</button>
        </div>
      ) : items.length === 0 ? (
        <p className="card-flat p-5 text-muted">
          Оголошень поки немає. Додайте перше або перегляньте{' '}
          <Link to={FORUM_PATH} className={cn('link-accent rounded', FOCUS_RING)}>форум</Link>.
        </p>
      ) : (
        <ul className="space-y-3">
          {items.map((item) => (
            <li key={item.id}>
              <Row item={item} onStart={() => setNotice('')} onDone={(action) => changed(item.id, DONE[action])} />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function Row({ item, onStart, onDone }: { item: OwnClassified; onStart: () => void; onDone: (action: Action) => void }) {
  const [confirming, setConfirming] = useState(false)
  const cancelRef = useRef<HTMLButtonElement>(null)
  const deleteRef = useRef<HTMLButtonElement>(null)
  const wasConfirming = useRef(false)
  const mut = useMutation({
    mutationFn: async (action: Action) => {
      await ownClassifiedsApi[action](item.id)
    },
    onSuccess: (_data, action) => onDone(action),
  })

  useEffect(() => {
    if (confirming) cancelRef.current?.focus()
    else if (wasConfirming.current) deleteRef.current?.focus()
    wasConfirming.current = confirming
  }, [confirming])

  const run = (action: Action) => {
    if (mut.isPending) return
    onStart()
    mut.mutate(action)
  }
  const published = item.status === 'published'
  const hidden = published && !item.is_visible
  const button = cn('btn-secondary px-4 max-sm:flex-1', FOCUS_RING)
  const term = item.expires_at
    ? published && item.is_visible
      ? `активне до ${classifiedDate(item.expires_at)}`
      : `термін: ${classifiedDate(item.expires_at)}`
    : ''

  return (
    <article className="card-flat space-y-3 p-4 md:p-5">
      <div className="flex gap-3">
        {item.photos[0] && (
          <img src={resolveMediaUrl(item.photos[0])} alt="" loading="lazy" className="h-16 w-16 shrink-0 rounded-xl object-cover sm:h-20 sm:w-20" />
        )}
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <h2 className="min-w-0 text-base wrap-anywhere">{item.title}</h2>
            <span className={cn('rounded-md px-2 py-1 text-xs font-medium text-ink', published && !hidden ? 'bg-brand-50' : item.status === 'rejected' ? 'bg-red-50' : 'bg-sand-100')}>
              {hidden ? 'Не видно відвідувачам' : CLASSIFIED_STATUS_LABELS[item.status]}
            </span>
          </div>
          <p className="text-sm text-muted">
            {[rubricLabel(item.rubric), item.category.name, item.city_name, priceLabel(item), term].filter(Boolean).join(' · ')}
          </p>
        </div>
      </div>

      {item.status === 'rejected' && item.reject_reason && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-ink wrap-anywhere">Причина відхилення: {item.reject_reason}</p>
      )}
      {mut.isError && <p className="text-sm text-red-700" role="alert">{classifiedErrorMessage(mut.error)}</p>}

      {confirming ? (
        <div className="space-y-3 rounded-xl bg-red-50 p-4" role="group" aria-label={`Видалення оголошення ${item.title}`}>
          <p className="text-sm text-ink">Видалити оголошення назавжди? Відновити його не вдасться.</p>
          <div className="flex flex-wrap gap-3">
            <button type="button" className={cn('btn-primary btn-danger px-4', FOCUS_RING)} aria-disabled={mut.isPending} onClick={() => run('remove')}>
              {mut.isPending ? 'Видаляємо…' : 'Так, видалити'}
            </button>
            <button ref={cancelRef} type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => setConfirming(false)}>
              Скасувати
            </button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          {item.is_visible && (
            <Link to={classifiedPath(item)} aria-label={`Переглянути: ${item.title}`} className={button}>Переглянути</Link>
          )}
          <Link to={`${MY_CLASSIFIEDS_PATH}/${item.id}`} aria-label={`Редагувати: ${item.title}`} className={button}>Редагувати</Link>
          {(published || item.status === 'archived') && (
            <button type="button" className={button} aria-disabled={mut.isPending} onClick={() => run('extend')}>
              {published ? 'Продовжити на 30 днів' : 'Опублікувати знову'}
            </button>
          )}
          {published && (
            <button type="button" className={button} aria-disabled={mut.isPending} onClick={() => run('withdraw')}>Зняти з публікації</button>
          )}
          <button ref={deleteRef} type="button" aria-label={`Видалити: ${item.title}`} className={cn('btn-ghost text-red-700 max-sm:flex-1', FOCUS_RING)} onClick={() => setConfirming(true)}>
            Видалити
          </button>
        </div>
      )}
    </article>
  )
}
