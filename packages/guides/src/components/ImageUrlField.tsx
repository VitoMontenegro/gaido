import { useRef, useState } from 'react'
import { adminApi, formatApiError, resolveMediaUrl } from '@gaido/api-client/api/client'
import {
  createCropImageSource,
  formatBytes,
  isLikelyImageFile,
  type CropImageSource,
  type ProcessedImage,
  type RasterFormat,
} from '../lib/imageProcess'
import { ImageCropModal } from './ImageCropModal'

export type ImageUrlFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
  /** Викликається після завантаження або видалення — не під час введення URL */
  onPersist?: (value: string) => void
  hint?: string
  /** Увімкнути обрізку перед завантаженням */
  cropAspect?: number
  /** Цільовий розмір файлу після стиснення */
  maxBytes?: number
  /** Примусовий формат для гідів / аватарів */
  outputFormat?: RasterFormat
  simpleUpload?: boolean
  /** Власний завантажувач; за замовчуванням POST /api/v1/media */
  upload?: (file: ProcessedImage) => Promise<{ public_key: string }>
}

export function ImageUrlField({
  label,
  value,
  onChange,
  onPersist,
  hint,
  cropAspect = 1,
  maxBytes = 150 * 1024,
  outputFormat = 'webp',
  simpleUpload = false,
  upload: uploadFile = adminApi.uploadMedia,
}: ImageUrlFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const cropRef = useRef<CropImageSource | null>(null)
  const [uploading, setUploading] = useState(false)
  const [preparing, setPreparing] = useState(false)
  const [error, setError] = useState('')
  const [currentCrop, setCurrentCrop] = useState<CropImageSource | null>(null)
  const [currentRawFile, setCurrentRawFile] = useState<File | undefined>(undefined)
  const [lastSize, setLastSize] = useState<number | null>(null)
  const preview = value ? resolveMediaUrl(value) : ''

  const revokeCrop = () => {
    cropRef.current?.revoke()
    cropRef.current = null
    setCurrentCrop(null)
    setCurrentRawFile(undefined)
  }

  const upload = async (file: ProcessedImage) => {
    setUploading(true)
    setError('')
    try {
      const { public_key } = await uploadFile(file)
      onChange(public_key)
      onPersist?.(public_key)
      setLastSize(file.blob.size)
    } catch (e) {
      setError(formatApiError(e))
    } finally {
      setUploading(false)
    }
  }

  const openCropForFile = async (file: File) => {
    revokeCrop()
    const source = await createCropImageSource(file)
    cropRef.current = source
    setCurrentCrop(source)
    setCurrentRawFile(file)
  }

  const onFileSelected = async (file: File) => {
    if (!isLikelyImageFile(file)) {
      setError('Оберіть файл зображення')
      return
    }
    setError('')
    setPreparing(true)
    try {
      await openCropForFile(file)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Помилка читання файлу')
    } finally {
      setPreparing(false)
    }
  }

  const editExisting = async () => {
    if (!preview) return
    setPreparing(true)
    setError('')
    try {
      const res = await fetch(preview)
      if (!res.ok) throw new Error('Не вдалося завантажити фото')
      const blob = await res.blob()
      const file = new File([blob], 'photo.jpg', { type: blob.type || 'image/jpeg' })
      await openCropForFile(file)
    } catch {
      setError('Не вдалося відкрити фото для редагування. Оберіть файл із пристрою.')
    } finally {
      setPreparing(false)
    }
  }

  const defaultHint =
    hint ??
    `Обрізка ${cropAspect === 1 ? '1:1' : ''}, ${outputFormat === 'jpeg' ? 'JPEG' : 'WebP/JPEG'}, ціль ~${formatBytes(maxBytes)}`

  return (
    <>
      <div className="space-y-2">
        {simpleUpload ? <p className="text-sm font-medium text-ink">{label}</p> : <label className="block text-sm text-muted">
          {label}
          <input
            className="input mt-1"
            value={value}
            placeholder="https://… або завантажте файл"
            onChange={(e) => onChange(e.target.value)}
          />
        </label>}
        <p className="text-xs text-muted-light">{simpleUpload ? 'Оберіть фото, на якому добре видно ваше обличчя.' : defaultHint}</p>
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="button"
            className="btn-secondary py-2 text-sm"
            disabled={uploading || preparing}
            onClick={() => inputRef.current?.click()}
          >
            {uploading ? 'Завантаження…' : preparing ? 'Підготовка…' : simpleUpload ? (value ? 'Змінити фото' : 'Обрати фото') : 'Завантажити та обрізати'}
          </button>
          {value && (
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
            accept="image/jpeg,image/png,image/webp,image/heic,image/*"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0]
              if (file) void onFileSelected(file)
              e.target.value = ''
            }}
          />
          {preview && !simpleUpload && (
            <img src={preview} alt="" className="h-16 w-16 rounded-2xl object-cover border border-frame" />
          )}
        </div>
        {lastSize != null && !simpleUpload && (
          <p className="text-xs text-muted-light">Останнє завантаження: {formatBytes(lastSize)}</p>
        )}
        {error && <p className="text-xs text-red-600">{error}</p>}
      </div>

      {currentCrop && (
        <ImageCropModal
          imageSrc={currentCrop.url}
          originalFile={currentRawFile}
          aspect={cropAspect}
          allowFreeAspect={!simpleUpload}
          outputFormat={outputFormat}
          maxBytes={maxBytes}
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
