import { useRef, useState } from 'react'
import { PhotoIcon, XMarkIcon } from '@heroicons/react/24/outline'
import { providerApi } from '@gaido/api-client/api/discover'
import { formatApiError, resolveMediaUrl } from '@gaido/api-client/api/http'
import { cn } from '@gaido/ui-primitives/cn'
import { BUSINESS_MAX_PHOTOS } from '../../lib/businessForm'
import { isLikelyImageFile, processImageFile } from '../../lib/imageProcess'
import { FOCUS_RING } from '../catalog/focusRing'

type Props = {
  photos: string[]
  onChange: (update: (photos: string[]) => string[]) => void
  onBusyChange: (busy: boolean) => void
  error?: string
  max?: number
  upload?: (file: { blob: Blob; filename: string }) => Promise<{ public_key: string }>
  hint?: string
}

async function prepare(file: File) {
  if (!isLikelyImageFile(file)) throw new Error('Додайте зображення: JPG, PNG або WebP.')
  try {
    return await processImageFile(file, { maxDimension: 1600, maxBytes: 450 * 1024 })
  } catch {
    throw new Error('Не вдалося прочитати зображення. Спробуйте JPG, PNG або WebP.')
  }
}

export default function PhotoField({
  photos,
  onChange,
  onBusyChange,
  error,
  max = BUSINESS_MAX_PHOTOS,
  upload = providerApi.uploadBusinessPhoto,
  hint = `До ${max} фото. Перше буде обкладинкою картки. Зміни зʼявляться після збереження.`,
}: Props) {
  const inputRef = useRef<HTMLInputElement>(null)
  const addRef = useRef<HTMLButtonElement>(null)
  const [busy, setBusy] = useState(false)
  const [uploadError, setUploadError] = useState('')
  const free = max - photos.length

  const addFiles = async (files: File[]) => {
    if (files.length === 0) return
    setBusy(true)
    onBusyChange(true)
    setUploadError(files.length > free ? `Можна додати не більше ${max} фото.` : '')
    try {
      for (const file of files.slice(0, free)) {
        const { public_key } = await upload(await prepare(file))
        onChange((current) => [...current, public_key].slice(0, max))
      }
    } catch (e) {
      setUploadError(
        formatApiError(e, {
          RATE_LIMITED: 'Забагато завантажень поспіль. Зачекайте хвилину.',
          ACCOUNT_BLOCKED: 'Акаунт заблоковано, тому фото не завантажуються.',
        }),
      )
    } finally {
      setBusy(false)
      onBusyChange(false)
    }
  }

  return (
    <fieldset data-field="photos" className="space-y-3" aria-describedby="photos-hint">
      <legend className="form-field-label">Фото</legend>
      <p id="photos-hint" className="text-sm text-muted">
        {hint}
      </p>
      {photos.length > 0 && (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
          {photos.map((key, i) => (
            <li key={key} className="space-y-1.5">
              <div className="relative aspect-4/3 overflow-hidden rounded-xl bg-sand-100">
                <img src={resolveMediaUrl(key)} alt={`Фото ${i + 1}`} loading="lazy" className="h-full w-full object-cover" />
                <button
                  type="button"
                  aria-label={`Прибрати фото ${i + 1}`}
                  className={cn('absolute right-1.5 top-1.5 inline-flex h-9 w-9 items-center justify-center rounded-xl border border-border bg-surface text-ink', FOCUS_RING)}
                  onClick={() => {
                    onChange((current) => current.filter((k) => k !== key))
                    addRef.current?.focus()
                  }}
                >
                  <XMarkIcon className="h-5 w-5" aria-hidden />
                </button>
              </div>
              {i === 0 ? (
                <p className="flex min-h-10 items-center justify-center text-sm font-medium text-ink">Обкладинка</p>
              ) : (
                <button
                  type="button"
                  aria-label={`Зробити фото ${i + 1} обкладинкою`}
                  className={cn('btn-secondary w-full text-sm', FOCUS_RING)}
                  onClick={() => onChange((current) => [key, ...current.filter((k) => k !== key)])}
                >
                  На обкладинку
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
      <input
        ref={inputRef}
        type="file"
        accept="image/*"
        multiple
        hidden
        onChange={(e) => {
          const files = [...(e.target.files ?? [])]
          e.target.value = ''
          void addFiles(files)
        }}
      />
      <button
        ref={addRef}
        type="button"
        className={cn('btn-secondary min-h-12 gap-2 px-4 max-sm:w-full', FOCUS_RING)}
        aria-disabled={busy || free <= 0}
        onClick={() => {
          if (!busy && free > 0) inputRef.current?.click()
        }}
      >
        <PhotoIcon className="h-5 w-5" aria-hidden />
        {busy ? 'Завантажуємо…' : free > 0 ? 'Додати фото' : `Додано ${max} фото`}
      </button>
      {(error || uploadError) && (
        <p className="text-sm text-red-700" role="alert">{uploadError || error}</p>
      )}
    </fieldset>
  )
}
