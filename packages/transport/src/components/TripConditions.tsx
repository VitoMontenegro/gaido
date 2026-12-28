import { useEffect, useId, useRef, useState } from 'react'
import type { TransportTripType } from '@gaido/api-client/api/types/transport'
import { tripTypeNames } from '../lib/tripFormat'

/** Тип поїздки та посилки. Незаповнене не показується. */
export function TripTerms({ tripType, takesParcels, className = '' }: { tripType: TransportTripType | null; takesParcels: boolean | null; className?: string }) {
  const parts = [tripType && tripTypeNames[tripType], takesParcels !== null && `Бере посилки: ${takesParcels ? 'Так' : 'Ні'}`].filter(Boolean)
  if (!parts.length) return null
  return <p className={`text-sm text-muted ${className}`}>{parts.join(' · ')}</p>
}

/** «Додаткова інформація»: перші два рядки й «Читати повністю»; без тексту немає й заголовка. */
export function ExtraInfo({ text }: { text?: string | null }) {
  const id = useId()
  const ref = useRef<HTMLParagraphElement>(null)
  const [expanded, setExpanded] = useState(false)
  const [clipped, setClipped] = useState(false)

  useEffect(() => {
    const el = ref.current
    if (!el || expanded) return
    const measure = () => setClipped(el.scrollHeight > el.clientHeight + 1)
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [text, expanded])

  if (!text) return null
  return (
    <div className="min-w-0 text-sm text-ink">
      <p className="font-medium">Додаткова інформація</p>
      <p ref={ref} id={id} className={`whitespace-pre-line [overflow-wrap:anywhere] ${expanded ? '' : 'line-clamp-2'}`}>
        {text}
      </p>
      {(clipped || expanded) && (
        <button
          type="button"
          className="vezu-focus inline-flex min-h-11 items-center rounded-md font-medium text-teal-deep hover:underline"
          aria-expanded={expanded}
          aria-controls={id}
          onClick={() => setExpanded((v) => !v)}
        >
          {expanded ? 'Згорнути' : 'Читати повністю'}
        </button>
      )}
    </div>
  )
}
