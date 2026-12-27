import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { discoverApi, providerApi } from '@gaido/api-client/api/discover'
import { formatApiError } from '@gaido/api-client/api/http'
import type { BusinessSubmitResult } from '@gaido/api-client/api/types/businesses'
import type { AddressVisibility, ProviderAccount, ServiceCategory } from '@gaido/api-client/api/types/discover'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../../components/catalog/focusRing'
import BusinessForm from '../../components/provider/BusinessForm'
import PointLocationForm, { VISIBILITY_LABELS } from '../../components/provider/PointLocationForm'
import JobsCabinet, { JOBS_SECTION_ID } from '../../components/jobs/JobsCabinet'
import { businessFormValues, type BusinessFormValues } from '../../lib/businessForm'
import { forgetBusinessForm } from '../../lib/returnTo'
import { Seo } from '../../lib/seo'

const OFFERING_STATUS: Record<string, string> = {
  published: 'Опубліковано',
  draft: 'Чернетка',
  rejected: 'Відхилено модератором',
}

export default function ProviderAccountPage() {
  const qc = useQueryClient()
  const { data: me } = useMe()
  const account = useQuery({
    queryKey: ['provider-account'],
    queryFn: () => providerApi.account(),
    refetchOnMount: 'always',
  })
  const categories = useQuery({ queryKey: ['categories'], queryFn: () => discoverApi.categories() })
  const [initial, setInitial] = useState<BusinessFormValues | null>(null)
  const [saved, setSaved] = useState<BusinessSubmitResult | null>(null)
  const savedRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    forgetBusinessForm()
  }, [])

  useEffect(() => {
    if (!saved) return
    savedRef.current?.focus()
    savedRef.current?.scrollIntoView({ block: 'center' })
  }, [saved])

  // Форму заповнюємо лише свіжими даними: відправка замінює все, і застарілий кеш стер би зміни.
  if (!initial && account.data && account.isFetchedAfterMount && !account.isError) {
    setInitial(businessFormValues(account.data))
  }

  const refresh = () => qc.invalidateQueries({ queryKey: ['provider-account'] })

  const onSaved = (result: BusinessSubmitResult) => {
    setSaved(result)
    void refresh()
    // Роль автора могли щойно видати.
    void qc.invalidateQueries({ queryKey: ['me'] })
    for (const key of ['businesses', 'business-map-points', 'categories', 'provider', 'seo-page-meta']) {
      void qc.invalidateQueries({ queryKey: [key] })
    }
    qc.removeQueries({ queryKey: ['contacts', 'provider', result.id] })
  }

  const seo = <Seo title={pageTitle('Мій бізнес')} path="/account/provider" noIndex />

  const failed = !initial ? (account.isError && !account.isFetching ? account.error : categories.error) : null
  if (failed) {
    return (
      <>
        {seo}
        <div className="card-flat space-y-3 p-6" role="alert">
          <h1 className="section-title-sm">Не вдалося завантажити дані</h1>
          <p className="text-muted">{formatApiError(failed)}</p>
          <button
            type="button"
            className={cn('btn-primary px-5', FOCUS_RING)}
            onClick={() => {
              void account.refetch()
              void categories.refetch()
            }}
          >
            Спробувати ще раз
          </button>
        </div>
      </>
    )
  }

  if (!initial || !account.data || !categories.data) {
    return (
      <>
        {seo}
        <div className="h-64 animate-pulse rounded-3xl bg-sand-100" role="status" aria-label="Завантаження" />
      </>
    )
  }

  const data = account.data
  const profile = data.profile
  const blocked = (profile ?? data.draft?.profile)?.status === 'blocked'
  const hasBusiness = Boolean(profile && data.main_offering_id)

  return (
    <>
      {seo}
      <div className="space-y-8">
        <header className="space-y-3">
          <h1 className="section-title wrap-anywhere">{hasBusiness ? 'Мій бізнес' : 'Додати бізнес'}</h1>
          {!hasBusiness && !blocked && (
            <p className="text-muted">Заповніть форму — бізнес зʼявиться в каталозі одразу після збереження.</p>
          )}
          {hasBusiness && profile && !saved && <StatusNote account={data} />}
        </header>

        {saved && (
          <div ref={savedRef} tabIndex={-1} role="status" className="space-y-3 rounded-3xl border border-teal bg-surface p-5 outline-none">
            <p className="text-lg font-medium text-ink">
              {saved.is_visible ? 'Збережено. Бізнес видно в каталозі.' : 'Дані збережено, але бізнес не показується в каталозі.'}
            </p>
            <p className="text-sm text-muted">
              {!saved.is_visible
                ? 'Модератор відхилив вашу основну послугу. Зверніться до підтримки.'
                : saved.status === 'verified'
                  ? 'Позначка «Перевірено» збережена.'
                  : 'Позначку «Перевірено» додасть модератор після перевірки.'}
            </p>
            <Link to={`/provider/${saved.slug}`} className={cn('btn-secondary px-4', FOCUS_RING)}>
              Переглянути картку
            </Link>
          </div>
        )}

        {blocked ? (
          <p className="rounded-xl bg-red-50 px-4 py-3 text-red-700" role="alert">
            Профіль заблоковано, тому бізнес не публікується. Зверніться до підтримки.
          </p>
        ) : (
          <BusinessForm
            initial={initial}
            categories={categories.data.items}
            isNew={!hasBusiness && !saved}
            sharedWithCarrier={me?.roles.includes('ROLE_CARRIER') ?? false}
            onSaved={onSaved}
          />
        )}

        {profile && hasBusiness && (
          <JobsCabinet
            categories={categories.data.items}
            readOnly={blocked}
            defaults={{ category: data.category?.slug, city_id: data.city_id }}
          />
        )}

        {profile && hasBusiness && !blocked && (
          <>
            <section className="space-y-4" aria-labelledby="points-title">
              <h2 id="points-title" className="section-title-sm">Адреси на мапі</h2>
              {(data.points ?? []).length > 0 && (
                <ul className="space-y-2">
                  {(data.points ?? []).map((pt) => (
                    <li key={pt.id} className="card-flat p-4 text-sm wrap-anywhere">
                      <span className="font-medium text-ink">{pt.label}</span>
                      {pt.address_text && pt.address_text !== pt.label && <span className="text-muted"> · {pt.address_text}</span>}
                      {pt.address_visibility && (
                        <span className="block text-muted">{VISIBILITY_LABELS[pt.address_visibility as AddressVisibility]}</span>
                      )}
                    </li>
                  ))}
                </ul>
              )}
              <PointLocationForm onSaved={() => void refresh()} />
            </section>

            <section className="space-y-4" aria-labelledby="offerings-title">
              <h2 id="offerings-title" className="section-title-sm">Ваші послуги</h2>
              <ul className="space-y-2">
                {(data.offerings ?? []).map((o) => (
                  <li key={o.id} className="card-flat flex flex-wrap justify-between gap-2 p-4 text-sm">
                    <span className="min-w-0 font-medium text-ink wrap-anywhere">{o.title}</span>
                    <span className="text-muted">{OFFERING_STATUS[o.status] ?? o.status}</span>
                  </li>
                ))}
              </ul>
              <OfferingForm categories={categories.data.items} onSaved={() => void refresh()} />
            </section>
          </>
        )}
      </div>
    </>
  )
}

function StatusNote({ account }: { account: ProviderAccount }) {
  const profile = account.profile
  if (!profile) return null
  const text = !account.is_visible
    ? 'Бізнес зараз не показується в каталозі.'
    : profile.status === 'verified'
      ? 'Бізнес у каталозі з позначкою «Перевірено».'
      : 'Бізнес уже видно в каталозі. Він на перевірці в модератора.'
  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl bg-sand-100 px-4 py-3 text-sm text-ink">
      <p>{text}</p>
      <Link to={`/provider/${profile.website_slug}`} className={cn('link-accent rounded text-sm', FOCUS_RING)}>
        Переглянути картку
      </Link>
      <Link to={{ hash: JOBS_SECTION_ID }} className={cn('link-accent rounded text-sm', FOCUS_RING)}>
        Вакансії
      </Link>
    </div>
  )
}

function OfferingForm({ categories, onSaved }: { categories: ServiceCategory[]; onSaved: () => void }) {
  const [title, setTitle] = useState('')
  const [categoryId, setCategoryId] = useState(0)
  const [description, setDescription] = useState('')
  const mut = useMutation({
    mutationFn: () =>
      providerApi.upsertOffering({
        title: title.trim(),
        slug: title.trim().toLowerCase().replace(/\s+/g, '-'),
        category_id: categoryId,
        description: description.trim(),
        formats: ['on_site'],
        languages: ['uk'],
        status: 'published',
      }),
    onSuccess: () => {
      setTitle('')
      setDescription('')
      setCategoryId(0)
      onSaved()
    },
  })

  return (
    <form
      className="card-flat space-y-3 p-4 md:p-6"
      onSubmit={(e) => {
        e.preventDefault()
        if (title.trim() && categoryId > 0 && !mut.isPending) mut.mutate()
      }}
    >
      <h3 className="text-base">Додати ще одну послугу</h3>
      <input className="input" aria-label="Назва послуги" placeholder="Назва послуги" value={title} onChange={(e) => setTitle(e.target.value)} required />
      <select className="input" aria-label="Категорія послуги" value={categoryId || ''} onChange={(e) => setCategoryId(Number(e.target.value))} required>
        <option value="">Оберіть категорію</option>
        {categories.map((c) => (
          <option key={c.id} value={c.id}>{c.name}</option>
        ))}
      </select>
      <textarea className="input" aria-label="Опис послуги" placeholder="Опис" value={description} onChange={(e) => setDescription(e.target.value)} />
      {mut.isError && <p className="text-sm text-red-700" role="alert">{formatApiError(mut.error)}</p>}
      <button type="submit" className={cn('btn-secondary px-5 max-sm:w-full', FOCUS_RING)} aria-disabled={mut.isPending}>
        {mut.isPending ? 'Збереження…' : 'Додати послугу'}
      </button>
    </form>
  )
}
