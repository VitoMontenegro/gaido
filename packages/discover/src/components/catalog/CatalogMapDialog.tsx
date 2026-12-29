import { Suspense, useLayoutEffect, useRef } from 'react'
import { useQuery } from '@tanstack/react-query'
import { XMarkIcon } from '@heroicons/react/24/outline'
import { businessesApi } from '@gaido/api-client/api/businesses'
import type { BusinessQuery } from '@gaido/api-client/api/types/businesses'
import { cn } from '@gaido/ui-primitives/cn'
import { lazyImport } from '@gaido/ui-primitives/lazyImport'
import { FOCUS_RING } from './focusRing'

const loadMap = () => import('../discover/DiscoverMap')
const DiscoverMap = lazyImport(loadMap as () => Promise<{ default: React.ComponentType<any> }>)

type Props = { title: string; query: BusinessQuery; onClose: () => void }

/** Мапа на весь екран. <dialog> сам утримує фокус і повертає його кнопці після закриття. */
export default function CatalogMapDialog({ title, query, onClose }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  const { data, isPending, isError, refetch } = useQuery({
    queryKey: ['business-map-points', query],
    queryFn: ({ signal }) => businessesApi.mapPoints(query, signal),
    staleTime: 60_000,
  })

  useLayoutEffect(() => {
    const dialog = ref.current
    dialog?.showModal()
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = overflow
      dialog?.close()
    }
  }, [])

  return (
    <dialog
      ref={ref}
      aria-labelledby="catalog-map-title"
      className="m-0 h-dvh max-h-none w-screen max-w-none bg-page p-0 text-ink"
      onCancel={(e) => {
        e.preventDefault()
        onClose()
      }}
    >
      <div className="flex h-full flex-col">
        <div className="flex items-center justify-between gap-4 border-b border-divider bg-surface px-5 py-3">
          <h2 id="catalog-map-title" className="min-w-0 text-base leading-tight md:text-lg">{title}</h2>
          <button type="button" className={cn('btn-primary shrink-0 gap-2 px-4', FOCUS_RING)} onClick={onClose}>
            <XMarkIcon className="h-5 w-5" aria-hidden />
            Сховати мапу
          </button>
        </div>
        <div className="relative min-h-0 flex-1">
          {isError ? (
            <div className="flex h-full flex-col items-center justify-center gap-4 p-5 text-center" role="alert">
              <p>Не вдалося завантажити мапу.</p>
              <button type="button" className={cn('btn-secondary', FOCUS_RING)} onClick={() => void refetch()}>Спробувати ще раз</button>
            </div>
          ) : isPending ? (
            <p className="flex h-full items-center justify-center text-muted" role="status">Завантажуємо мапу…</p>
          ) : (
            <Suspense fallback={<p className="flex h-full items-center justify-center text-muted" role="status">Завантажуємо мапу…</p>}>
              <DiscoverMap points={data.items} />
              {data.items.length === 0 && (
                <p className="absolute inset-x-5 top-5 mx-auto max-w-sm rounded-xl bg-surface px-4 py-3 text-center shadow-[0_12px_32px_rgba(0,0,0,0.08)]" role="status">
                  За цими умовами на мапі нічого немає.
                </p>
              )}
            </Suspense>
          )}
        </div>
      </div>
    </dialog>
  )
}
