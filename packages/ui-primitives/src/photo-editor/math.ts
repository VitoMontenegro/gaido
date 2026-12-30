import type {
  AspectPreset,
  AspectPresetId,
  ColorAdjustments,
  CropHandle,
  DrawLayerState,
  EditorState,
  NormalizedPoint,
  NormalizedRect,
  RotationAngle,
} from './types'

export const MIN_CROP_SIZE = 0.08

export const COLOR_PRESETS = [
  '#ef4444',
  '#f97316',
  '#facc15',
  '#22c55e',
  '#5eead4',
  '#3b82f6',
  '#a855f7',
  '#ffffff',
] as const

export const ASPECT_PRESETS: readonly AspectPreset[] = [
  { id: 'original', label: 'Оригінал', ratio: null },
  { id: 'square', label: 'Квадрат', ratio: 1 },
  { id: '2x3', label: '2×3', ratio: 2 / 3 },
  { id: '3x5', label: '3×5', ratio: 3 / 5 },
  { id: '3x4', label: '3×4', ratio: 3 / 4 },
  { id: '4x5', label: '4×5', ratio: 4 / 5 },
  { id: '5x7', label: '5×7', ratio: 5 / 7 },
  { id: '9x16', label: '9×16', ratio: 9 / 16 },
  { id: '16x9', label: '16×9', ratio: 16 / 9 },
] as const

export const FULL_CROP_RECT: NormalizedRect = { x: 0, y: 0, w: 1, h: 1 }

export const DEFAULT_COLOR_ADJUSTMENTS: ColorAdjustments = {
  autoEnhance: false,
  brightness: 0,
  contrast: 0,
  saturation: 0,
  warmth: 0,
}

export const EMPTY_DRAW_STATE: DrawLayerState = {
  strokes: [],
  stickers: [],
  texts: [],
}

const EPS = 1e-4

export function clamp(value: number, min: number, max: number): number {
  if (Number.isNaN(value)) return min
  if (value < min) return min
  if (value > max) return max
  return value
}

export function getOrientedDimensions(
  naturalWidth: number,
  naturalHeight: number,
  rotation: RotationAngle,
): { width: number; height: number } {
  const safeW = Math.max(1, naturalWidth)
  const safeH = Math.max(1, naturalHeight)
  if (rotation === 90 || rotation === 270) {
    return { width: safeH, height: safeW }
  }
  return { width: safeW, height: safeH }
}

export function rotateAngleCCW(rotation: RotationAngle): RotationAngle {
  return ((rotation + 270) % 360) as RotationAngle
}

export function findClosestAspectPresetId(aspect: number | undefined): AspectPresetId {
  if (!aspect || !Number.isFinite(aspect) || aspect <= 0) return 'original'
  let bestId: AspectPresetId = 'original'
  let bestDiff = 0.04
  for (const preset of ASPECT_PRESETS) {
    if (preset.ratio === null) continue
    const diff = Math.abs(preset.ratio - aspect)
    if (diff < bestDiff) {
      bestDiff = diff
      bestId = preset.id
    }
  }
  return bestId
}

export function getAspectRatioValue(
  presetId: AspectPresetId,
  orientedWidth: number,
  orientedHeight: number,
): number | null {
  if (presetId === 'original') return null
  const preset = ASPECT_PRESETS.find((item) => item.id === presetId)
  if (!preset || preset.ratio === null) return null
  if (orientedWidth <= 0 || orientedHeight <= 0) return preset.ratio
  return preset.ratio
}

export function fitCropToAspect(
  currentCrop: NormalizedRect,
  targetAspect: number,
  orientedWidth: number,
  orientedHeight: number,
): NormalizedRect {
  const safeW = Math.max(1, orientedWidth)
  const safeH = Math.max(1, orientedHeight)
  const safeAspect = targetAspect > 0 ? targetAspect : safeW / safeH
  // Convert pixel aspect ratio to normalized rectangle ratio (wNorm / hNorm).
  const normRatio = (safeAspect * safeH) / safeW

  const cx = currentCrop.x + currentCrop.w / 2
  const cy = currentCrop.y + currentCrop.h / 2

  let w = 1
  let h = 1 / normRatio
  if (h > 1) {
    h = 1
    w = normRatio
  }

  // Keep minimum size respected if possible.
  if (w < MIN_CROP_SIZE) {
    w = MIN_CROP_SIZE
    h = Math.min(1, w / normRatio)
  }
  if (h < MIN_CROP_SIZE) {
    h = MIN_CROP_SIZE
    w = Math.min(1, h * normRatio)
  }

  const x = clamp(cx - w / 2, 0, 1 - w)
  const y = clamp(cy - h / 2, 0, 1 - h)
  return { x, y, w, h }
}

export function resizeCropRect(
  startCrop: NormalizedRect,
  handle: CropHandle,
  dxNorm: number,
  dyNorm: number,
  lockedAspect: number | null,
  orientedWidth: number,
  orientedHeight: number,
): NormalizedRect {
  if (handle === 'move') {
    const x = clamp(startCrop.x + dxNorm, 0, 1 - startCrop.w)
    const y = clamp(startCrop.y + dyNorm, 0, 1 - startCrop.h)
    return { x, y, w: startCrop.w, h: startCrop.h }
  }

  const left0 = startCrop.x
  const top0 = startCrop.y
  const right0 = startCrop.x + startCrop.w
  const bottom0 = startCrop.y + startCrop.h

  if (!lockedAspect || lockedAspect <= 0) {
    let left = left0
    let right = right0
    let top = top0
    let bottom = bottom0

    if (handle.includes('w')) {
      left = clamp(left0 + dxNorm, 0, right0 - MIN_CROP_SIZE)
    }
    if (handle.includes('e')) {
      right = clamp(right0 + dxNorm, left0 + MIN_CROP_SIZE, 1)
    }
    if (handle.includes('n')) {
      top = clamp(top0 + dyNorm, 0, bottom0 - MIN_CROP_SIZE)
    }
    if (handle.includes('s')) {
      bottom = clamp(bottom0 + dyNorm, top0 + MIN_CROP_SIZE, 1)
    }

    return {
      x: left,
      y: top,
      w: Math.max(MIN_CROP_SIZE, right - left),
      h: Math.max(MIN_CROP_SIZE, bottom - top),
    }
  }

  const safeW = Math.max(1, orientedWidth)
  const safeH = Math.max(1, orientedHeight)
  // w / h === normRatio
  const normRatio = (lockedAspect * safeH) / safeW

  const minW = Math.max(MIN_CROP_SIZE, MIN_CROP_SIZE * normRatio)
  const minH = minW / normRatio

  const cx = (left0 + right0) / 2
  const cy = (top0 + bottom0) / 2

  const clampByAnchor = (wWanted: number, anchorX: number, dirX: -1 | 0 | 1, anchorY: number, dirY: -1 | 0 | 1): NormalizedRect => {
    const maxWByX = dirX === 1 ? 1 - anchorX : dirX === -1 ? anchorX : 2 * Math.min(anchorX, 1 - anchorX)
    const maxHByY = dirY === 1 ? 1 - anchorY : dirY === -1 ? anchorY : 2 * Math.min(anchorY, 1 - anchorY)
    const maxW = Math.min(1, maxWByX, maxHByY * normRatio)
    const safeMinW = Math.min(minW, maxW)
    const w = clamp(wWanted, safeMinW, maxW)
    const h = w / normRatio

    const x = dirX === 1 ? anchorX : dirX === -1 ? anchorX - w : anchorX - w / 2
    const y = dirY === 1 ? anchorY : dirY === -1 ? anchorY - h : anchorY - h / 2
    return {
      x: clamp(x, 0, Math.max(0, 1 - w)),
      y: clamp(y, 0, Math.max(0, 1 - h)),
      w,
      h,
    }
  }

  switch (handle) {
    case 'nw': {
      const wFromX = right0 - (left0 + dxNorm)
      const wFromY = (bottom0 - (top0 + dyNorm)) * normRatio
      const wWanted = Math.abs(dxNorm) >= Math.abs(dyNorm * normRatio) ? wFromX : wFromY
      return clampByAnchor(wWanted, right0, -1, bottom0, -1)
    }
    case 'ne': {
      const wFromX = right0 + dxNorm - left0
      const wFromY = (bottom0 - (top0 + dyNorm)) * normRatio
      const wWanted = Math.abs(dxNorm) >= Math.abs(dyNorm * normRatio) ? wFromX : wFromY
      return clampByAnchor(wWanted, left0, 1, bottom0, -1)
    }
    case 'sw': {
      const wFromX = right0 - (left0 + dxNorm)
      const wFromY = (bottom0 + dyNorm - top0) * normRatio
      const wWanted = Math.abs(dxNorm) >= Math.abs(dyNorm * normRatio) ? wFromX : wFromY
      return clampByAnchor(wWanted, right0, -1, top0, 1)
    }
    case 'se': {
      const wFromX = right0 + dxNorm - left0
      const wFromY = (bottom0 + dyNorm - top0) * normRatio
      const wWanted = Math.abs(dxNorm) >= Math.abs(dyNorm * normRatio) ? wFromX : wFromY
      return clampByAnchor(wWanted, left0, 1, top0, 1)
    }
    case 'n': {
      const hWanted = Math.max(minH, bottom0 - (top0 + dyNorm))
      return clampByAnchor(hWanted * normRatio, cx, 0, bottom0, -1)
    }
    case 's': {
      const hWanted = Math.max(minH, bottom0 + dyNorm - top0)
      return clampByAnchor(hWanted * normRatio, cx, 0, top0, 1)
    }
    case 'w': {
      const wWanted = Math.max(minW, right0 - (left0 + dxNorm))
      return clampByAnchor(wWanted, right0, -1, cy, 0)
    }
    case 'e': {
      const wWanted = Math.max(minW, right0 + dxNorm - left0)
      return clampByAnchor(wWanted, left0, 1, cy, 0)
    }
  }
}

export function rotatePointCCW(point: NormalizedPoint): NormalizedPoint {
  return { x: point.y, y: 1 - point.x }
}

export function flipPointX(point: NormalizedPoint): NormalizedPoint {
  return { x: 1 - point.x, y: point.y }
}

export function rotateRectCCW(rect: NormalizedRect): NormalizedRect {
  return {
    x: rect.y,
    y: 1 - rect.x - rect.w,
    w: rect.h,
    h: rect.w,
  }
}

export function flipRectX(rect: NormalizedRect): NormalizedRect {
  return {
    x: 1 - rect.x - rect.w,
    y: rect.y,
    w: rect.w,
    h: rect.h,
  }
}

export function rotateDrawLayerCCW(draw: DrawLayerState): DrawLayerState {
  return {
    strokes: draw.strokes.map((stroke) => ({
      ...stroke,
      points: stroke.points.map(rotatePointCCW),
    })),
    stickers: draw.stickers.map((sticker) => {
      const p = rotatePointCCW({ x: sticker.x, y: sticker.y })
      return {
        ...sticker,
        x: p.x,
        y: p.y,
        rotation: sticker.rotation - Math.PI / 2,
      }
    }),
    texts: draw.texts.map((item) => {
      const p = rotatePointCCW({ x: item.x, y: item.y })
      return {
        ...item,
        x: p.x,
        y: p.y,
        rotation: item.rotation - Math.PI / 2,
      }
    }),
  }
}

export function flipDrawLayerX(draw: DrawLayerState): DrawLayerState {
  return {
    strokes: draw.strokes.map((stroke) => ({
      ...stroke,
      points: stroke.points.map(flipPointX),
    })),
    stickers: draw.stickers.map((sticker) => {
      const p = flipPointX({ x: sticker.x, y: sticker.y })
      return {
        ...sticker,
        x: p.x,
        y: p.y,
        rotation: -sticker.rotation,
      }
    }),
    texts: draw.texts.map((item) => {
      const p = flipPointX({ x: item.x, y: item.y })
      return {
        ...item,
        x: p.x,
        y: p.y,
        rotation: -item.rotation,
      }
    }),
  }
}

export function cropViewportToFull(point: NormalizedPoint, crop: NormalizedRect): NormalizedPoint {
  return {
    x: crop.x + point.x * crop.w,
    y: crop.y + point.y * crop.h,
  }
}

export function fullToCropViewport(point: NormalizedPoint, crop: NormalizedRect): NormalizedPoint {
  const safeW = crop.w > EPS ? crop.w : 1
  const safeH = crop.h > EPS ? crop.h : 1
  return {
    x: (point.x - crop.x) / safeW,
    y: (point.y - crop.y) / safeH,
  }
}

export function buildCanvasFilter(colors: ColorAdjustments): string {
  const bBase = colors.autoEnhance ? 6 : 0
  const cBase = colors.autoEnhance ? 14 : 0
  const sBase = colors.autoEnhance ? 16 : 0

  const brightness = clamp(100 + (colors.brightness + bBase) * 0.65, 20, 200)
  const contrast = clamp(100 + (colors.contrast + cBase) * 0.75, 20, 220)
  const saturate = clamp(100 + (colors.saturation + sBase) * 0.9, 0, 240)

  const parts: string[] = []
  if (Math.abs(brightness - 100) > 0.1) parts.push(`brightness(${brightness.toFixed(1)}%)`)
  if (Math.abs(contrast - 100) > 0.1) parts.push(`contrast(${contrast.toFixed(1)}%)`)
  if (Math.abs(saturate - 100) > 0.1) parts.push(`saturate(${saturate.toFixed(1)}%)`)
  return parts.length > 0 ? parts.join(' ') : 'none'
}

export function getWarmthOverlay(warmth: number): { color: string; alpha: number } | null {
  const clamped = clamp(warmth, -100, 100)
  if (Math.abs(clamped) < 0.5) return null
  const alpha = (Math.abs(clamped) / 100) * 0.24
  return {
    color: clamped > 0 ? '#ff9e3d' : '#3d8cff',
    alpha: Number(alpha.toFixed(4)),
  }
}

export function hasColorChanges(colors: ColorAdjustments): boolean {
  return (
    colors.autoEnhance ||
    Math.abs(colors.brightness) > 0 ||
    Math.abs(colors.contrast) > 0 ||
    Math.abs(colors.saturation) > 0 ||
    Math.abs(colors.warmth) > 0
  )
}

export function hasCropChanges(crop: NormalizedRect, reference: NormalizedRect = FULL_CROP_RECT): boolean {
  return (
    Math.abs(crop.x - reference.x) > EPS ||
    Math.abs(crop.y - reference.y) > EPS ||
    Math.abs(crop.w - reference.w) > EPS ||
    Math.abs(crop.h - reference.h) > EPS
  )
}

export function hasDrawChanges(draw: DrawLayerState): boolean {
  return draw.strokes.length > 0 || draw.stickers.length > 0 || draw.texts.length > 0
}

export function hasAnyChanges(state: EditorState, initialCrop: NormalizedRect = FULL_CROP_RECT): boolean {
  return (
    state.rotation !== 0 ||
    state.flipX ||
    hasCropChanges(state.crop, initialCrop) ||
    hasColorChanges(state.colors) ||
    hasDrawChanges(state.draw)
  )
}

export function getContrastTextColor(hexColor: string): '#000000' | '#ffffff' {
  const clean = hexColor.replace('#', '')
  if (clean.length !== 6 && clean.length !== 3) return '#000000'
  const full = clean.length === 3 ? clean.split('').map((c) => c + c).join('') : clean
  const r = Number.parseInt(full.slice(0, 2), 16)
  const g = Number.parseInt(full.slice(2, 4), 16)
  const b = Number.parseInt(full.slice(4, 6), 16)
  const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255
  return luminance > 0.62 ? '#000000' : '#ffffff'
}
