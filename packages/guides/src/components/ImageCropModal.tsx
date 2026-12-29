import { useCallback, useState } from 'react'
import Cropper, { type Area, type MediaSize } from 'react-easy-crop'
import { formatBytes, processCroppedImage, processImageFile, type ProcessedImage, type ProcessImageOptions, type RasterFormat } from '../lib/imageProcess'

type AspectPreset = { id: string; label: string; value: number | 'free' }

const ASPECT_PRESETS: AspectPreset[] = [
  { id: 'free', label: 'Вільна', value: 'free' },
  { id: '16:9', label: '16:9', value: 16 / 9 },
  { id: '4:3', label: '4:3', value: 4 / 3 },
  { id: '1:1', label: '1:1', value: 1 },
  { id: '3:4', label: '3:4', value: 3 / 4 },
]

type ImageCropModalProps = {
  imageSrc: string
  originalFile?: File
  aspect?: number
  allowFreeAspect?: boolean
  title?: string
  outputFormat?: RasterFormat
  maxBytes?: number
  onCancel: () => void
  onComplete: (file: ProcessedImage) => void
}

export function ImageCropModal({
  imageSrc,
  originalFile,
  aspect,
  allowFreeAspect = true,
  title = 'Обрізка фото',
  outputFormat,
  maxBytes,
  onCancel,
  onComplete,
}: ImageCropModalProps) {
  const [crop, setCrop] = useState({ x: 0, y: 0 })
  const [zoom, setZoom] = useState(1)
  const [naturalAspect, setNaturalAspect] = useState<number>(aspect || 4 / 3)
  const [selectedPreset, setSelectedPreset] = useState<string>(() => {
    if (!allowFreeAspect && aspect) {
      const exact = ASPECT_PRESETS.find((p) => typeof p.value === 'number' && Math.abs(p.value - aspect) < 0.05)
      return exact ? exact.id : '4:3'
    }
    return 'free'
  })
  const [area, setArea] = useState<Area | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const onMediaLoaded = useCallback((size: MediaSize) => {
    if (size.naturalWidth > 0 && size.naturalHeight > 0) {
      setNaturalAspect(size.naturalWidth / size.naturalHeight)
    }
  }, [])

  const onCropComplete = useCallback((_: Area, pixels: Area) => {
    setArea(pixels)
  }, [])

  const activePreset = ASPECT_PRESETS.find((p) => p.id === selectedPreset)
  const effectiveAspect =
    activePreset && activePreset.value !== 'free'
      ? activePreset.value
      : naturalAspect || aspect || 4 / 3

  const confirm = async () => {
    if (!area) return
    setBusy(true)
    setError('')
    try {
      const opts: ProcessImageOptions = {
        format: outputFormat,
        maxBytes,
        filename: 'photo',
      }
      const file = await processCroppedImage(imageSrc, area, opts)
      onComplete(file)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Помилка обробки')
    } finally {
      setBusy(false)
    }
  }

  const skipCrop = async () => {
    setBusy(true)
    setError('')
    try {
      const opts: ProcessImageOptions = {
        format: outputFormat,
        maxBytes: Math.max(maxBytes ?? 400 * 1024, 600 * 1024),
        maxDimension: 1800,
        filename: originalFile?.name || 'photo',
      }
      if (originalFile) {
        const file = await processImageFile(originalFile, opts)
        onComplete(file)
      } else {
        const res = await fetch(imageSrc)
        const blob = await res.blob()
        const raw = new File([blob], 'photo.jpg', { type: blob.type || 'image/jpeg' })
        const file = await processImageFile(raw, opts)
        onComplete(file)
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Помилка обробки фото')
    } finally {
      setBusy(false)
    }
  }

  const targetLabel = formatBytes(maxBytes ?? 150 * 1024)

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-ink/60 p-4" role="dialog" aria-modal="true">
      <div className="max-h-[94vh] w-full max-w-lg overflow-y-auto rounded-3xl bg-surface p-4 shadow-xl">
        <div className="mb-3 flex items-center justify-between gap-3">
          <h3 className="font-display text-lg font-medium uppercase text-ink">{title}</h3>
          <button type="button" className="text-sm text-muted hover:text-ink" onClick={onCancel} disabled={busy}>
            Скасувати
          </button>
        </div>

        {allowFreeAspect && (
          <div className="mb-3 flex flex-wrap gap-1.5" role="radiogroup" aria-label="Пропорції обрізки">
            {ASPECT_PRESETS.map((p) => {
              const on = selectedPreset === p.id
              return (
                <button
                  key={p.id}
                  type="button"
                  role="radio"
                  aria-checked={on}
                  onClick={() => setSelectedPreset(p.id)}
                  className={`rounded-full border px-2.5 py-1 text-xs font-medium transition ${
                    on ? 'border-teal-deep bg-teal-deep text-white' : 'border-border bg-white text-ink hover:bg-tint'
                  }`}
                >
                  {p.label}
                </button>
              )
            })}
          </div>
        )}

        <div className="relative h-72 touch-none overflow-hidden rounded-2xl bg-sand-100">
          <Cropper
            image={imageSrc}
            crop={crop}
            zoom={zoom}
            aspect={effectiveAspect}
            onMediaLoaded={onMediaLoaded}
            onCropChange={setCrop}
            onZoomChange={setZoom}
            onCropComplete={onCropComplete}
          />
        </div>

        <label className="mt-4 block text-sm text-muted">
          Масштаб
          <input
            type="range"
            min={1}
            max={3}
            step={0.05}
            value={zoom}
            onChange={(e) => setZoom(Number(e.target.value))}
            className="mt-2 w-full accent-teal-deep"
          />
        </label>

        <p className="mt-2 text-xs text-muted-light">
          Можна обрізати вручну або зберегти фото цілком без обрізки (горизонтальні й вертикальні фото 3:4 підтримуються, ~{targetLabel}).
        </p>

        {error && <p className="mt-2 text-xs text-red-600">{error}</p>}

        <div className="mt-4 flex flex-wrap justify-end gap-2">
          <button type="button" className="btn-secondary text-sm" onClick={onCancel} disabled={busy}>
            Скасувати
          </button>
          <button type="button" className="btn-secondary text-sm" onClick={() => void skipCrop()} disabled={busy}>
            {busy ? 'Обробка…' : 'Пропустити обрізку'}
          </button>
          <button type="button" className="btn-primary text-sm" onClick={() => void confirm()} disabled={busy || !area}>
            {busy ? 'Обробка…' : 'Застосувати кадр'}
          </button>
        </div>
      </div>
    </div>
  )
}
