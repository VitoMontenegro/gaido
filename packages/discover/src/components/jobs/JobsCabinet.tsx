import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useLocation } from 'react-router-dom'
import { ownJobsApi } from '@gaido/api-client/api/jobs'
import type { ServiceCategory } from '@gaido/api-client/api/types/discover'
import type { JobStatus, OwnJob } from '@gaido/api-client/api/types/jobs'
import { cn } from '@gaido/ui-primitives/cn'
import { jobDate, jobErrorMessage, jobFormValues, jobPath, jobPlace, newJobValues } from '../../lib/jobs'
import { FOCUS_RING } from '../catalog/focusRing'
import JobForm from './JobForm'

export const JOBS_SECTION_ID = 'vakansii'

const STATUS_LABELS: Record<JobStatus, string> = {
  published: 'Активна',
  closed: 'Закрита',
  archived: 'В архіві',
}

type Props = {
  categories: ServiceCategory[]
  /** Заблокований бізнес лише переглядає. */
  readOnly: boolean
  defaults: { category?: string; city_id?: number | null }
}

type Editor = { id: number | null }

type Action = 'close' | 'extend' | 'remove'

export default function JobsCabinet({ categories, readOnly, defaults }: Props) {
  const qc = useQueryClient()
  const { hash } = useLocation()
  const headingRef = useRef<HTMLHeadingElement>(null)
  const noticeRef = useRef<HTMLDivElement>(null)
  const sectionRef = useRef<HTMLElement>(null)
  const [editor, setEditor] = useState<Editor | null>(null)
  const [notice, setNotice] = useState<{ text: string; job?: OwnJob; focus?: boolean } | null>(null)
  const list = useQuery({ queryKey: ['own-jobs'], queryFn: () => ownJobsApi.list(), retry: false, refetchOnMount: 'always' })

  // Посилання з листа та сповіщення веде просто до вакансій.
  useEffect(() => {
    if (hash !== `#${JOBS_SECTION_ID}` || list.isPending) return
    headingRef.current?.focus({ preventScroll: true })
    headingRef.current?.scrollIntoView({ block: 'start' })
  }, [hash, list.isPending])

  // Форма чи видалений запис зникають разом із фокусом — переносимо його на повідомлення.
  useEffect(() => {
    if (!notice?.focus) return
    noticeRef.current?.focus({ preventScroll: true })
    noticeRef.current?.scrollIntoView({ block: 'nearest' })
  }, [notice])

  const changed = (id: number) => {
    void qc.invalidateQueries({ queryKey: ['own-jobs'] })
    for (const key of ['jobs', 'job', 'businesses', 'seo-page-meta']) void qc.invalidateQueries({ queryKey: [key] })
    qc.removeQueries({ queryKey: ['contacts', 'job', id] })
  }

  const open = (id: number | null) => {
    setNotice(null)
    setEditor({ id })
  }

  const closeEditor = () => {
    const opener = editor?.id ?? 'new'
    setEditor(null)
    // Кнопка, що відкрила форму, зʼявиться знову лише після перемальовування.
    requestAnimationFrame(() => {
      const button = sectionRef.current?.querySelector<HTMLElement>(`[data-opens="${opener}"]`)
      ;(button ?? headingRef.current)?.focus()
    })
  }

  const saved = (job: OwnJob) => {
    const created = editor?.id === null
    changed(job.id)
    setEditor(null)
    setNotice({ text: created ? 'Вакансію опубліковано.' : 'Зміни збережено.', job, focus: true })
  }

  const items = list.data?.items ?? []

  return (
    <section ref={sectionRef} id={JOBS_SECTION_ID} className="scroll-mt-24 space-y-4" aria-labelledby="jobs-title">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="jobs-title" ref={headingRef} tabIndex={-1} className="section-title-sm scroll-mt-24 outline-none">Вакансії</h2>
        {!readOnly && !editor && list.isSuccess && (
          <button type="button" className={cn('btn-primary px-5 max-sm:w-full', FOCUS_RING)} data-opens="new" onClick={() => open(null)}>
            Додати вакансію
          </button>
        )}
      </div>

      <div ref={noticeRef} role="status" tabIndex={-1} className="scroll-mt-24 outline-none">
        {notice && <NoticeText text={notice.text} job={notice.job} />}
      </div>

      {list.isPending ? (
        <div className="h-32 animate-pulse rounded-3xl bg-sand-100" aria-label="Завантаження" />
      ) : list.isError ? (
        <div className="card-flat space-y-3 p-4" role="alert">
          <p className="text-muted">{jobErrorMessage(list.error)}</p>
          <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void list.refetch()}>Спробувати ще раз</button>
        </div>
      ) : (
        <>
          {editor?.id === null && (
            <JobForm initial={newJobValues(defaults)} categories={categories} onSaved={saved} onCancel={closeEditor} />
          )}
          {items.length === 0 && !editor && (
            <p className="card-flat p-5 text-muted">
              Вакансій поки немає. Додайте першу — вона зʼявиться на сторінці бізнесу та в розділі «Вакансії».
            </p>
          )}
          <ul className="space-y-3">
            {items.map((job) => (
              <li key={job.id}>
                {editor?.id === job.id ? (
                  <JobEditor id={job.id} categories={categories} onSaved={saved} onCancel={closeEditor} />
                ) : (
                  <JobRow
                    job={job}
                    readOnly={readOnly}
                    onEdit={() => open(job.id)}
                    onDone={(text, deleted) => {
                      changed(job.id)
                      setNotice({ text, focus: deleted })
                    }}
                  />
                )}
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  )
}

function NoticeText({ text, job }: { text: string; job?: OwnJob }) {
  return (
    <p className="rounded-xl border border-teal bg-surface px-4 py-3 text-ink">
      {text}{' '}
      {job?.is_visible && (
        <Link to={jobPath(job)} className={cn('link-accent rounded', FOCUS_RING)}>Переглянути</Link>
      )}
      {job && !job.is_visible && job.status === 'published' && 'Відвідувачі її поки не бачать, бо бізнес не показується в каталозі.'}
    </p>
  )
}

/** PUT замінює все, тому форму заповнюємо лише свіжою відповіддю. */
function JobEditor({ id, categories, onSaved, onCancel }: { id: number; categories: ServiceCategory[]; onSaved: (job: OwnJob) => void; onCancel: () => void }) {
  const query = useQuery({
    queryKey: ['own-job', id],
    queryFn: () => ownJobsApi.get(id),
    retry: false,
    gcTime: 0,
    refetchOnMount: 'always',
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
  const [job, setJob] = useState<OwnJob | null>(null)
  if (!job && query.data && query.isFetchedAfterMount && !query.isError) setJob(query.data)

  if (job) return <JobForm initial={jobFormValues(job)} job={job} categories={categories} onSaved={onSaved} onCancel={onCancel} />
  if (query.isError) {
    return (
      <div className="card-flat space-y-3 p-4" role="alert">
        <p className="text-muted">{jobErrorMessage(query.error)}</p>
        <div className="flex flex-wrap gap-3">
          <button type="button" className={cn('btn-secondary px-4', FOCUS_RING)} onClick={() => void query.refetch()}>Спробувати ще раз</button>
          <button type="button" className={cn('btn-ghost', FOCUS_RING)} onClick={onCancel}>Скасувати</button>
        </div>
      </div>
    )
  }
  return <div className="h-48 animate-pulse rounded-3xl bg-sand-100" role="status" aria-label="Завантаження" />
}

const DONE: Record<Action, string> = {
  close: 'Вакансію закрито.',
  extend: 'Вакансію опубліковано на 30 днів від сьогодні.',
  remove: 'Вакансію видалено.',
}

function JobRow({ job, readOnly, onEdit, onDone }: { job: OwnJob; readOnly: boolean; onEdit: () => void; onDone: (text: string, deleted: boolean) => void }) {
  const [confirming, setConfirming] = useState(false)
  const cancelRef = useRef<HTMLButtonElement>(null)
  const deleteRef = useRef<HTMLButtonElement>(null)
  const wasConfirming = useRef(false)
  const titleRef = useRef<HTMLHeadingElement>(null)
  const mut = useMutation({
    mutationFn: async (action: Action) => {
      await ownJobsApi[action](job.id)
    },
    onSuccess: (_data, action) => {
      // Кнопка дії може зникнути після оновлення — фокус лишаємо на тій самій вакансії.
      if (action !== 'remove') titleRef.current?.focus({ preventScroll: true })
      onDone(DONE[action], action === 'remove')
    },
  })

  useEffect(() => {
    if (confirming) cancelRef.current?.focus()
    else if (wasConfirming.current) deleteRef.current?.focus()
    wasConfirming.current = confirming
  }, [confirming])

  const run = (action: Action) => {
    if (!mut.isPending) mut.mutate(action)
  }
  const published = job.status === 'published'
  const hidden = published && !job.is_visible
  const action = cn('btn-secondary px-4 max-sm:flex-1', FOCUS_RING)

  return (
    <article className="card-flat space-y-3 p-4 md:p-5">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <h3 ref={titleRef} tabIndex={-1} className="min-w-0 text-base outline-none wrap-anywhere">{job.title}</h3>
        <span className={cn('rounded-md px-2 py-1 text-xs font-medium text-ink', published && !hidden ? 'bg-brand-50' : 'bg-sand-100')}>
          {hidden ? 'Не видно відвідувачам' : STATUS_LABELS[job.status]}
        </span>
      </div>
      <p className="text-sm text-muted">
        {[job.category?.name, jobPlace(job), published ? `активна до ${jobDate(job.expires_at)}` : `термін: ${jobDate(job.expires_at)}`]
          .filter(Boolean)
          .join(' · ')}
      </p>

      {mut.isError && <p className="text-sm text-red-700" role="alert">{jobErrorMessage(mut.error)}</p>}

      {confirming ? (
        <div className="space-y-3 rounded-xl bg-red-50 p-4" role="group" aria-label={`Видалення вакансії ${job.title}`}>
          <p className="text-sm text-ink">Видалити вакансію назавжди? Відновити її не вдасться.</p>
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
          {job.is_visible && (
            <Link to={jobPath(job)} aria-label={`Переглянути: ${job.title}`} className={action}>Переглянути</Link>
          )}
          {!readOnly && (
            <>
              <button type="button" aria-label={`Редагувати: ${job.title}`} className={action} data-opens={job.id} onClick={onEdit}>
                Редагувати
              </button>
              <button type="button" className={action} aria-disabled={mut.isPending} onClick={() => run('extend')}>
                {published ? 'Продовжити на 30 днів' : 'Опублікувати знову'}
              </button>
              {published && (
                <button type="button" className={action} aria-disabled={mut.isPending} onClick={() => run('close')}>
                  Закрити
                </button>
              )}
              <button ref={deleteRef} type="button" aria-label={`Видалити: ${job.title}`} className={cn('btn-ghost text-red-700 max-sm:flex-1', FOCUS_RING)} onClick={() => setConfirming(true)}>
                Видалити
              </button>
            </>
          )}
        </div>
      )}
    </article>
  )
}
