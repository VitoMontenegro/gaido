import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { formatApiError } from '@gaido/api-client/api/client'
import { getHomeConflict, getHomeFieldErrors, homeAdminApi, pageEditorApi } from '@gaido/api-client/api/home'
import { getApiErrorCode } from '@gaido/api-client/api/http'
import { queryKeys } from '@gaido/api-client/api/queryKeys'
import type { BannerPage, HomeBlock, HomeConflict, HomeDraft, HomeFieldError, HomePageContent, HomeVersion } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { useSaveNotification } from '@gaido/ui-primitives/SaveNotification'
import { useUnsavedGuard } from '../../hooks/useUnsavedGuard'
import { blockName, blockState, closedSections, errorKey, errorPlace, FOOTER_ID, HEADER_ID, isStaleError, mergeContent, moveItem, sameContent, type BlockState } from '../../lib/homeEditor'
import { BlockForm, FooterForm, HeaderForm } from './BlockForm'
import { EditorContext, fieldId, ScopeContext } from './context'
import HomePhotoField, { PHOTO_SPECS } from './HomePhotoField'
import HomePreview from './HomePreview'
import HomeVersions, { formatMoment } from './HomeVersions'
import SortableList from './SortableList'

type View = { kind: 'list' } | { kind: 'edit'; id: string } | { kind: 'preview' } | { kind: 'versions' }

const STATE_LABEL: Record<BlockState, string> = {
  visible: 'Показано',
  hidden: 'Приховано',
  closed: 'Не видно: розділ закрито',
  empty: 'Не видно: нічого показати',
}
const STATUS_LABEL: Record<HomeDraft['status'], string> = {
  default: 'На сайті стандартний вміст',
  published: 'Опубліковано, чернетки немає',
  draft: 'Є чернетка, яку ще не опубліковано',
}

/** Незбережені правки переживають перезавантаження, вихід із редактора й повторний вхід у цій вкладці. */
const PAGE_NAMES = { home: 'Головна', svit: 'Світ', servis: 'Сервіси' }
type Stash = { revision: number; base: HomePageContent; content: HomePageContent }

function readStash(key: string): Stash | null {
  try {
    const stash = JSON.parse(sessionStorage.getItem(key) ?? 'null') as Stash | null
    return stash?.content?.blocks && stash.base?.blocks ? stash : null
  } catch {
    return null
  }
}
function writeStash(key: string, stash: Stash | null) {
  try {
    if (stash) sessionStorage.setItem(key, JSON.stringify(stash))
    else sessionStorage.removeItem(key)
  } catch {
    // Сховище заборонене або повне: лишається попередження про незбережені зміни.
  }
}

function blockHeading(block: HomeBlock): string {
  return block.type === 'tiles' ? block.data.items.map((t) => t.title).join(', ') : block.type === 'quote' ? block.data.text : block.data.title
}

function SvitAboutToggle() {
  const notify = useSaveNotification()
  const qc = useQueryClient()
  const { data, error } = useQuery({ queryKey: queryKeys.adminHomeSettings, queryFn: homeAdminApi.settings })
  const save = useMutation({
    mutationFn: (visible: boolean) => homeAdminApi.saveSettings({ svit_about_visible: visible }),
    onSuccess: (saved) => {
      qc.setQueryData(queryKeys.adminHomeSettings, saved)
      void qc.invalidateQueries({ queryKey: queryKeys.home })
      notify(saved.svit_about_visible ? 'Блок «Про нас» показано на /svit.' : 'Блок «Про нас» приховано на /svit.')
    },
    onError: (e) => notify(formatApiError(e), 'error'),
  })
  return (
    <div className="card">
      <label className="flex cursor-pointer items-start gap-3">
        <input
          type="checkbox"
          className="mt-1 h-5 w-5 shrink-0 accent-teal-deep"
          checked={data?.svit_about_visible ?? false}
          disabled={!data || save.isPending}
          onChange={(e) => save.mutate(e.target.checked)}
        />
        <span>
          <span className="block font-medium">Показувати блок «Про нас» на /svit</span>
          <span className="block text-sm text-muted">
            Діє одразу, без публікації, і не залежить від блока «Про проєкт» на головній. Текст блока — на /svit/admin, вкладка «Контент сайту».
          </span>
        </span>
      </label>
      {error && <p role="alert" className="mt-2 text-sm text-red-700">{formatApiError(error)}</p>}
    </div>
  )
}

export default function HomeEditor({ page }: { page: BannerPage }) {
  const api = useMemo(() => pageEditorApi(page), [page])
  const stashKey = page === 'home' ? 'gaido-home-editor' : `gaido-home-editor-${page}`
  const bannerOnly = page !== 'home'
  const notify = useSaveNotification()
  const qc = useQueryClient()
  const [draft, setDraft] = useState<HomeDraft | null>(null)
  const [content, setContent] = useState<HomePageContent | null>(null)
  const [allErrors, setErrors] = useState<HomeFieldError[]>([])
  const [loadError, setLoadError] = useState('')
  const [busy, setBusy] = useState<'' | 'save' | 'publish' | 'restore' | 'merge'>('')
  const [conflict, setConflict] = useState<HomeConflict | null>(null)
  const [note, setNote] = useState('')
  const [view, setView] = useState<View>({ kind: 'list' })
  const [openItems, setOpenItems] = useState<ReadonlySet<string>>(new Set())
  const [goal, setGoal] = useState<HomeFieldError | null>(null)
  const [announcement, setAnnouncement] = useState('')
  const errors = useMemo(() => (content ? allErrors.filter((e) => !isStaleError(content, e)) : []), [allErrors, content])
  const contentRef = useRef(content)
  contentRef.current = content
  const topRef = useRef<HTMLDivElement>(null)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const returnTo = useRef('')

  const dirty = Boolean(draft && content && !sameContent(content, draft.content))
  useUnsavedGuard(dirty)

  const load = useCallback(async () => {
    setLoadError('')
    try {
      const fresh = await api.draft()
      const stash = readStash(stashKey)
      setErrors(fresh.problems)
      if (stash && !sameContent(stash.content, fresh.content)) {
        // Стара revision: якщо хтось уже зберіг своє, сервер відповість конфліктом, і правки зведуться.
        setDraft({ ...fresh, revision: stash.revision, content: stash.base })
        setContent(stash.content)
        setNote('Відновлено незбережені зміни з цієї вкладки.')
      } else {
        writeStash(stashKey, null)
        setDraft(fresh)
        setContent(fresh.content)
      }
    } catch (e) {
      setLoadError(formatApiError(e))
    }
  }, [api, stashKey])
  useEffect(() => { void load() }, [load])

  useEffect(() => {
    if (draft && content) writeStash(stashKey, dirty ? { revision: draft.revision, base: draft.content, content } : null)
  }, [draft, content, dirty, stashKey])

  // Після «Редагувати» фокус іде на заголовок форми, а після повернення — на ту саму кнопку.
  useEffect(() => {
    if (view.kind === 'edit') headingRef.current?.focus()
    else if (view.kind === 'list' && returnTo.current) {
      document.getElementById(`home-edit-${returnTo.current}`)?.focus()
      returnTo.current = ''
    }
  }, [view])

  // Перехід до поля з помилкою: форма й картка вже намальовані. Стоїть після попереднього ефекту, щоб заголовок не забрав фокус.
  useEffect(() => {
    if (!goal) return
    const { block_id, item_id = '', field } = goal
    const target = document.getElementById(fieldId(block_id, item_id, field)) ?? document.getElementById(fieldId(block_id, item_id, 'card')) ?? headingRef.current
    target?.scrollIntoView({ block: 'center' })
    target?.focus({ preventScroll: true })
    setGoal(null)
  }, [goal])

  const setItemOpen = useCallback((key: string, open: boolean) => {
    setOpenItems((prev) => {
      const next = new Set(prev)
      if (open) next.add(key)
      else next.delete(key)
      return next
    })
  }, [])

  const editor = useMemo(() => content && {
    content,
    errors,
    clearError: (key: string) => setErrors((list) => list.filter((e) => errorKey(e) !== key)),
    announce: setAnnouncement,
    openItems,
    setItemOpen,
  }, [content, errors, openItems, setItemOpen])

  if (!draft || !content || !editor) {
    return (
      <div className="card space-y-3">
        {loadError ? (
          <>
            <p role="alert" className="text-red-700">Не вдалося завантажити сторінку: {loadError}</p>
            <button type="button" className="btn-primary" onClick={() => void load()}>Спробувати ще раз</button>
          </>
        ) : (
          <p className="text-muted">Завантаження сторінки…</p>
        )}
      </div>
    )
  }

  /** Приймає відповідь сервера. Набране, поки йшов запит, лишається незбереженим. */
  const accept = (next: HomeDraft, sent?: HomePageContent) => {
    const now = contentRef.current
    setDraft(next)
    setContent(sent && now && !sameContent(now, sent) ? mergeContent(sent, now, next.content).content : next.content)
    setErrors(next.problems)
    setConflict(null)
  }

  const fail = (e: unknown) => {
    const fields = getHomeFieldErrors(e)
    const stale = getApiErrorCode(e) === 'REVISION_CONFLICT'
    if (stale) setConflict(getHomeConflict(e) ?? { revision: 0, author: '', updated_at: '' })
    if (fields.length > 0) setErrors(fields)
    // Порада сервера «оновіть сторінку» тут зайва: правки можна обʼєднати на місці.
    notify(stale ? 'Чернетку вже змінили. Оберіть, що зробити з вашими змінами.' : formatApiError(e), 'error')
    topRef.current?.scrollIntoView({ block: 'start' })
  }

  const run = async (kind: typeof busy, action: () => Promise<void>) => {
    setBusy(kind)
    setNote('')
    try {
      await action()
    } catch (e) {
      fail(e)
    } finally {
      setBusy('')
    }
  }

  const saveDraft = async () => {
    const next = await api.saveDraft(draft.revision, content)
    accept(next, content)
    return next
  }

  const save = () => run('save', async () => {
    await saveDraft()
    notify('Чернетку збережено. На сайті поки без змін.')
  })

  const preview = () => run('save', async () => {
    if (dirty) await saveDraft()
    setView({ kind: 'preview' })
  })

  const publish = () => {
    if (!window.confirm(`Опублікувати зміни на сторінці «${PAGE_NAMES[page]}»? Їх одразу побачать усі відвідувачі.`)) return
    void run('publish', async () => {
      const saved = dirty ? await saveDraft() : draft
      accept(await api.publish(saved.revision), saved.content)
      void qc.invalidateQueries({ queryKey: bannerOnly ? queryKeys.banner(page) : queryKeys.home })
      void qc.invalidateQueries({ queryKey: queryKeys.adminHomeVersions(page) })
      notify(`Зміни на сторінці «${PAGE_NAMES[page]}» опубліковано.`)
    })
  }

  const restore = (version: HomeVersion) => {
    const loses = dirty ? 'Незбережені зміни та поточну чернетку буде замінено.' : draft.status === 'draft' ? 'Поточну чернетку буде замінено.' : ''
    if (!window.confirm([`Відновити версію від ${formatMoment(version.published_at)} у чернетку?`, loses].filter(Boolean).join('\n\n'))) return
    void run('restore', async () => {
      accept(await api.restore(version.id, draft.revision))
      setView({ kind: 'list' })
      setNote('Версію відновлено в чернетку. Перевірте її та опублікуйте.')
      notify('Версію відновлено в чернетку.')
    })
  }

  /** Після конфлікту: беремо чужу чернетку й накладаємо на неї свої правки. */
  const merge = () => run('merge', async () => {
    const theirs = await api.draft()
    const { content: merged, overlaps } = mergeContent(draft.content, content, theirs.content)
    setDraft(theirs)
    setContent(merged)
    setErrors(theirs.problems)
    setConflict(null)
    setNote(
      overlaps.length > 0
        ? `Правки обʼєднано. Обидва редактори змінили: ${overlaps.join(', ')} — тут лишилася ваша версія. Перевірте й збережіть.`
        : 'Правки обох редакторів обʼєднано. Перевірте й збережіть чернетку.',
    )
  })

  const takeTheirs = () => {
    if (dirty && !window.confirm('Відкинути ваші зміни та взяти збережене іншим редактором?')) return
    void run('merge', async () => {
      accept(await api.draft())
      setNote('Завантажено останню збережену чернетку.')
    })
  }

  const discard = () => {
    if (!window.confirm('Скасувати всі незбережені зміни?')) return
    // Не з памʼяті: відновлені зміни могли початися зі старішої чернетки.
    writeStash(stashKey, null)
    setNote('')
    setConflict(null)
    void load()
  }

  const setBlock = (block: HomeBlock) => setContent((c) => c && { ...c, blocks: c.blocks.map((b) => (b.id === block.id ? block : b)) })

  const goTo = (error: HomeFieldError) => {
    const id = error.item_id ?? ''
    const column = error.block_id === FOOTER_ID ? content.footer.columns.find((c) => c.links.some((l) => l.id === id)) : undefined
    if (column) setItemOpen(`${FOOTER_ID}/${column.id}`, true)
    if (id) setItemOpen(`${error.block_id}/${id}`, true)
    setView({ kind: 'edit', id: error.block_id })
    setGoal(error)
  }

  const openEdit = (id: string) => setView({ kind: 'edit', id })
  const backToList = () => {
    if (view.kind === 'edit') returnTo.current = view.id
    setView({ kind: 'list' })
  }

  const closed = closedSections(content)
  const errorCount = (id: string) => errors.filter((e) => e.block_id === id).length
  const canPublish = dirty || draft.status === 'draft'
  const editButton = (id: string) => (
    <button type="button" id={`home-edit-${id}`} className="btn-secondary text-sm" onClick={() => openEdit(id)}>
      Редагувати<span className="sr-only">: {blockName(id)}</span>
    </button>
  )
  const problemMark = (id: string) => errorCount(id) > 0 && <span className="text-sm font-medium text-red-700">Помилок: {errorCount(id)}</span>
  const fixedRow = (id: string, about: string) => (
    <div className="card-flat flex flex-wrap items-center justify-between gap-3 bg-page p-3">
      <div className="min-w-0 pl-9">
        <p className="font-medium">{blockName(id)}</p>
        <p className="text-sm text-muted">{about}</p>
      </div>
      <div className="flex items-center gap-3">{problemMark(id)}{editButton(id)}</div>
    </div>
  )

  const block = view.kind === 'edit' ? content.blocks.find((b) => b.id === view.id) : undefined

  return (
    <EditorContext.Provider value={editor}>
      <div ref={topRef} className="scroll-mt-20 space-y-5">
        <p className="sr-only" role="status" aria-live="polite">{announcement}</p>

        <div className="card sticky top-16 z-30 space-y-3 md:top-20">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0">
              <p className="font-medium" role="status">{dirty ? 'Є незбережені зміни' : STATUS_LABEL[draft.status]}</p>
              {draft.updated_at && (
                <p className="hidden text-sm text-muted sm:block">
                  {draft.status === 'published' ? 'Опубліковано' : 'Збережено'} {formatMoment(draft.updated_at)}{draft.author && `, ${draft.author}`}
                </p>
              )}
            </div>
            <div className="flex flex-wrap gap-2">
              {dirty && <button type="button" className="btn-ghost text-sm" disabled={Boolean(busy)} onClick={discard}>Скасувати зміни</button>}
              <button type="button" className="btn-secondary text-sm" disabled={Boolean(busy) || !dirty} onClick={() => void save()}>
                {busy === 'save' ? 'Збереження…' : 'Зберегти чернетку'}
              </button>
              <button type="button" className="btn-primary text-sm" disabled={Boolean(busy) || !canPublish} onClick={publish}>
                {busy === 'publish' ? 'Публікація…' : 'Опублікувати'}
              </button>
            </div>
          </div>
          <div className="flex flex-wrap gap-2 border-t border-divider pt-3">
            <button type="button" className={cn(view.kind === 'list' || view.kind === 'edit' ? 'btn-primary' : 'btn-secondary', 'text-sm')} onClick={backToList}>{bannerOnly ? 'Банер' : 'Блоки'}</button>
            <button type="button" className={cn(view.kind === 'preview' ? 'btn-primary' : 'btn-secondary', 'text-sm')} disabled={Boolean(busy)} onClick={() => void preview()}>
              {dirty ? 'Зберегти й переглянути' : 'Передперегляд'}
            </button>
            <button type="button" className={cn(view.kind === 'versions' ? 'btn-primary' : 'btn-secondary', 'text-sm')} onClick={() => setView({ kind: 'versions' })}>Версії</button>
          </div>
        </div>

        {conflict && (
          <div role="alert" className="card space-y-3 border-amber-300 bg-amber-50">
            <p className="font-medium">Сторінку вже змінив інший редактор або інша вкладка</p>
            <p className="text-sm">
              {conflict.author && `Автор змін: ${conflict.author}. `}
              {conflict.updated_at && `Час: ${formatMoment(conflict.updated_at)}. `}
              {dirty ? 'Ваші зміни нікуди не зникли, вони досі в полях.' : 'Завантажте останню чернетку, щоб продовжити.'}
            </p>
            <div className="flex flex-wrap gap-2">
              {dirty && <button type="button" className="btn-primary" disabled={Boolean(busy)} onClick={() => void merge()}>Обʼєднати з моїми змінами</button>}
              <button type="button" className={dirty ? 'btn-secondary' : 'btn-primary'} disabled={Boolean(busy)} onClick={takeTheirs}>
                {dirty ? 'Відкинути мої зміни' : 'Завантажити чернетку'}
              </button>
            </div>
          </div>
        )}

        {note && <p role="status" className="rounded-2xl border border-frame bg-tint px-4 py-3">{note}</p>}

        {errors.length > 0 && (
          <section className="card space-y-2 border-red-200 bg-red-50" aria-label="Помилки">
            <p className="font-medium text-red-800">Виправте помилки: {errors.length}</p>
            <ul className="space-y-1">
              {errors.map((e, i) => (
                <li key={`${errorKey(e)}-${i}`}>
                  <button type="button" className="rounded-md text-left text-sm text-red-800 underline underline-offset-4 hover:no-underline focus-visible:outline-2 focus-visible:outline-teal-deep" onClick={() => goTo(e)}>
                    {errorPlace(content, e)}: {e.message}
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}

        {bannerOnly && (view.kind === 'list' || view.kind === 'edit') && content.blocks.map((hero) => (
          hero.type === 'hero' && (
            <ScopeContext.Provider key={hero.id} value={{ blockId: hero.id, itemId: '' }}>
              <div className="card space-y-4">
                <h2 className="section-title-sm">Банер «{PAGE_NAMES[page]}»</h2>
                <HomePhotoField
                  image={hero.data.image}
                  spec={PHOTO_SPECS[page]}
                  onChange={(image) => setBlock({ ...hero, data: { ...hero.data, image } })}
                />
              </div>
            </ScopeContext.Provider>
          )
        ))}

        {!bannerOnly && view.kind === 'list' && (
          <>
            <div className="card space-y-3">
              <div>
                <h2 className="section-title-sm">Блоки головної</h2>
                <p className="mt-1 text-sm text-muted">
                  Порядок у списку — порядок на сторінці. Перетягуйте за ⠿, натискайте кнопки зі стрілками або станьте на ⠿ і натискайте стрілки вгору та вниз.
                </p>
              </div>
              {fixedRow(HEADER_ID, 'Завжди вгорі. Змінюються лише пункти меню.')}
              <SortableList
                items={content.blocks}
                label="Блоки головної"
                name={(b) => blockName(b.id)}
                rowClassName="card-flat p-3"
                onMove={(from, to) => setContent((c) => c && { ...c, blocks: moveItem(c.blocks, from, to) })}
              >
                {(b, { handle, arrows }) => {
                  const state = blockState(b, closed)
                  return (
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                      <div className="flex min-w-0 flex-[1_1_16rem] items-center gap-1">
                        {handle}
                        <div className={cn('min-w-0', state !== 'visible' && 'text-muted')}>
                          <p className="font-medium">{blockName(b.id)}</p>
                          <p className="line-clamp-1 text-sm text-muted">{blockHeading(b)}</p>
                        </div>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        {problemMark(b.id)}
                        <span className={state === 'visible' ? 'badge-teal' : 'text-sm text-muted'}>{STATE_LABEL[state]}</span>
                        <button
                          type="button"
                          className="btn-secondary text-sm"
                          onClick={() => {
                            setBlock({ ...b, visible: !b.visible })
                            setAnnouncement(`«${blockName(b.id)}» ${b.visible ? 'приховано' : 'показано'}`)
                          }}
                        >
                          {b.visible ? 'Приховати' : 'Показати'}<span className="sr-only">: {blockName(b.id)}</span>
                        </button>
                        {editButton(b.id)}
                        {arrows}
                      </div>
                    </div>
                  )
                }}
              </SortableList>
              {fixedRow(FOOTER_ID, 'Завжди внизу. Колонки, контакти та правові посилання.')}
            </div>
            <SvitAboutToggle />
          </>
        )}

        {!bannerOnly && view.kind === 'edit' && (
          <div className="card space-y-5">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h2 ref={headingRef} tabIndex={-1} className="section-title-sm outline-none">{blockName(view.id)}</h2>
              <button type="button" className="btn-ghost" onClick={backToList}>← До списку блоків</button>
            </div>
            <ScopeContext.Provider value={{ blockId: view.id, itemId: '' }}>
              {view.id === HEADER_ID && <HeaderForm links={content.header.links} onChange={(links) => setContent((c) => c && { ...c, header: { links } })} />}
              {view.id === FOOTER_ID && <FooterForm footer={content.footer} onChange={(footer) => setContent((c) => c && { ...c, footer })} />}
              {block && <BlockForm key={block.id} block={block} onChange={setBlock} />}
            </ScopeContext.Provider>
          </div>
        )}

        {view.kind === 'preview' && (
          <div className="card">
            {dirty && <p className="mb-3 text-sm text-amber-900">Тут збережена чернетка. Щоб побачити останні зміни, натисніть «Зберегти й переглянути».</p>}
            <HomePreview page={page} draft={draft} />
          </div>
        )}
        {view.kind === 'versions' && <div className="card"><HomeVersions page={page} busy={Boolean(busy)} onRestore={restore} /></div>}
      </div>
    </EditorContext.Provider>
  )
}
