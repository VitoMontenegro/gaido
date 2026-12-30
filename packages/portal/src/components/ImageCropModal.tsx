import { PhotoEditorModal } from '@gaido/ui-primitives/photo-editor/index'
import {
  encodeEditedCanvas,
  type PhotoSize,
  type ProcessedImage,
  type ProcessImageOptions,
  type RasterFormat,
} from '../lib/imageProcess'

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
  return (
    <PhotoEditorModal
      imageSrc={imageSrc}
      title={title}
      initialAspect={aspect}
      lockInitialAspect={Boolean(aspect)}
      outputFormat={outputFormat}
      maxDimension={size ? size.maxWidth : 2400}
      minWidthWarning={size?.minWidth}
      onCancel={onCancel}
      onApply={async (file, canvas) => {
        const opts: ProcessImageOptions = {
          format: outputFormat,
          maxBytes,
          filename: 'photo',
          ...(size && { maxDimension: size.maxWidth, keepSize: true }),
        }
        const processed = await encodeEditedCanvas(canvas, file, opts)
        onComplete(processed)
      }}
    />
  )
}
