import type {
  ColorAdjustments,
  EditorState,
  NormalizedPoint,
  RotationAngle,
  StickerItem,
  StrokeItem,
  TextItem,
} from './types'
import {
  buildCanvasFilter,
  getContrastTextColor,
  getOrientedDimensions,
  getWarmthOverlay,
} from './math'

function traceSmoothPath(
  ctx: CanvasRenderingContext2D,
  points: NormalizedPoint[],
  toX: (x: number) => number,
  toY: (y: number) => number,
) {
  if (points.length === 0) return
  ctx.beginPath()
  if (points.length === 1) {
    const px = toX(points[0].x)
    const py = toY(points[0].y)
    ctx.moveTo(px, py)
    ctx.lineTo(px + 0.01, py + 0.01)
    return
  }

  const p0x = toX(points[0].x)
  const p0y = toY(points[0].y)
  ctx.moveTo(p0x, p0y)

  if (points.length === 2) {
    ctx.lineTo(toX(points[1].x), toY(points[1].y))
    return
  }

  for (let i = 1; i < points.length - 1; i += 1) {
    const currX = toX(points[i].x)
    const currY = toY(points[i].y)
    const nextX = toX(points[i + 1].x)
    const nextY = toY(points[i + 1].y)
    const midX = (currX + nextX) / 2
    const midY = (currY + nextY) / 2
    ctx.quadraticCurveTo(currX, currY, midX, midY)
  }

  const last = points[points.length - 1]
  ctx.lineTo(toX(last.x), toY(last.y))
}

function getArrowGeometry(
  points: NormalizedPoint[],
  toX: (x: number) => number,
  toY: (y: number) => number,
  lineWidth: number,
): { tipX: number; tipY: number; angle: number; headLength: number } | null {
  if (points.length < 2) return null
  const tip = points[points.length - 1]
  const tipX = toX(tip.x)
  const tipY = toY(tip.y)

  // Look back along points so the arrow head angle stays stable near the tip.
  let refX = toX(points[0].x)
  let refY = toY(points[0].y)
  const minDist = Math.max(lineWidth * 2.5, 10)
  for (let i = points.length - 2; i >= 0; i -= 1) {
    const cx = toX(points[i].x)
    const cy = toY(points[i].y)
    const dist = Math.hypot(tipX - cx, tipY - cy)
    if (dist >= minDist) {
      refX = cx
      refY = cy
      break
    }
  }

  const dx = tipX - refX
  const dy = tipY - refY
  if (Math.hypot(dx, dy) < 1) return null

  return {
    tipX,
    tipY,
    angle: Math.atan2(dy, dx),
    headLength: Math.max(12, lineWidth * 3.8),
  }
}

function supportsCanvasFilter(ctx: CanvasRenderingContext2D): boolean {
  if (typeof ctx.filter !== 'string') return false
  try {
    const prev = ctx.filter
    ctx.filter = 'blur(1px)'
    const ok = ctx.filter.includes('blur')
    ctx.filter = prev
    return ok
  } catch {
    return false
  }
}

export function drawOrientedBaseImage(
  ctx: CanvasRenderingContext2D,
  img: HTMLImageElement,
  width: number,
  height: number,
  rotation: RotationAngle,
  flipX: boolean,
  colors: ColorAdjustments,
) {
  ctx.save()
  ctx.clearRect(0, 0, width, height)

  const filter = buildCanvasFilter(colors)
  if ('filter' in ctx) {
    ctx.filter = filter
  }

  ctx.translate(width / 2, height / 2)
  if (flipX) {
    ctx.scale(-1, 1)
  }
  ctx.rotate((rotation * Math.PI) / 180)

  const isSwapped = rotation === 90 || rotation === 270
  const drawW = isSwapped ? height : width
  const drawH = isSwapped ? width : height
  ctx.drawImage(img, -drawW / 2, -drawH / 2, drawW, drawH)

  if ('filter' in ctx) {
    ctx.filter = 'none'
  }
  ctx.restore()

  const warmth = getWarmthOverlay(colors.warmth)
  if (warmth) {
    ctx.save()
    ctx.globalCompositeOperation = 'soft-light'
    ctx.globalAlpha = warmth.alpha
    ctx.fillStyle = warmth.color
    ctx.fillRect(0, 0, width, height)
    ctx.restore()
  }
}

export function createBlurredCopy(
  sourceCanvas: HTMLCanvasElement,
  blurRadiusPx: number,
): HTMLCanvasElement {
  const width = sourceCanvas.width
  const height = sourceCanvas.height
  const out = document.createElement('canvas')
  out.width = Math.max(1, width)
  out.height = Math.max(1, height)
  const ctx = out.getContext('2d')
  if (!ctx) return out

  const r = Math.max(4, blurRadiusPx)
  if (supportsCanvasFilter(ctx)) {
    // Expand image slightly beyond edges so borders stay clean under blur.
    ctx.save()
    ctx.filter = `blur(${r}px)`
    const pad = Math.ceil(r * 2)
    ctx.drawImage(sourceCanvas, -pad, -pad, width + pad * 2, height + pad * 2)
    ctx.filter = 'none'
    ctx.restore()
  } else {
    // Fallback downscale-upscale blur for engines without ctx.filter.
    const scale = Math.max(0.05, 1 / Math.max(3, r * 0.45))
    const tiny = document.createElement('canvas')
    tiny.width = Math.max(1, Math.round(width * scale))
    tiny.height = Math.max(1, Math.round(height * scale))
    const tctx = tiny.getContext('2d')
    if (tctx) {
      tctx.imageSmoothingEnabled = true
      tctx.drawImage(sourceCanvas, 0, 0, tiny.width, tiny.height)
      ctx.imageSmoothingEnabled = true
      ctx.drawImage(tiny, 0, 0, width, height)
    }
  }
  return out
}

function drawNeonStroke(
  ctx: CanvasRenderingContext2D,
  stroke: StrokeItem,
  toX: (x: number) => number,
  toY: (y: number) => number,
  lineWidth: number,
) {
  const hasFilter = supportsCanvasFilter(ctx)

  ctx.save()
  ctx.lineCap = 'round'
  ctx.lineJoin = 'round'

  if (hasFilter) {
    // 1. Wide soft outer halo
    ctx.filter = `blur(${Math.max(4, lineWidth * 0.9)}px)`
    ctx.strokeStyle = stroke.color
    ctx.globalAlpha = 0.55
    ctx.lineWidth = lineWidth * 2.1
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()

    // 2. Inner soft halo
    ctx.filter = `blur(${Math.max(2, lineWidth * 0.38)}px)`
    ctx.strokeStyle = stroke.color
    ctx.globalAlpha = 0.85
    ctx.lineWidth = lineWidth * 1.25
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()

    // 3. Bright white core with gentle colored glow
    ctx.filter = 'none'
    ctx.shadowColor = stroke.color
    ctx.shadowBlur = Math.max(3, lineWidth * 0.5)
    ctx.strokeStyle = '#ffffff'
    ctx.globalAlpha = 0.98
    ctx.lineWidth = Math.max(1.5, lineWidth * 0.42)
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()
  } else {
    // Fallback without ctx.filter: use shadowBlur passes with zero opaque hard rim.
    ctx.shadowColor = stroke.color
    ctx.strokeStyle = stroke.color
    ctx.lineWidth = lineWidth * 1.5
    ctx.globalAlpha = 0.32
    ctx.shadowBlur = Math.max(8, lineWidth * 2.2)
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()

    ctx.lineWidth = lineWidth * 0.95
    ctx.globalAlpha = 0.5
    ctx.shadowBlur = Math.max(4, lineWidth * 1.1)
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()

    ctx.strokeStyle = '#ffffff'
    ctx.globalAlpha = 0.98
    ctx.shadowBlur = Math.max(3, lineWidth * 0.5)
    ctx.lineWidth = Math.max(1.5, lineWidth * 0.42)
    traceSmoothPath(ctx, stroke.points, toX, toY)
    ctx.stroke()
  }

  ctx.restore()
}

function drawBlurStroke(
  ctx: CanvasRenderingContext2D,
  stroke: StrokeItem,
  width: number,
  height: number,
  toX: (x: number) => number,
  toY: (y: number) => number,
  lineWidth: number,
  blurredPhotoCanvas: HTMLCanvasElement,
  maskCanvas: HTMLCanvasElement,
) {
  if (maskCanvas.width !== width || maskCanvas.height !== height) {
    maskCanvas.width = width
    maskCanvas.height = height
  }
  const mctx = maskCanvas.getContext('2d')
  if (!mctx) return

  mctx.clearRect(0, 0, width, height)
  mctx.save()
  mctx.lineCap = 'round'
  mctx.lineJoin = 'round'
  mctx.strokeStyle = '#ffffff'
  mctx.lineWidth = lineWidth * 1.65

  const featherPx = Math.max(4, lineWidth * 0.38)
  if (supportsCanvasFilter(mctx)) {
    mctx.filter = `blur(${featherPx}px)`
  } else {
    mctx.shadowColor = '#ffffff'
    mctx.shadowBlur = featherPx * 1.8
  }

  traceSmoothPath(mctx, stroke.points, toX, toY)
  mctx.stroke()
  mctx.filter = 'none'
  mctx.shadowBlur = 0

  mctx.globalCompositeOperation = 'source-in'
  mctx.drawImage(blurredPhotoCanvas, 0, 0, width, height)
  mctx.restore()

  ctx.save()
  ctx.globalCompositeOperation = 'source-over'
  ctx.drawImage(maskCanvas, 0, 0)
  ctx.restore()
}

export function renderStrokesLayer(
  strokes: StrokeItem[],
  width: number,
  height: number,
  baseSizePx: number,
  blurredPhotoCanvas: HTMLCanvasElement | null,
  reuseCanvas?: HTMLCanvasElement,
  coordTransform?: { toX: (x: number) => number; toY: (y: number) => number },
): HTMLCanvasElement {
  const layer = reuseCanvas ?? document.createElement('canvas')
  if (layer.width !== width || layer.height !== height) {
    layer.width = Math.max(1, width)
    layer.height = Math.max(1, height)
  }
  const ctx = layer.getContext('2d')
  if (!ctx) return layer
  ctx.clearRect(0, 0, width, height)
  if (strokes.length === 0) return layer

  const toX = coordTransform?.toX ?? ((x: number) => x * width)
  const toY = coordTransform?.toY ?? ((y: number) => y * height)

  let tempMarkerCanvas: HTMLCanvasElement | null = null
  let tempBlurMaskCanvas: HTMLCanvasElement | null = null

  for (const stroke of strokes) {
    if (stroke.points.length === 0) continue
    const lineWidth = Math.max(1.5, stroke.size * baseSizePx)

    if (stroke.tool === 'pen') {
      ctx.save()
      ctx.globalCompositeOperation = 'source-over'
      ctx.strokeStyle = stroke.color
      ctx.lineWidth = lineWidth
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      traceSmoothPath(ctx, stroke.points, toX, toY)
      ctx.stroke()
      ctx.restore()
      continue
    }

    if (stroke.tool === 'arrow') {
      ctx.save()
      ctx.globalCompositeOperation = 'source-over'
      ctx.strokeStyle = stroke.color
      ctx.lineWidth = lineWidth
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      traceSmoothPath(ctx, stroke.points, toX, toY)
      ctx.stroke()

      const arrow = getArrowGeometry(stroke.points, toX, toY, lineWidth)
      if (arrow) {
        const wingAngle = 0.49 // ~28 deg
        const x1 = arrow.tipX - arrow.headLength * Math.cos(arrow.angle - wingAngle)
        const y1 = arrow.tipY - arrow.headLength * Math.sin(arrow.angle - wingAngle)
        const x2 = arrow.tipX - arrow.headLength * Math.cos(arrow.angle + wingAngle)
        const y2 = arrow.tipY - arrow.headLength * Math.sin(arrow.angle + wingAngle)
        ctx.beginPath()
        ctx.moveTo(x1, y1)
        ctx.lineTo(arrow.tipX, arrow.tipY)
        ctx.lineTo(x2, y2)
        ctx.stroke()
      }
      ctx.restore()
      continue
    }

    if (stroke.tool === 'marker') {
      if (!tempMarkerCanvas) tempMarkerCanvas = document.createElement('canvas')
      if (tempMarkerCanvas.width !== width || tempMarkerCanvas.height !== height) {
        tempMarkerCanvas.width = width
        tempMarkerCanvas.height = height
      }
      const mctx = tempMarkerCanvas.getContext('2d')
      if (mctx) {
        mctx.clearRect(0, 0, width, height)
        mctx.strokeStyle = stroke.color
        mctx.lineWidth = lineWidth * 1.85
        mctx.lineCap = 'round'
        mctx.lineJoin = 'round'
        traceSmoothPath(mctx, stroke.points, toX, toY)
        mctx.stroke()

        ctx.save()
        ctx.globalCompositeOperation = 'source-over'
        ctx.globalAlpha = 0.38
        ctx.drawImage(tempMarkerCanvas, 0, 0)
        ctx.restore()
      }
      continue
    }

    if (stroke.tool === 'neon') {
      drawNeonStroke(ctx, stroke, toX, toY, lineWidth)
      continue
    }

    if (stroke.tool === 'blur' && blurredPhotoCanvas) {
      if (!tempBlurMaskCanvas) tempBlurMaskCanvas = document.createElement('canvas')
      drawBlurStroke(
        ctx,
        stroke,
        width,
        height,
        toX,
        toY,
        lineWidth,
        blurredPhotoCanvas,
        tempBlurMaskCanvas,
      )
      continue
    }

    if (stroke.tool === 'eraser') {
      ctx.save()
      ctx.globalCompositeOperation = 'destination-out'
      ctx.strokeStyle = 'rgba(0,0,0,1)'
      ctx.lineWidth = lineWidth * 1.4
      ctx.lineCap = 'round'
      ctx.lineJoin = 'round'
      traceSmoothPath(ctx, stroke.points, toX, toY)
      ctx.stroke()
      ctx.restore()
    }
  }

  return layer
}

function drawRoundedRectPath(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

export function renderOverlays(
  ctx: CanvasRenderingContext2D,
  stickers: StickerItem[],
  texts: TextItem[],
  baseSizePx: number,
  toX: (x: number) => number,
  toY: (y: number) => number,
  editingTextId?: string | null,
) {
  for (const sticker of stickers) {
    const sx = toX(sticker.x)
    const sy = toY(sticker.y)
    const size = Math.max(18, baseSizePx * 0.14 * sticker.scale)

    ctx.save()
    ctx.translate(sx, sy)
    ctx.rotate(sticker.rotation)
    ctx.font = `${size}px "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif`
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(sticker.emoji, 0, 0)
    ctx.restore()
  }

  for (const item of texts) {
    if (editingTextId && item.id === editingTextId) continue
    if (!item.text.trim()) continue

    const tx = toX(item.x)
    const ty = toY(item.y)
    const fontPx = Math.max(12, baseSizePx * item.fontSize * item.scale)
    const lineHeight = fontPx * 1.24
    const lines = item.text.split('\n')

    ctx.save()
    ctx.translate(tx, ty)
    ctx.rotate(item.rotation)
    ctx.font = `700 ${fontPx}px ui-sans-serif, system-ui, -apple-system, sans-serif`
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'

    const startY = -((lines.length - 1) * lineHeight) / 2

    if (item.bgStyle === 'filled') {
      const padX = fontPx * 0.42
      const padY = fontPx * 0.2
      const radius = fontPx * 0.28
      const textColor = getContrastTextColor(item.color)

      lines.forEach((line, idx) => {
        if (!line) return
        const metrics = ctx.measureText(line)
        const boxW = metrics.width + padX * 2
        const boxH = lineHeight + padY * 0.6
        const ly = startY + idx * lineHeight
        ctx.fillStyle = item.color
        drawRoundedRectPath(ctx, -boxW / 2, ly - boxH / 2, boxW, boxH, radius)
        ctx.fill()
        ctx.fillStyle = textColor
        ctx.fillText(line, 0, ly)
      })
    } else if (item.bgStyle === 'outline') {
      const strokeColor = getContrastTextColor(item.color)
      ctx.lineJoin = 'round'
      ctx.miterLimit = 2
      ctx.lineWidth = Math.max(3, fontPx * 0.18)
      ctx.strokeStyle = strokeColor
      ctx.fillStyle = item.color

      lines.forEach((line, idx) => {
        const ly = startY + idx * lineHeight
        ctx.strokeText(line, 0, ly)
        ctx.fillText(line, 0, ly)
      })
    } else {
      ctx.shadowColor = 'rgba(0, 0, 0, 0.58)'
      ctx.shadowBlur = Math.max(4, fontPx * 0.22)
      ctx.shadowOffsetY = Math.max(1, fontPx * 0.06)
      ctx.fillStyle = item.color

      lines.forEach((line, idx) => {
        const ly = startY + idx * lineHeight
        ctx.fillText(line, 0, ly)
      })
    }

    ctx.restore()
  }
}

export function renderFullScene(
  targetCanvas: HTMLCanvasElement,
  img: HTMLImageElement,
  state: EditorState,
  width: number,
  height: number,
  editingTextId?: string | null,
) {
  const safeW = Math.max(1, Math.round(width))
  const safeH = Math.max(1, Math.round(height))
  if (targetCanvas.width !== safeW || targetCanvas.height !== safeH) {
    targetCanvas.width = safeW
    targetCanvas.height = safeH
  }
  const ctx = targetCanvas.getContext('2d')
  if (!ctx) return

  drawOrientedBaseImage(ctx, img, safeW, safeH, state.rotation, state.flipX, state.colors)

  const baseSizePx = Math.min(safeW, safeH)
  const hasBlur = state.draw.strokes.some((s) => s.tool === 'blur')
  const blurredPhoto = hasBlur ? createBlurredCopy(targetCanvas, Math.max(10, baseSizePx * 0.022)) : null

  if (state.draw.strokes.length > 0) {
    const strokesLayer = renderStrokesLayer(state.draw.strokes, safeW, safeH, baseSizePx, blurredPhoto)
    ctx.drawImage(strokesLayer, 0, 0)
  }

  renderOverlays(
    ctx,
    state.draw.stickers,
    state.draw.texts,
    baseSizePx,
    (x) => x * safeW,
    (y) => y * safeH,
    editingTextId,
  )
}

export type SceneCache = {
  fullBaseCanvas: HTMLCanvasElement
  blurredFullCanvas: HTMLCanvasElement | null
  strokesCanvas: HTMLCanvasElement
  key: string
}

export function renderCroppedScene(
  targetCanvas: HTMLCanvasElement,
  img: HTMLImageElement,
  state: EditorState,
  viewportW: number,
  viewportH: number,
  options?: {
    editingTextId?: string | null
    skipOverlays?: boolean
    cache?: SceneCache
  },
): SceneCache {
  const safeW = Math.max(1, Math.round(viewportW))
  const safeH = Math.max(1, Math.round(viewportH))
  if (targetCanvas.width !== safeW || targetCanvas.height !== safeH) {
    targetCanvas.width = safeW
    targetCanvas.height = safeH
  }
  const ctx = targetCanvas.getContext('2d')

  const fullW = Math.max(1, Math.round(safeW / Math.max(0.05, state.crop.w)))
  const fullH = Math.max(1, Math.round(safeH / Math.max(0.05, state.crop.h)))
  const baseSizePx = Math.min(fullW, fullH)

  const hasBlur = state.draw.strokes.some((s) => s.tool === 'blur')
  const cacheKey = [
    img.src,
    state.rotation,
    state.flipX ? 1 : 0,
    state.colors.autoEnhance ? 1 : 0,
    state.colors.brightness,
    state.colors.contrast,
    state.colors.saturation,
    state.colors.warmth,
    safeW,
    safeH,
    state.crop.x.toFixed(5),
    state.crop.y.toFixed(5),
    state.crop.w.toFixed(5),
    state.crop.h.toFixed(5),
    hasBlur ? 1 : 0,
  ].join('|')

  const cache: SceneCache = options?.cache ?? {
    fullBaseCanvas: document.createElement('canvas'),
    blurredFullCanvas: null,
    strokesCanvas: document.createElement('canvas'),
    key: '',
  }

  // Render cropped base photo directly into fullBaseCanvas sized to viewport (crop region)
  if (cache.key !== cacheKey) {
    cache.fullBaseCanvas.width = safeW
    cache.fullBaseCanvas.height = safeH
    const bctx = cache.fullBaseCanvas.getContext('2d')
    if (bctx) {
      bctx.save()
      bctx.clearRect(0, 0, safeW, safeH)
      bctx.translate(-state.crop.x * fullW, -state.crop.y * fullH)
      drawOrientedBaseImage(bctx, img, fullW, fullH, state.rotation, state.flipX, state.colors)
      bctx.restore()
    }
    cache.blurredFullCanvas = hasBlur
      ? createBlurredCopy(cache.fullBaseCanvas, Math.max(10, baseSizePx * 0.022))
      : null
    cache.key = cacheKey
  }

  if (!ctx) return cache

  ctx.clearRect(0, 0, safeW, safeH)
  ctx.drawImage(cache.fullBaseCanvas, 0, 0)

  const toX = (x: number) => ((x - state.crop.x) / Math.max(1e-4, state.crop.w)) * safeW
  const toY = (y: number) => ((y - state.crop.y) / Math.max(1e-4, state.crop.h)) * safeH

  if (state.draw.strokes.length > 0) {
    renderStrokesLayer(
      state.draw.strokes,
      safeW,
      safeH,
      baseSizePx,
      cache.blurredFullCanvas,
      cache.strokesCanvas,
      { toX, toY },
    )
    ctx.drawImage(cache.strokesCanvas, 0, 0)
  }

  if (!options?.skipOverlays) {
    renderOverlays(
      ctx,
      state.draw.stickers,
      state.draw.texts,
      baseSizePx,
      toX,
      toY,
      options?.editingTextId,
    )
  }

  return cache
}

export async function exportEditedPhoto(
  img: HTMLImageElement,
  state: EditorState,
  opts?: {
    outputFormat?: 'webp' | 'jpeg'
    maxDimension?: number
    quality?: number
  },
): Promise<{ file: File; canvas: HTMLCanvasElement }> {
  const oriented = getOrientedDimensions(img.naturalWidth, img.naturalHeight, state.rotation)
  let outW = Math.max(1, Math.round(oriented.width * state.crop.w))
  let outH = Math.max(1, Math.round(oriented.height * state.crop.h))

  const maxDimension = opts?.maxDimension ?? 2400
  const longest = Math.max(outW, outH)
  if (longest > maxDimension) {
    const scale = maxDimension / longest
    outW = Math.max(1, Math.round(outW * scale))
    outH = Math.max(1, Math.round(outH * scale))
  }

  const canvas = document.createElement('canvas')
  renderCroppedScene(canvas, img, state, outW, outH, { skipOverlays: false })

  const preferredMime = opts?.outputFormat === 'webp' ? 'image/webp' : 'image/jpeg'
  const quality = opts?.quality ?? 0.92

  const blob = await new Promise<Blob | null>((resolve) => {
    canvas.toBlob(resolve, preferredMime, quality)
  })
  if (!blob) {
    throw new Error('Не вдалося експортувати зображення')
  }

  const actualMime = blob.type || preferredMime
  const ext = actualMime === 'image/webp' ? 'webp' : actualMime === 'image/png' ? 'png' : 'jpg'
  const file = new File([blob], `photo.${ext}`, { type: actualMime })
  return { file, canvas }
}
