import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import type { PhotoCrop } from '@gaido/api-client/api/types/home'
import { CropStage } from '@gaido/ui-primitives/photo-editor/CropStage'
import { DEFAULT_COLOR_ADJUSTMENTS, EMPTY_DRAW_STATE, fitCropToAspect, FULL_CROP_RECT } from '@gaido/ui-primitives/photo-editor/math'
import type { EditorState, NormalizedRect } from '@gaido/ui-primitives/photo-editor/types'
import { photoWidthWarning } from '../lib/imageProcess'

type Props = {
  imageSrc: string
  initialCrop?: PhotoCrop
  aspect: number
  minWidth: number
  onCancel: () => void
  onSave: (crop: PhotoCrop | undefined) => Promise<void>
}

function toPixels(rect: NormalizedRect, width: number, height: number): PhotoCrop {
  const w = Math.max(1, Math.min(width, Math.round(rect.w * width)))
  const h = Math.max(1, Math.min(height, Math.round(rect.h * height)))
  return {
    x: Math.max(0, Math.min(width - w, Math.round(rect.x * width))),
    y: Math.max(0, Math.min(height - h, Math.round(rect.y * height))),
    width: w,
    height: h,
  }
}

function savedRect(crop: PhotoCrop | undefined, image: HTMLImageElement): NormalizedRect {
  if (!crop) return FULL_CROP_RECT
  const { x, y, width, height } = crop
  const { naturalWidth: w, naturalHeight: h } = image
  if (x + width > w || y + height > h) return FULL_CROP_RECT
  return { x: x / w, y: y / h, w: width / w, h: height / h }
}

function Dimension({ label, value, max, onChange }: {
  label: string
  value: number
  max: number
  onChange: (value: number) => void
}) {
  const [text, setText] = useState(String(value))
  useEffect(() => setText(String(value)), [value])
  return (
    <label className="flex items-center gap-2">
      {label}
      <input
        type="number" min={1} max={max} value={text}
        className="w-22 rounded-lg bg-white/10 p-2 text-white"
        onChange={(e) => {
          setText(e.target.value)
          if (e.target.validity.valid && e.target.value) onChange(e.target.valueAsNumber)
        }}
        onBlur={() => setText(String(value))}
      />
    </label>
  )
}

export default function BannerCropModal({ imageSrc, initialCrop, aspect, minWidth, onCancel, onSave }: Props) {
  const [image, setImage] = useState<HTMLImageElement>()
  const [crop, setCrop] = useState(FULL_CROP_RECT)
  const [zoom, setZoom] = useState(1)
  const [locked, setLocked] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    const img = new Image()
    img.onload = () => {
      setCrop(savedRect(initialCrop, img))
      setImage(img)
    }
    img.onerror = () => setError('Не вдалося відкрити оригінал.')
    img.src = imageSrc
    return () => { img.onload = img.onerror = null }
  }, [imageSrc, initialCrop])

  useEffect(() => {
    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const cancel = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !busy) onCancel()
    }
    window.addEventListener('keydown', cancel)
    return () => {
      document.body.style.overflow = overflow
      window.removeEventListener('keydown', cancel)
    }
  }, [busy, onCancel])

  const width = image?.naturalWidth || 1
  const height = image?.naturalHeight || 1
  const pixels = toPixels(crop, width, height)
  const state: EditorState = {
    crop, aspectId: 'original', rotation: 0, flipX: false,
    colors: DEFAULT_COLOR_ADJUSTMENTS, draw: EMPTY_DRAW_STATE,
  }
  const warning = image && photoWidthWarning(pixels.width, pixels.height, minWidth)
  const resize = (size: Partial<PhotoCrop>) => {
    const next = { ...pixels, ...size }
    setLocked(false)
    setCrop({
      x: Math.min(next.x, width - next.width) / width,
      y: Math.min(next.y, height - next.height) / height,
      w: next.width / width, h: next.height / height,
    })
  }
  const full = () => {
    setCrop(FULL_CROP_RECT)
    setZoom(1)
    setLocked(false)
  }
  const reset = () => {
    setError('')
    setZoom(1)
    setLocked(false)
    if (image) setCrop(savedRect(initialCrop, image))
  }
  const save = async () => {
    setBusy(true)
    setError('')
    try {
      await onSave(pixels.width === width && pixels.height === height ? undefined : pixels)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Не вдалося зберегти фото.')
    } finally {
      setBusy(false)
    }
  }

  return createPortal(
    <div role="dialog" aria-modal="true" aria-label="Редагування банера" className="fixed inset-0 z-[9999] flex h-dvh flex-col bg-[#1c1c1c] text-white">
      <div className="flex items-center justify-between p-3 text-sm">
        <button type="button" onClick={onCancel} disabled={busy}>Скасувати</button>
        {image && <span>{width} × {height} px</span>}
        <button type="button" className="btn-primary" disabled={!image || busy} onClick={() => void save()}>
          {busy ? 'Збереження…' : 'Готово'}
        </button>
      </div>
      {image && <CropStage img={image} state={state} zoom={zoom} lockInitialAspect={locked ? aspect : null} onCropChange={setCrop} />}
      {error && <p role="alert" className="p-2 text-center text-red-300">{error}</p>}
      {warning && <p role="status" className="text-center text-sm text-amber-200">{warning}</p>}
      <fieldset disabled={!image || busy} className="max-h-[45dvh] shrink-0 space-y-3 overflow-auto p-4 text-sm">
        <div className="flex flex-wrap items-center justify-center gap-3">
          <Dimension label="Ширина, px" max={width} value={pixels.width} onChange={(width) => resize({ width })} />
          <Dimension label="Висота, px" max={height} value={pixels.height} onChange={(height) => resize({ height })} />
          <label className="flex items-center gap-2">Масштаб
            <input type="range" min={0.5} max={3} step={0.05} value={zoom} onChange={(e) => setZoom(e.target.valueAsNumber)} />
            {Math.round(zoom * 100)}%
          </label>
        </div>
        <div className="flex flex-wrap justify-center gap-2 [&>button]:rounded-lg [&>button]:bg-white/10 [&>button]:px-3 [&>button]:py-2 [&>button[aria-pressed=true]]:bg-teal-deep">
          <button type="button" onClick={full}>Усе фото</button>
          <button type="button" aria-pressed={!locked} onClick={() => setLocked(false)}>Вільна рамка</button>
          <button type="button" aria-pressed={locked} onClick={() => {
            setLocked(true)
            setCrop(fitCropToAspect(crop, aspect, width, height))
          }}>{aspect === 3 ? 'Банер 3:1' : 'Кадр для телефона'}</button>
          <button type="button" onClick={reset}>Скинути</button>
        </div>
      </fieldset>
    </div>,
    document.body,
  )
}
