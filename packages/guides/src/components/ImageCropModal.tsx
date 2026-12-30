import { PhotoEditorModal } from '@gaido/ui-primitives/photo-editor/index'
import {
  encodeEditedCanvas,
  type ProcessedImage,
  type ProcessImageOptions,
  type RasterFormat,
} from '../lib/imageProcess'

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
  aspect,
  allowFreeAspect = true,
  title = 'Обрізка фото',
  outputFormat,
  maxBytes,
  onCancel,
  onComplete,
}: ImageCropModalProps) {
  return (
    <PhotoEditorModal
      imageSrc={imageSrc}
      title={title}
      initialAspect={aspect}
      lockInitialAspect={!allowFreeAspect && Boolean(aspect)}
      outputFormat={outputFormat}
      maxDimension={2400}
      onCancel={onCancel}
      onApply={async (file, canvas) => {
        const opts: ProcessImageOptions = {
          format: outputFormat,
          maxBytes,
          filename: 'photo',
        }
        const processed = await encodeEditedCanvas(canvas, file, opts)
        onComplete(processed)
      }}
    />
  )
}
