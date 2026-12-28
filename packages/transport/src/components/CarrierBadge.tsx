import { useId, useState } from 'react'

/** Значок повного комплекту документів. Пояснення розкривається під ним, тому картка з overflow-hidden його не обрізає. */
export default function CarrierBadge({ show, className = '' }: { show?: boolean; className?: string }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  if (!show) return null
  return (
    // z-10: у картках-посиланнях значок лежить над розтягнутим посиланням.
    <div
      className={`relative z-10 w-fit max-w-full ${className}`}
      onKeyDown={(e) => {
        if (e.key === 'Escape') setOpen(false)
      }}
    >
      <button type="button" className="inline-flex min-h-11 items-center text-left" aria-expanded={open} aria-controls={id} onClick={() => setOpen(!open)}>
        <span className="rounded-full bg-teal/10 px-2.5 py-1 text-xs font-medium text-teal-dark">✓ Перевірений перевізник</span>
      </button>
      <p id={id} hidden={!open} role="status" className="mb-2 rounded-lg bg-sand-100 p-3 text-sm font-normal normal-case text-ink">
        Перевізник завантажив усі потрібні документи. Система не перевіряє їхню справжність
      </p>
    </div>
  )
}
