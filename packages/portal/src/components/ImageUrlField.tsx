import { useEffect, useRef, useState } from 'react'
import { adminApi, formatApiError, resolveMediaUrl } from '@gaido/api-client/api/client'
import {
  createCropImageSource,
  FULL_SOURCE_DIMENSION,
  formatBytes,
  isLikelyImageFile,
  photoFileProblem,
  processImageFile,
  processCroppedImage,
  type CropImageSource,
  type PhotoSize,
  type ProcessedImage,
  type RasterFormat,
} from '../lib/imageProcess'
import type { HomePhoto, PhotoCrop } from '@gaido/api-client/api/types/home'
import { homePhotoSrc } from '@gaido/ui-primitives/homeImage'
import BannerCropModal from './BannerCropModal'
import { ImageCropModal } from './ImageCropModal'

export type ImageUrlFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
  hint?: string
  /** Увімкнути обрізку перед завантаженням. false — файл цілком. */
  crop?: boolean
  /** Пропорція обрізки, якщо crop не вимкнено */
  cropAspect?: number
  /** Викликається після завантаження або видалення, не під час набору URL */
  onPersist?: (value: string) => void
  /** Цільовий розмір файлу після стиснення */
  maxBytes?: number
  /** Примусовий формат для гідів / аватарів */
  outputFormat?: RasterFormat
  /** Велике фото головної: сувора перевірка файлу, обрізка з оригіналу, розмір не зменшується нижче minWidth. */
  size?: PhotoSize
  /** Куди надсилати файл; без цього — загальне сховище медіа. */
  send?: (file: ProcessedImage) => Promise<{ public_key: string }>
  /** Обрізати вже наявне фото, не обираючи файл. */
  cropFrom?: { label: string; load: () => Promise<File> }
  /** Обраний файл до обрізки, перед onChange: з нього можна вирізати ще один кадр без втрати якості. */
  onFile?: (file: File) => void
  inputId?: string
  /** Помилка поля ззовні, наприклад відповідь сервера. */
  problem?: string
  /** false — мініатюру показує сам власник поля. */
  thumbnail?: boolean
  banner?: {
    photo: HomePhoto
    desktopOriginal?: string
    onSave: (photo: HomePhoto) => void
  }
}

export function ImageUrlField({
  label,
  value,
  onChange,
  hint,
  crop = true,
  cropAspect = 1,
  onPersist,
  maxBytes = 150 * 1024,
  outputFormat = 'webp',
  size,
  send = adminApi.uploadMedia,
  cropFrom,
  onFile,
  inputId,
  problem,
  thumbnail = true,
  banner,
}: ImageUrlFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const cropRef = useRef<CropImageSource | null>(null)
  const [uploading, setUploading] = useState(false)
  const [preparing, setPreparing] = useState(false)
  const [error, setError] = useState('')
  const [currentCrop, setCurrentCrop] = useState<CropImageSource | null>(null)
  const [lastSize, setLastSize] = useState<number | null>(null)
  const preview = value ? resolveMediaUrl(value) : ''

  const selected = useRef<File | null>(null)
  // Завантаження триває секунди: сусідні поля за цей час змінюються, тому викликаємо свіжі обробники.
  const originalUrl = useRef('')
  const editing = useRef(false)
  const latest = useRef({ onChange, onPersist, onFile, banner })
  latest.current = { onChange, onPersist, onFile, banner }
  const mounted = useRef(false)
  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
      cropRef.current?.revoke()
    }
  }, [])

  const revokeCrop = () => {
    cropRef.current?.revoke()
    cropRef.current = null
    setCurrentCrop(null)
  }

  const upload = async (file: ProcessedImage) => {
    setUploading(true)
    setError('')
    try {
      const { public_key } = await send(file)
      // Форму головної закрили: її старий вміст не має перезаписати новіші правки.
      if (size && !mounted.current) return
      if (selected.current) latest.current.onFile?.(selected.current)
      latest.current.onChange(public_key)
      latest.current.onPersist?.(public_key)
      setLastSize(file.blob.size)
    } catch (e) {
      setError(formatApiError(e))
    } finally {
      setUploading(false)
    }
  }

  const saveBanner = async (crop?: PhotoCrop) => {
    if (!banner || !currentCrop || !size) return
    const file = selected.current
    if (!originalUrl.current && file) {
      // Для великих файлів і HEIC/AVIF зберігаємо повний кадр із тими самими координатами.
      const original = file.size <= 10 * 1024 * 1024 && /image\/(png|jpe?g|webp)$/i.test(file.type)
        ? { blob: file, filename: file.name }
        : await processImageFile(file, { maxDimension: Infinity, keepSize: true, maxBytes })
      originalUrl.current = (await send(original)).public_key
    }
    const original = originalUrl.current
    if (!original) throw new Error('Не вдалося зберегти оригінал.')
    const existing = editing.current ? banner.photo : undefined
    let url = existing && !existing.crop ? existing.url : original
    if (crop) {
      const output = await processCroppedImage(currentCrop.url, crop, {
        maxDimension: size.maxWidth, keepSize: true, maxBytes, format: outputFormat,
      })
      url = (await send(output)).public_key
    }
    if (!mounted.current) return
    const focus = editing.current ? latest.current.banner?.photo : undefined
    latest.current.banner?.onSave({
      url, original_url: original, crop, focus_x: focus?.focus_x ?? 50, focus_y: focus?.focus_y ?? 50,
    })
    revokeCrop()
  }

  const onFileSelected = async (file: File, own = true) => {
    const fileProblem = size ? photoFileProblem(file) : isLikelyImageFile(file) ? '' : 'Оберіть файл зображення'
    if (fileProblem) {
      setError(fileProblem)
      return
    }
    setError('')
    if (!crop) {
      setUploading(true)
      try {
        const processed = await processImageFile(file, { maxBytes, format: outputFormat, filename: 'photo' })
        await upload(processed)
      } catch (e) {
        setError(e instanceof Error ? e.message : 'Помилка читання файлу')
      } finally {
        setUploading(false)
      }
      return
    }
    setPreparing(true)
    try {
      revokeCrop()
      const source = await createCropImageSource(file, banner ? Infinity : size ? FULL_SOURCE_DIMENSION : undefined)
      if (!mounted.current) {
        source.revoke()
        return
      }
      editing.current = false
      originalUrl.current = own ? '' : banner?.desktopOriginal ?? ''
      cropRef.current = source
      setCurrentCrop(source)
      selected.current = own ? file : null
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Помилка читання файлу')
    } finally {
      setPreparing(false)
    }
  }

  const cropExisting = async () => {
    if (!cropFrom) return
    setPreparing(true)
    setError('')
    try {
      await onFileSelected(await cropFrom.load(), false)
    } catch {
      setError('Не вдалося відкрити це фото для обрізки. Завантажте файл із компʼютера.')
    } finally {
      setPreparing(false)
    }
  }

  const editExisting = async () => {
    if (!preview) return
    setPreparing(true)
    setError('')
    try {
      const original = banner?.photo.original_url || value
      const res = await fetch(banner ? homePhotoSrc(original) : preview)
      if (!res.ok) throw new Error('Не вдалося завантажити фото')
      const blob = await res.blob()
      const file = new File([blob], 'photo.jpg', { type: blob.type || 'image/jpeg' })
      revokeCrop()
      const source = await createCropImageSource(file, banner ? Infinity : size ? FULL_SOURCE_DIMENSION : undefined)
      if (!mounted.current) {
        source.revoke()
        return
      }
      cropRef.current = source
      setCurrentCrop(source)
      selected.current = null
      originalUrl.current = original
      editing.current = true
    } catch {
      setError('Не вдалося відкрити фото для редагування. Оберіть файл із пристрою.')
    } finally {
      setPreparing(false)
    }
  }

  const defaultHint =
    hint ??
    (crop
      ? `Обрізка ${cropAspect === 1 ? '1:1' : ''}, ${outputFormat === 'jpeg' ? 'JPEG' : 'WebP/JPEG'}, ціль ~${formatBytes(maxBytes)}`
      : `Файл цілком, без обрізки, ціль ~${formatBytes(maxBytes)}`)

  return (
    <>
      <div className="space-y-2">
        <label className="block text-sm text-muted">
          {label}
          <input
            id={inputId}
            className="input mt-1"
            aria-invalid={problem ? true : undefined}
            aria-describedby={problem && inputId ? `${inputId}-error` : undefined}
            value={value}
            placeholder="https://… або завантажте файл"
            onChange={(e) => onChange(e.target.value)}
          />
        </label>
        {problem && <p id={inputId && `${inputId}-error`} className="text-sm text-red-700">{problem}</p>}
        <p className={size ? 'text-sm text-muted' : 'text-xs text-muted-light'}>{defaultHint}</p>
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            className="btn-secondary py-2 text-sm"
            disabled={uploading || preparing}
            onClick={() => inputRef.current?.click()}
          >
            {uploading ? 'Завантаження…' : preparing ? 'Підготовка…' : crop ? 'Завантажити та обрізати' : 'Завантажити'}
          </button>
          {cropFrom && (
            <button type="button" className="btn-secondary py-2 text-sm" disabled={uploading || preparing} onClick={() => void cropExisting()}>
              {cropFrom.label}
            </button>
          )}
          {value && crop && (banner || !cropFrom) && (
            <button
              type="button"
              className="btn-secondary py-2 text-sm"
              disabled={uploading || preparing}
              onClick={() => void editExisting()}
            >
              Редагувати фото
            </button>
          )}
          {value && (
            <button type="button" className="text-sm text-red-700 hover:underline" onClick={() => { onChange(''); onPersist?.(''); setLastSize(null) }}>
              Видалити
            </button>
          )}
          <input
            ref={inputRef}
            type="file"
            accept={size ? 'image/jpeg,image/png,image/webp,image/avif,image/heic,image/heif' : 'image/jpeg,image/png,image/webp,image/heic,image/*'}
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0]
              if (file) void onFileSelected(file)
              e.target.value = ''
            }}
          />
          {thumbnail && preview && (
            <img src={preview} alt="" className="h-16 w-16 rounded-2xl object-cover border border-frame" />
          )}
        </div>
        {lastSize != null && (
          <p className="text-xs text-muted-light">Останнє завантаження: {formatBytes(lastSize)}</p>
        )}
        {error && <p role="alert" className={size ? 'text-sm text-red-700' : 'text-xs text-red-600'}>{error}</p>}
      </div>

      {currentCrop && banner && size ? (
        <BannerCropModal
          imageSrc={currentCrop.url}
          aspect={cropAspect}
          initialCrop={editing.current ? banner.photo.crop : undefined}
          minWidth={size.minWidth}
          onCancel={revokeCrop}
          onSave={saveBanner}
        />
      ) : currentCrop && (
        <ImageCropModal
          imageSrc={currentCrop.url}
          aspect={cropAspect}
          outputFormat={outputFormat}
          maxBytes={maxBytes}
          size={size}
          title="Редагування фото"
          onCancel={revokeCrop}
          onComplete={(file) => {
            revokeCrop()
            void upload(file)
          }}
        />
      )}
    </>
  )
}
