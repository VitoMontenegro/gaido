export type EditorMode = 'crop' | 'draw'

export type DrawTab = 'brush' | 'sticker' | 'text'

export type BrushTool = 'pen' | 'arrow' | 'marker' | 'neon' | 'blur' | 'eraser'

export type TextBgStyle = 'none' | 'filled' | 'outline'

export type AspectPresetId =
  | 'original'
  | 'square'
  | '2x3'
  | '3x5'
  | '3x4'
  | '4x5'
  | '5x7'
  | '9x16'
  | '16x9'

export type CropHandle = 'move' | 'nw' | 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w'

export type RotationAngle = 0 | 90 | 180 | 270

export type NormalizedPoint = {
  x: number
  y: number
}

export type NormalizedRect = {
  x: number
  y: number
  w: number
  h: number
}

export type ColorAdjustments = {
  autoEnhance: boolean
  brightness: number
  contrast: number
  saturation: number
  warmth: number
}

export type StrokeItem = {
  id: string
  tool: BrushTool
  color: string
  /** Normalized brush width relative to min(width, height). */
  size: number
  points: NormalizedPoint[]
}

export type StickerItem = {
  id: string
  emoji: string
  x: number
  y: number
  scale: number
  rotation: number
}

export type TextItem = {
  id: string
  text: string
  x: number
  y: number
  color: string
  bgStyle: TextBgStyle
  /** Normalized font size relative to min(width, height). */
  fontSize: number
  scale: number
  rotation: number
}

export type DrawLayerState = {
  strokes: StrokeItem[]
  stickers: StickerItem[]
  texts: TextItem[]
}

export type EditorState = {
  rotation: RotationAngle
  flipX: boolean
  crop: NormalizedRect
  aspectId: AspectPresetId
  colors: ColorAdjustments
  draw: DrawLayerState
}

export type AspectPreset = {
  id: AspectPresetId
  label: string
  ratio: number | null
}

export type PhotoEditorModalProps = {
  imageSrc: string
  title?: string
  initialAspect?: number
  lockInitialAspect?: boolean
  outputFormat?: 'webp' | 'jpeg'
  maxDimension?: number
  minWidthWarning?: number
  onCancel: () => void
  onApply: (file: File, canvas: HTMLCanvasElement) => void | Promise<void>
}
