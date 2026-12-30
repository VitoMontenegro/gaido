import { useId, useRef, useState, type PointerEvent } from 'react'
import { homeAdminApi } from '@gaido/api-client/api/home'
import type { HomeImage, HomePhoto } from '@gaido/api-client/api/types/home'
import { homePhotoSrc } from '@gaido/ui-primitives/homeImage'
import { photoWidthWarning, type PhotoSize } from '../../lib/imageProcess'
import { ImageUrlField } from '../ImageUrlField'
import { TextField } from './fields'
import { useField } from './context'

type Slot = PhotoSize & { aspect: number }
export type PhotoSpec = { desktop: Slot; phone: Slot; banner?: boolean }

const bannerSpec = (width: number, height: number): PhotoSpec => ({
  banner: true,
  desktop: { aspect: 3, minWidth: 1920, maxWidth: 2560 },
  phone: { aspect: width / height, minWidth: Math.min(1080, width), maxWidth: 1600 },
})

/** Пропорції — як у місць на сторінці; ширини — вимоги до банера й плиток з дорожньої карти. */
export const PHOTO_SPECS = {
  hero: bannerSpec(1448, 622),
  svit: bannerSpec(1000, 724),
  servis: bannerSpec(1100, 724),
  tile: { desktop: { aspect: 308 / 172, minWidth: 900, maxWidth: 1400 }, phone: { aspect: 308 / 172, minWidth: 480, maxWidth: 900 } },
  about: { desktop: { aspect: 5 / 4, minWidth: 1200, maxWidth: 1800 }, phone: { aspect: 5 / 4, minWidth: 900, maxWidth: 1400 } },
} satisfies Record<string, PhotoSpec>

const EMPTY: HomePhoto = { url: '', focus_x: 50, focus_y: 50 }
const percent = (value: number) => Math.max(0, Math.min(100, Math.round(value)))

/** Точка, яку сайт тримає в кадрі, коли місце для фото має інші пропорції. */
function FocusPicker({ photo, slot, label, onChange }: { photo: HomePhoto; slot: Slot; label: string; onChange: (photo: HomePhoto) => void }) {
  const id = useId()
  const [loaded, setLoaded] = useState({ url: '', width: 0, height: 0, failed: false })
  const src = homePhotoSrc(photo.url)
  const size = loaded.url === photo.url ? loaded : null
  const warning = size ? photoWidthWarning(size.width, size.height, slot.minWidth) : ''

  const point = (e: PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect()
    onChange({ ...photo, focus_x: percent(((e.clientX - box.left) / box.width) * 100), focus_y: percent(((e.clientY - box.top) / box.height) * 100) })
  }
  const slider = (axis: 'focus_x' | 'focus_y', text: string) => (
    <label htmlFor={`${id}-${axis}`} className="block text-sm text-muted">
      {text}: {photo[axis]}%
      <input
        id={`${id}-${axis}`}
        type="range"
        min={0}
        max={100}
        value={photo[axis]}
        className="block h-8 w-full accent-teal-deep"
        onChange={(e) => onChange({ ...photo, [axis]: Number(e.target.value) })}
      />
    </label>
  )

  if (size?.failed) return <p role="alert" className="text-sm text-red-700">Фото не відкривається. Завантажте його ще раз.</p>
  return (
    <div className="space-y-3">
      <div className="grid gap-4 sm:grid-cols-2">
        <div>
          <p className="mb-1 text-sm text-muted">Точка фокуса: натисніть на головне місце фото</p>
          <div
            className="relative inline-block max-w-full cursor-crosshair touch-none select-none overflow-hidden rounded-xl"
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture(e.pointerId)
              point(e)
            }}
            onPointerMove={(e) => e.buttons === 1 && point(e)}
          >
            <img
              src={src}
              alt=""
              draggable={false}
              className="block max-h-56 max-w-full"
              onLoad={(e) => setLoaded({ url: photo.url, width: e.currentTarget.naturalWidth, height: e.currentTarget.naturalHeight, failed: false })}
              onError={() => setLoaded({ url: photo.url, width: 0, height: 0, failed: true })}
            />
            <span
              className="pointer-events-none absolute h-7 w-7 -translate-x-1/2 -translate-y-1/2 rounded-full border-3 border-white bg-teal-deep/50 shadow-[0_0_0_2px_#087e79]"
              style={{ left: `${photo.focus_x}%`, top: `${photo.focus_y}%` }}
              aria-hidden
            />
          </div>
        </div>
        <div>
          <p className="mb-1 text-sm text-muted">Як буде на сайті</p>
          <img
            src={src}
            alt={label}
            className="w-full max-w-72 rounded-xl border border-frame object-cover"
            style={{ aspectRatio: slot.aspect, objectPosition: `${photo.focus_x}% ${photo.focus_y}%` }}
          />
        </div>
      </div>
      <div className="grid gap-x-4 sm:grid-cols-2">
        {slider('focus_x', 'Фокус по горизонталі')}
        {slider('focus_y', 'Фокус по вертикалі')}
      </div>
      {warning ? (
        <p className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">{warning}</p>
      ) : (
        size && <p className="text-sm text-muted">Розмір фото: {size.width}×{size.height} px</p>
      )}
    </div>
  )
}

type Props = { image: HomeImage; spec: PhotoSpec; onChange: (image: HomeImage) => void; note?: string }

/** Фото блока: файл для компʼютера, окремий кадр для телефона, фокус і опис. */
export default function HomePhotoField({ image, spec, onChange, note }: Props) {
  const desktopField = useField('image.desktop.url')
  const phoneField = useField('image.mobile.url')
  // Щойно обраний оригінал: кадр для телефона з нього чіткіший, ніж зі стиснутої копії.
  const original = useRef<{ url: string; file: File } | null>(null)
  const picked = useRef<File | null>(null)

  const setPhoto = (slot: 'desktop' | 'mobile', url: string) => {
    if (slot === 'desktop') {
      desktopField.touch()
      original.current = picked.current && url ? { url, file: picked.current } : null
      picked.current = null
    } else phoneField.touch()
    onChange({ ...image, [slot]: url ? { ...EMPTY, url } : EMPTY })
  }

  const desktopOriginal = image.desktop.original_url || image.desktop.url
  const bannerField = (slot: 'desktop' | 'mobile') => spec.banner ? {
    photo: image[slot],
    desktopOriginal,
    onSave: (photo: HomePhoto) => {
      const field = slot === 'desktop' ? desktopField : phoneField
      field.touch()
      onChange({ ...image, [slot]: photo })
    },
  } : undefined

  const loadDesktop = async () => {
    if (original.current?.url === image.desktop.url) return original.current.file
    const res = await fetch(homePhotoSrc(desktopOriginal))
    if (!res.ok) throw new Error(String(res.status))
    const blob = await res.blob()
    return new File([blob], 'photo', { type: blob.type })
  }

  return (
    <section className="space-y-5 rounded-2xl bg-page p-4" aria-label="Фото">
      <div>
        <h4 className="font-medium text-ink">Фото</h4>
        {note && <p className="mt-1 text-sm text-muted">{note}</p>}
      </div>
      <div className="space-y-3">
        <ImageUrlField
          label="Для компʼютера"
          value={image.desktop.url}
          hint={`JPEG, PNG або WebP, від ${spec.desktop.minWidth} px завширшки.`}
          cropAspect={spec.desktop.aspect}
          maxBytes={6 * 1024 * 1024}
          size={spec.desktop}
          banner={bannerField('desktop')}
          send={homeAdminApi.uploadPhoto}
          onFile={(file) => { picked.current = file }}
          inputId={desktopField.id}
          problem={desktopField.error}
          thumbnail={false}
          onChange={(url) => setPhoto('desktop', url)}
        />
        {image.desktop.url && (
          <FocusPicker photo={image.desktop} slot={spec.desktop} label="Кадр для компʼютера" onChange={(desktop) => onChange({ ...image, desktop })} />
        )}
      </div>
      <div className="space-y-3 border-t border-divider pt-4">
        <ImageUrlField
          label="Для телефона"
          value={image.mobile.url}
          hint={image.mobile.url ? 'Видаліть це фото, щоб на телефоні було те саме, що й на компʼютері.' : 'Порожньо — на телефоні те саме фото, що й на компʼютері.'}
          cropAspect={spec.phone.aspect}
          maxBytes={6 * 1024 * 1024}
          size={spec.phone}
          banner={bannerField('mobile')}
          send={homeAdminApi.uploadPhoto}
          cropFrom={image.desktop.url ? { label: 'Вирізати кадр із фото для компʼютера', load: loadDesktop } : undefined}
          inputId={phoneField.id}
          problem={phoneField.error}
          thumbnail={false}
          onChange={(url) => setPhoto('mobile', url)}
        />
        {image.mobile.url && (
          <FocusPicker photo={image.mobile} slot={spec.phone} label="Кадр для телефона" onChange={(mobile) => onChange({ ...image, mobile })} />
        )}
      </div>
      <TextField
        field="image.alt"
        label="Опис фото"
        hint="Що зображено: для незрячих відвідувачів і пошуковиків. Обовʼязковий, якщо є фото."
        value={image.alt}
        onChange={(alt) => onChange({ ...image, alt })}
      />
    </section>
  )
}
