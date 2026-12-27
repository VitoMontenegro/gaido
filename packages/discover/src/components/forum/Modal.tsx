import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'
import { XMarkIcon } from '@heroicons/react/24/outline'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../catalog/focusRing'

/** Модальне вікно на <dialog>: фокус усередині, Esc закриває, після закриття фокус повертається. */
export default function Modal({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  const titleId = useId()

  useLayoutEffect(() => {
    const dialog = ref.current
    const opener = document.activeElement
    if (dialog && !dialog.open) dialog.showModal()
    // showModal ставить фокус на першу кнопку, тому потрібне поле фокусуємо самі.
    dialog?.querySelector<HTMLElement>('[data-autofocus]')?.focus()
    return () => {
      dialog?.close()
      if (opener instanceof HTMLElement) opener.focus()
    }
  }, [])

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      className="m-auto max-h-[calc(100dvh-2rem)] w-[min(32rem,calc(100vw-2rem))] overflow-y-auto rounded-3xl bg-surface p-5 text-left text-ink backdrop:bg-ink/40 md:p-6"
      // Подія приходить із затримкою: якщо вікно вже відкрите знову, її не враховуємо.
      onClose={() => {
        if (!ref.current?.open) onClose()
      }}
      onClick={(e) => {
        if (e.target === ref.current) onClose()
      }}
    >
      <div className="space-y-4">
        <div className="flex items-start justify-between gap-3">
          <h2 id={titleId} className="section-title-sm min-w-0">{title}</h2>
          <button
            type="button"
            aria-label="Закрити"
            className={cn('-mr-2 -mt-2 inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl hover:bg-sand-100', FOCUS_RING)}
            onClick={onClose}
          >
            <XMarkIcon className="h-5 w-5" aria-hidden />
          </button>
        </div>
        {children}
      </div>
    </dialog>
  )
}
