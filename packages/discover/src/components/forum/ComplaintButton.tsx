import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { complaintsApi, COMPLAINT_REASON_MAX, COMPLAINT_REASON_MIN } from '@gaido/api-client/api/classifieds'
import { ApiClientError, formatApiError } from '@gaido/api-client/api/http'
import type { Classified } from '@gaido/api-client/api/types/classifieds'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../catalog/focusRing'
import LoginPrompt from './LoginPrompt'
import Modal from './Modal'

const ERRORS: Record<string, string> = {
  COMPLAINT_EXISTS: 'Ви вже надіслали скаргу на це оголошення, її ще розглядають.',
  OWN_TARGET: 'Не можна скаржитися на власне оголошення.',
  ACCOUNT_BLOCKED: 'Акаунт заблоковано, тому скаргу надіслати не можна.',
  NOT_FOUND: 'Оголошення вже недоступне.',
  RATE_LIMITED: 'Забагато скарг поспіль. Спробуйте пізніше.',
  VALIDATION_ERROR: `Опишіть причину: від ${COMPLAINT_REASON_MIN} до ${COMPLAINT_REASON_MAX} символів.`,
}

export default function ComplaintButton({ item, className }: { item: Classified; className?: string }) {
  const { data: me } = useMe()
  const [open, setOpen] = useState(false)

  if (item.is_own) return null

  return (
    <>
      <button type="button" className={cn('btn-ghost px-2 text-sm underline underline-offset-4', FOCUS_RING, className)} onClick={() => setOpen(true)}>
        Поскаржитись
      </button>
      {open &&
        (me ? (
          <ComplaintDialog item={item} onClose={() => setOpen(false)} />
        ) : (
          <LoginPrompt title="Увійдіть, щоб поскаржитись" text="Скарги приймаємо від зареєстрованих користувачів." onClose={() => setOpen(false)} />
        ))}
    </>
  )
}

/** Форму замінює подяка: фокус переносимо на кнопку, інакше він губиться. */
const focusOnMount = (node: HTMLButtonElement | null) => node?.focus()

function ComplaintDialog({ item, onClose }: { item: Classified; onClose: () => void }) {
  const [reason, setReason] = useState('')
  const [invalid, setInvalid] = useState(false)
  const mut = useMutation({
    mutationFn: () => complaintsApi.create({ target_type: 'classified', target_id: item.id, reason: reason.trim() }),
  })
  const error = invalid
    ? ERRORS.VALIDATION_ERROR
    : mut.isError
      ? mut.error instanceof ApiClientError
        ? formatApiError(mut.error, ERRORS)
        : 'Не вдалося надіслати. Перевірте зʼєднання з інтернетом і спробуйте ще раз.'
      : ''

  return (
    <Modal title="Поскаржитись" onClose={onClose}>
      {mut.isSuccess ? (
        <>
          <p role="status">Дякуємо, скаргу надіслано. Модератор її перевірить.</p>
          <button type="button" ref={focusOnMount} className={cn('btn-primary px-5', FOCUS_RING)} onClick={onClose}>Закрити</button>
        </>
      ) : (
        <form
          noValidate
          className="space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (mut.isPending) return
            if (reason.trim().length < COMPLAINT_REASON_MIN) {
              setInvalid(true)
              return
            }
            mut.mutate()
          }}
        >
          <p className="text-sm text-muted wrap-anywhere">Оголошення: {item.title}</p>
          <label className="block space-y-1">
            <span className="form-field-label">Що не так? *</span>
            <textarea
              data-autofocus
              className={cn('input', error && 'border-red-600')}
              rows={4}
              maxLength={COMPLAINT_REASON_MAX}
              placeholder="Наприклад, шахрайство або заборонений товар"
              aria-invalid={error ? true : undefined}
              value={reason}
              onChange={(e) => {
                setReason(e.target.value)
                setInvalid(false)
              }}
            />
          </label>
          {error && <p className="text-sm text-red-700" role="alert">{error}</p>}
          <button type="submit" className={cn('btn-primary px-5 max-sm:w-full', FOCUS_RING)} aria-disabled={mut.isPending}>
            {mut.isPending ? 'Надсилаємо…' : 'Надіслати скаргу'}
          </button>
        </form>
      )}
    </Modal>
  )
}
