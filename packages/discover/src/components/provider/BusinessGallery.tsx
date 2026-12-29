import { useState } from 'react'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../catalog/focusRing'

/** Велике фото та мініатюри. Без фото нічого не показуємо. */
export default function BusinessGallery({ photos, name }: { photos: string[]; name: string }) {
  const [active, setActive] = useState(0)
  const current = photos[active] ?? photos[0]
  if (!current) return null

  return (
    <div className="space-y-3">
      <div className="aspect-4/3 overflow-hidden rounded-3xl border border-frame bg-sand-100 md:aspect-16/10">
        <img
          src={resolveMediaUrl(current)}
          alt={photos.length > 1 ? `${name}: фото ${photos.indexOf(current) + 1} з ${photos.length}` : name}
          fetchPriority="high"
          className="h-full w-full object-cover"
        />
      </div>
      {photos.length > 1 && (
        <ul className="grid grid-cols-4 gap-2 sm:grid-cols-6 md:grid-cols-8" aria-label="Фото">
          {photos.map((key, i) => (
            <li key={key}>
              <button
                type="button"
                aria-label={`Показати фото ${i + 1}`}
                aria-pressed={key === current}
                className={cn(
                  'block aspect-square w-full overflow-hidden rounded-xl border-2',
                  key === current ? 'border-ink' : 'border-transparent',
                  FOCUS_RING,
                )}
                onClick={() => setActive(i)}
              >
                <img src={resolveMediaUrl(key)} alt="" loading="lazy" decoding="async" className="h-full w-full object-cover" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
