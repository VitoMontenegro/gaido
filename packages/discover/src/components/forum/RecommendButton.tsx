import { useState } from 'react'
import { useMutation, useQueryClient, type InfiniteData } from '@tanstack/react-query'
import { HandThumbUpIcon as HandThumbUpOutline } from '@heroicons/react/24/outline'
import { HandThumbUpIcon as HandThumbUpSolid } from '@heroicons/react/24/solid'
import { classifiedsApi } from '@gaido/api-client/api/classifieds'
import type { Classified, ClassifiedRecommendation } from '@gaido/api-client/api/types/classifieds'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { cn } from '@gaido/ui-primitives/cn'
import { classifiedErrorMessage } from '../../lib/classifieds'
import { FOCUS_RING } from '../catalog/focusRing'
import LoginPrompt from './LoginPrompt'

type Page = { items: Classified[]; total: number }

export default function RecommendButton({ item, className }: { item: Classified; className?: string }) {
  const { data: me } = useMe()
  const qc = useQueryClient()
  const [prompt, setPrompt] = useState(false)

  const patch = (result: ClassifiedRecommendation) => {
    const apply = (c: Classified) => (c.id === item.id ? { ...c, ...result } : c)
    const page = (p: Page) => ({ ...p, items: p.items.map(apply) })
    qc.setQueriesData<Page | InfiniteData<Page>>({ queryKey: ['classifieds'] }, (data) =>
      data && ('pages' in data ? { ...data, pages: data.pages.map(page) } : page(data)),
    )
    qc.setQueriesData<Classified>({ queryKey: ['classified', item.id] }, (data) => data && apply(data))
  }
  const mut = useMutation({
    mutationFn: (on: boolean) => classifiedsApi.recommend(item.id, on),
    onSuccess: patch,
  })

  // Власне оголошення рекомендувати не можна.
  if (item.is_own) {
    return <p className={cn('flex min-h-10 items-center text-sm text-muted', className)}>Рекомендацій: {item.recommendations_count}</p>
  }

  const active = Boolean(me) && item.is_recommended
  const Icon = active ? HandThumbUpSolid : HandThumbUpOutline

  return (
    <div className={className}>
      <button
        type="button"
        aria-pressed={active}
        aria-disabled={mut.isPending}
        className={cn('btn-secondary w-full gap-2 px-4', active && 'bg-brand-50 hover:bg-brand-100', FOCUS_RING)}
        onClick={() => {
          if (!me) setPrompt(true)
          else if (!mut.isPending) mut.mutate(!item.is_recommended)
        }}
      >
        <Icon className="h-5 w-5" aria-hidden />
        Рекомендую
        <span aria-label={`рекомендацій: ${item.recommendations_count}`}>{item.recommendations_count}</span>
      </button>
      {mut.isError && <p className="mt-1 text-sm text-red-700" role="alert">{classifiedErrorMessage(mut.error)}</p>}
      {prompt && (
        <LoginPrompt title="Увійдіть, щоб рекомендувати" text="Рекомендувати можуть лише зареєстровані користувачі." onClose={() => setPrompt(false)} />
      )}
    </div>
  )
}
