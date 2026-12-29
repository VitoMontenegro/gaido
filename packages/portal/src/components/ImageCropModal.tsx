import { useCallback, useEffect, useRef, useState } from 'react'
import Cropper, { type Area } from 'react-easy-crop'
import { formatBytes, photoWidthWarning, processCroppedImage, type PhotoSize, type ProcessedImage, type ProcessImageOptions, type RasterFormat } from '../lib/imageProcess'

type ImageCropModalProps = {
  imageSrc: string
  aspect: number
  title?: string
  outputFormat?: RasterFormat
  maxBytes?: number
  /** Велике фото: показує розмір кадру і не зменшує його нижче за потрібний. */
  size?: PhotoSize
  onCancel: () => void
  onComplete: (file: ProcessedImage) => void
}

export function ImageCropModal({
  imageSrc,
  aspect,
  title = 'Обрізка фото',
  outputFormat,
  maxBytes,
  size,
  onCancel,
  onComplete,
}: ImageCropModalProps) {
  const [crop, setCrop] = useState({ x: 0, y: 0 })
  const [zoom, setZoom] = useState(1)
  const [area, setArea] = useState<Area | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const dialogRef = useRef<HTMLDialogElement>(null)
  // showModal сам утримує фокус у вікні й повертає його кнопці, що вікно відкрила.
  useEffect(() => {
    const dialog = dialogRef.current
    dialog?.showModal()
    return () => dialog?.close()
  }, [])

  const onCropComplete = useCallback((_: Area, pixels: Area) => {
    setArea(pixels)
  }, [])

  const confirm = async () => {
    if (!area) return
    setBusy(true)
    setError('')
    try {
      const opts: ProcessImageOptions = {
        format: outputFormat,
        maxBytes,
        filename: 'photo',
        ...(size && { maxDimension: size.maxWidth, keepSize: true }),
      }
      const file = await processCroppedImage(imageSrc, area, opts)
      onComplete(file)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Помилка обробки')
    } finally {
      setBusy(false)
    }
  }

  const targetLabel = formatBytes(maxBytes ?? 150 * 1024)

  const sizeWarning = size && area ? photoWidthWarning(area.width, area.height, size.minWidth) : ''

  return (
    <dialog
      ref={dialogRef}
      aria-label={title}
      className="m-auto w-[calc(100%-2rem)] max-w-lg rounded-3xl bg-surface p-4 text-ink shadow-xl backdrop:bg-ink/60"
      onCancel={(e) => {
        e.preventDefault()
        if (!busy) onCancel()
      }}
    >
      <div className="mb-3 flex items-center justify-between gap-3">
        <h3 className="font-display text-lg font-medium uppercase text-ink">{title}</h3>
        <button type="button" className="text-sm text-muted hover:text-ink" onClick={onCancel}>
          Скасувати
        </button>
      </div>

      <div className="relative h-72 overflow-hidden rounded-2xl bg-sand-100">
        <Cropper
          image={imageSrc}
          crop={crop}
          zoom={zoom}
          aspect={aspect}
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

      {size ? (
        <p className={sizeWarning ? 'mt-2 text-sm text-amber-800' : 'mt-2 text-sm text-muted'} role="status">
          {sizeWarning || (area ? `Кадр ${area.width}×${area.height} px — розміру досить.` : '')}
        </p>
      ) : (
        <p className="mt-2 text-xs text-muted-light">
          Після обрізки збережемо як {outputFormat === 'jpeg' ? 'JPEG' : 'WebP/JPEG'} (~{targetLabel}, якщо можливо без втрати якості).
        </p>
      )}

      {error && <p className="mt-2 text-xs text-red-600">{error}</p>}

      <div className="mt-4 flex justify-end gap-2">
        <button type="button" className="btn-secondary" onClick={onCancel} disabled={busy}>
          Скасувати
        </button>
        <button type="button" className="btn-primary" onClick={() => void confirm()} disabled={busy || !area}>
          {busy ? 'Обробка…' : 'Зберегти'}
        </button>
      </div>
    </dialog>
  )
}
