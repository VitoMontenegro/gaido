import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { classifiedsApi, ownClassifiedsApi } from '@gaido/api-client/api/classifieds'
import { RUBRICS, classifiedErrorMessage, classifiedFormValues, MY_CLASSIFIEDS_PATH, newClassifiedValues } from '../../lib/classifieds'
import type { OwnClassified } from '@gaido/api-client/api/types/classifieds'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../../components/catalog/focusRing'
import ClassifiedForm from '../../components/forum/ClassifiedForm'
import { Seo } from '../../lib/seo'

export default function ClassifiedFormPage() {
  const { id } = useParams()
  const [params] = useSearchParams()
  const qc = useQueryClient()
  const navigate = useNavigate()
  const editing = id !== undefined
  const numericId = Number(id)

  const categories = useQuery({ queryKey: ['classified-categories'], queryFn: () => classifiedsApi.categories(), staleTime: 300_000 })
  // PUT замінює все, тому форму заповнюємо лише свіжою відповіддю.
  const query = useQuery({
    queryKey: ['own-classified', numericId],
    queryFn: () => ownClassifiedsApi.get(numericId),
    enabled: editing,
    retry: false,
    gcTime: 0,
    refetchOnMount: 'always',
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  })
  const [item, setItem] = useState<OwnClassified | null>(null)
  if (editing && !item && query.data && query.isFetchedAfterMount && !query.isError) setItem(query.data)

  const saved = (result: OwnClassified) => {
    for (const key of ['own-classifieds', 'classifieds', 'classified']) void qc.invalidateQueries({ queryKey: [key] })
    qc.removeQueries({ queryKey: ['contacts', 'classified', result.id] })
    navigate(MY_CLASSIFIEDS_PATH, {
      state: {
        notice: editing
          ? 'Зміни збережено. Оголошення надіслано на модерацію.'
          : 'Оголошення надіслано на модерацію. Після перевірки воно зʼявиться на форумі, а ми надішлемо сповіщення.',
      },
    })
  }

  const title = editing ? 'Редагування оголошення' : 'Нове оголошення'
  const failed = (editing && !item && query.isError ? query.error : null) ?? categories.error
  const ready = categories.data && (!editing || item)
  const rubric = RUBRICS.find((r) => r === params.get('rubric'))

  return (
    <div className="space-y-4">
      <Seo title={pageTitle(title)} path={MY_CLASSIFIEDS_PATH} noIndex />
      <h1 className="section-title-sm">{title}</h1>
      {item && (item.status === 'published' || item.status === 'archived') && (
        <p className="rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink" role="note">
          {item.status === 'published'
            ? 'Оголошення опубліковане. Після збереження змін воно знову піде на модерацію й зникне з форуму, доки модератор його не перевірить.'
            : 'Після збереження змін оголошення знову піде на модерацію.'}
        </p>
      )}
      {item?.status === 'rejected' && item.reject_reason && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-ink wrap-anywhere">Причина відхилення: {item.reject_reason}</p>
      )}
      {ready ? (
        <ClassifiedForm
          initial={item ? classifiedFormValues(item) : newClassifiedValues(rubric)}
          item={item ?? undefined}
          categories={categories.data.items}
          onSaved={saved}
        />
      ) : failed ? (
        <div className="card-flat space-y-3 p-4" role="alert">
          <p className="text-muted">{classifiedErrorMessage(failed)}</p>
          <div className="flex flex-wrap gap-3">
            <button
              type="button"
              className={cn('btn-secondary px-4', FOCUS_RING)}
              onClick={() => {
                if (editing) void query.refetch()
                void categories.refetch()
              }}
            >
              Спробувати ще раз
            </button>
            <Link to={MY_CLASSIFIEDS_PATH} className={cn('btn-ghost', FOCUS_RING)}>Мої оголошення</Link>
          </div>
        </div>
      ) : (
        <div className="h-96 animate-pulse rounded-3xl bg-sand-100" role="status" aria-label="Завантаження" />
      )}
    </div>
  )
}
