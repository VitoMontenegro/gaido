import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  cropViewportToFull,
  fullToCropViewport,
  getContrastTextColor,
  getOrientedDimensions,
} from './math'
import { renderCroppedScene, type SceneCache } from './canvasRenderer'
import type {
  BrushTool,
  DrawTab,
  EditorState,
  NormalizedPoint,
  StickerItem,
  StrokeItem,
  TextItem,
} from './types'

type DrawStageProps = {
  img: HTMLImageElement
  state: EditorState
  activeTab: DrawTab
  activeTool: BrushTool
  activeColor: string
  brushSize: number
  selectedOverlayId: string | null
  editingTextId: string | null
  onSelectOverlay: (id: string | null) => void
  onEditingTextChange: (id: string | null) => void
  onCommitStroke: (stroke: StrokeItem) => void
  onUpdateSticker: (id: string, patch: Partial<StickerItem>, commit?: boolean) => void
  onDeleteSticker: (id: string) => void
  onUpdateText: (id: string, patch: Partial<TextItem>, commit?: boolean) => void
  onDeleteText: (id: string) => void
}

type OverlayDrag = {
  kind: 'move' | 'transform'
  overlayType: 'sticker' | 'text'
  id: string
  pointerId: number
  startX: number
  startY: number
  centerPxX: number
  centerPxY: number
  originX: number
  originY: number
  originScale: number
  originRotation: number
  startDist: number
  startAngle: number
}

function makeStrokeId(): string {
  return `st_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
}

export function DrawStage({
  img,
  state,
  activeTab,
  activeTool,
  activeColor,
  brushSize,
  selectedOverlayId,
  editingTextId,
  onSelectOverlay,
  onEditingTextChange,
  onCommitStroke,
  onUpdateSticker,
  onDeleteSticker,
  onUpdateText,
  onDeleteText,
}: DrawStageProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const cacheRef = useRef<SceneCache | undefined>(undefined)
  const drawingStrokeRef = useRef<StrokeItem | null>(null)
  const activePointerRef = useRef<number | null>(null)
  const overlayDragRef = useRef<OverlayDrag | null>(null)
  const lastTapRef = useRef<{ id: string; time: number } | null>(null)
  const [boxSize, setBoxSize] = useState<{ w: number; h: number }>({ w: 0, h: 0 })
  const [previewTick, setPreviewTick] = useState(0)

  const oriented = getOrientedDimensions(img.naturalWidth, img.naturalHeight, state.rotation)
  const croppedAspect = (oriented.width * state.crop.w) / Math.max(1e-4, oriented.height * state.crop.h)

  const updateBoxSize = useCallback(() => {
    const el = containerRef.current
    if (!el) return
    const rect = el.getBoundingClientRect()
    const maxW = Math.max(40, rect.width)
    const maxH = Math.max(40, rect.height)
    let w = maxW
    let h = w / croppedAspect
    if (h > maxH) {
      h = maxH
      w = h * croppedAspect
    }
    setBoxSize({ w: Math.round(w), h: Math.round(h) })
  }, [croppedAspect])

  useEffect(() => {
    updateBoxSize()
    const el = containerRef.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => updateBoxSize())
    observer.observe(el)
    return () => observer.disconnect()
  }, [updateBoxSize])

  const renderState = useMemo(() => {
    const live = drawingStrokeRef.current
    if (!live) return state
    return {
      ...state,
      draw: {
        ...state.draw,
        strokes: [...state.draw.strokes, live],
      },
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [state, previewTick])

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas || boxSize.w <= 0 || boxSize.h <= 0) return
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    cacheRef.current = renderCroppedScene(
      canvas,
      img,
      renderState,
      boxSize.w * dpr,
      boxSize.h * dpr,
      {
        editingTextId,
        skipOverlays: true,
        cache: cacheRef.current,
      },
    )
  }, [img, renderState, boxSize, editingTextId])

  const fullBasePx = useMemo(() => {
    if (boxSize.w <= 0 || boxSize.h <= 0) return 400
    const fullW = boxSize.w / Math.max(0.05, state.crop.w)
    const fullH = boxSize.h / Math.max(0.05, state.crop.h)
    return Math.min(fullW, fullH)
  }, [boxSize, state.crop])

  const toViewportPoint = (clientX: number, clientY: number): NormalizedPoint | null => {
    const canvas = canvasRef.current
    if (!canvas) return null
    const rect = canvas.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return null
    return {
      x: (clientX - rect.left) / rect.width,
      y: (clientY - rect.top) / rect.height,
    }
  }

  const handleCanvasPointerDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (editingTextId) {
      onEditingTextChange(null)
    }
    if (activeTab !== 'brush') {
      onSelectOverlay(null)
      return
    }
    onSelectOverlay(null)
    const vp = toViewportPoint(e.clientX, e.clientY)
    if (!vp) return
    const fullPt = cropViewportToFull(vp, state.crop)
    e.currentTarget.setPointerCapture(e.pointerId)
    activePointerRef.current = e.pointerId
    drawingStrokeRef.current = {
      id: makeStrokeId(),
      tool: activeTool,
      color: activeColor,
      size: brushSize,
      points: [fullPt],
    }
    setPreviewTick((t) => t + 1)
  }

  const handleCanvasPointerMove = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (activePointerRef.current !== e.pointerId || !drawingStrokeRef.current) return
    const vp = toViewportPoint(e.clientX, e.clientY)
    if (!vp) return
    const fullPt = cropViewportToFull(vp, state.crop)
    const pts = drawingStrokeRef.current.points
    const prev = pts[pts.length - 1]
    if (prev && Math.hypot(fullPt.x - prev.x, fullPt.y - prev.y) < 0.0015) return
    pts.push(fullPt)
    setPreviewTick((t) => t + 1)
  }

  const finishStroke = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (activePointerRef.current !== e.pointerId || !drawingStrokeRef.current) return
    const stroke = drawingStrokeRef.current
    drawingStrokeRef.current = null
    activePointerRef.current = null
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      e.currentTarget.releasePointerCapture(e.pointerId)
    }
    setPreviewTick((t) => t + 1)
    onCommitStroke({ ...stroke, points: [...stroke.points] })
  }

  const startOverlayDrag = (
    e: React.PointerEvent<HTMLElement>,
    kind: 'move' | 'transform',
    overlayType: 'sticker' | 'text',
    item: StickerItem | TextItem,
  ) => {
    e.stopPropagation()
    const canvas = canvasRef.current
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    const vp = fullToCropViewport({ x: item.x, y: item.y }, state.crop)
    const centerPxX = rect.left + vp.x * rect.width
    const centerPxY = rect.top + vp.y * rect.height
    const dist = Math.max(12, Math.hypot(e.clientX - centerPxX, e.clientY - centerPxY))
    const angle = Math.atan2(e.clientY - centerPxY, e.clientX - centerPxX)

    onSelectOverlay(item.id)

    if (kind === 'move' && overlayType === 'text') {
      const now = Date.now()
      if (lastTapRef.current && lastTapRef.current.id === item.id && now - lastTapRef.current.time < 320) {
        lastTapRef.current = null
        onEditingTextChange(item.id)
        return
      }
      lastTapRef.current = { id: item.id, time: now }
    }

    e.currentTarget.setPointerCapture(e.pointerId)
    overlayDragRef.current = {
      kind,
      overlayType,
      id: item.id,
      pointerId: e.pointerId,
      startX: e.clientX,
      startY: e.clientY,
      centerPxX,
      centerPxY,
      originX: item.x,
      originY: item.y,
      originScale: item.scale,
      originRotation: item.rotation,
      startDist: dist,
      startAngle: angle,
    }
  }

  const moveOverlayDrag = (e: React.PointerEvent<HTMLElement>) => {
    const drag = overlayDragRef.current
    if (!drag || drag.pointerId !== e.pointerId || boxSize.w <= 0 || boxSize.h <= 0) return
    e.stopPropagation()

    if (drag.kind === 'move') {
      const dxFull = ((e.clientX - drag.startX) / boxSize.w) * state.crop.w
      const dyFull = ((e.clientY - drag.startY) / boxSize.h) * state.crop.h
      const patch = { x: drag.originX + dxFull, y: drag.originY + dyFull }
      if (drag.overlayType === 'sticker') onUpdateSticker(drag.id, patch, false)
      else onUpdateText(drag.id, patch, false)
    } else {
      const dist = Math.max(12, Math.hypot(e.clientX - drag.centerPxX, e.clientY - drag.centerPxY))
      const angle = Math.atan2(e.clientY - drag.centerPxY, e.clientX - drag.centerPxX)
      const nextScale = Math.max(0.35, Math.min(4.5, drag.originScale * (dist / drag.startDist)))
      const nextRotation = drag.originRotation + (angle - drag.startAngle)
      const patch = { scale: nextScale, rotation: nextRotation }
      if (drag.overlayType === 'sticker') onUpdateSticker(drag.id, patch, false)
      else onUpdateText(drag.id, patch, false)
    }
  }

  const endOverlayDrag = (e: React.PointerEvent<HTMLElement>) => {
    const drag = overlayDragRef.current
    if (!drag || drag.pointerId !== e.pointerId) return
    overlayDragRef.current = null
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      e.currentTarget.releasePointerCapture(e.pointerId)
    }
    if (drag.overlayType === 'sticker') {
      const item = state.draw.stickers.find((s) => s.id === drag.id)
      if (item) onUpdateSticker(drag.id, { x: item.x, y: item.y, scale: item.scale, rotation: item.rotation }, true)
    } else {
      const item = state.draw.texts.find((t) => t.id === drag.id)
      if (item) onUpdateText(drag.id, { x: item.x, y: item.y, scale: item.scale, rotation: item.rotation }, true)
    }
  }

  return (
    <div
      ref={containerRef}
      className="relative flex min-h-0 flex-1 items-center justify-center overflow-hidden px-3 py-3 sm:px-6 sm:py-5"
    >
      <div
        className="relative touch-none select-none overflow-hidden rounded-[2px]"
        style={{ width: boxSize.w || undefined, height: boxSize.h || undefined }}
      >
        <canvas
          ref={canvasRef}
          onPointerDown={handleCanvasPointerDown}
          onPointerMove={handleCanvasPointerMove}
          onPointerUp={finishStroke}
          onPointerCancel={finishStroke}
          className={`block h-full w-full touch-none ${activeTab === 'brush' ? 'cursor-crosshair' : 'cursor-default'}`}
          style={{ width: boxSize.w || undefined, height: boxSize.h || undefined }}
        />

        {/* Interactive Stickers */}
        {state.draw.stickers.map((sticker) => {
          const vp = fullToCropViewport({ x: sticker.x, y: sticker.y }, state.crop)
          const sizePx = Math.max(18, fullBasePx * 0.14 * sticker.scale)
          const selected = selectedOverlayId === sticker.id
          return (
            <div
              key={sticker.id}
              onPointerDown={(e) => startOverlayDrag(e, 'move', 'sticker', sticker)}
              onPointerMove={moveOverlayDrag}
              onPointerUp={endOverlayDrag}
              onPointerCancel={endOverlayDrag}
              className={`absolute touch-none select-none ${
                activeTab === 'brush' ? 'pointer-events-none' : 'cursor-move'
              }`}
              style={{
                left: `${vp.x * 100}%`,
                top: `${vp.y * 100}%`,
                transform: `translate(-50%, -50%) rotate(${sticker.rotation}rad)`,
              }}
            >
              <div
                className={`relative flex items-center justify-center rounded-xl px-1.5 py-0.5 leading-none ${
                  selected && activeTab !== 'brush' ? 'ring-2 ring-white/85 ring-offset-1 ring-offset-transparent' : ''
                }`}
                style={{ fontSize: `${sizePx}px` }}
              >
                <span>{sticker.emoji}</span>
                {selected && activeTab !== 'brush' && (
                  <>
                    <button
                      type="button"
                      aria-label="Видалити стікер"
                      onPointerDown={(e) => e.stopPropagation()}
                      onClick={(e) => {
                        e.stopPropagation()
                        onDeleteSticker(sticker.id)
                      }}
                      className="pointer-events-auto absolute -right-3 -top-3 flex h-6 w-6 items-center justify-center rounded-full bg-red-500 text-xs font-bold text-white shadow-md hover:bg-red-600"
                    >
                      ✕
                    </button>
                    <div
                      role="presentation"
                      title="Масштаб та поворот"
                      onPointerDown={(e) => startOverlayDrag(e, 'transform', 'sticker', sticker)}
                      onPointerMove={moveOverlayDrag}
                      onPointerUp={endOverlayDrag}
                      onPointerCancel={endOverlayDrag}
                      className="pointer-events-auto absolute -bottom-3 -right-3 flex h-6 w-6 cursor-nwse-resize items-center justify-center rounded-full border-2 border-[#3390ec] bg-white text-[10px] text-[#3390ec] shadow-md"
                    >
                      ↻
                    </div>
                  </>
                )}
              </div>
            </div>
          )
        })}

        {/* Interactive Text items */}
        {state.draw.texts.map((item) => {
          const vp = fullToCropViewport({ x: item.x, y: item.y }, state.crop)
          const fontPx = Math.max(12, fullBasePx * item.fontSize * item.scale)
          const selected = selectedOverlayId === item.id
          const editing = editingTextId === item.id
          const contrast = getContrastTextColor(item.color)

          const textStyle: React.CSSProperties =
            item.bgStyle === 'filled'
              ? {
                  backgroundColor: item.color,
                  color: contrast,
                  padding: `${fontPx * 0.14}px ${fontPx * 0.36}px`,
                  borderRadius: `${fontPx * 0.28}px`,
                }
              : item.bgStyle === 'outline'
                ? {
                    color: item.color,
                    WebkitTextStroke: `${Math.max(1, fontPx * 0.08)}px ${contrast}`,
                    paintOrder: 'stroke fill',
                  }
                : {
                    color: item.color,
                    textShadow: `0 ${Math.max(1, fontPx * 0.06)}px ${Math.max(4, fontPx * 0.2)}px rgba(0,0,0,0.65)`,
                  }

          return (
            <div
              key={item.id}
              onPointerDown={(e) => {
                if (editing) return
                startOverlayDrag(e, 'move', 'text', item)
              }}
              onPointerMove={moveOverlayDrag}
              onPointerUp={endOverlayDrag}
              onPointerCancel={endOverlayDrag}
              onDoubleClick={(e) => {
                e.stopPropagation()
                if (activeTab !== 'brush') onEditingTextChange(item.id)
              }}
              className={`absolute touch-none select-none ${
                activeTab === 'brush' && !editing ? 'pointer-events-none' : 'cursor-move'
              }`}
              style={{
                left: `${vp.x * 100}%`,
                top: `${vp.y * 100}%`,
                transform: `translate(-50%, -50%) rotate(${item.rotation}rad)`,
                maxWidth: '90%',
              }}
            >
              <div
                className={`relative rounded-xl ${
                  selected && activeTab !== 'brush' && !editing
                    ? 'ring-2 ring-white/85 ring-offset-2 ring-offset-transparent'
                    : ''
                }`}
              >
                {editing ? (
                  <textarea
                    autoFocus
                    value={item.text}
                    rows={Math.max(1, item.text.split('\n').length)}
                    cols={Math.max(4, ...item.text.split('\n').map((l) => l.length + 1))}
                    onChange={(e) => onUpdateText(item.id, { text: e.target.value }, false)}
                    onBlur={() => {
                      if (!item.text.trim()) {
                        onDeleteText(item.id)
                      } else {
                        onUpdateText(item.id, { text: item.text }, true)
                      }
                      onEditingTextChange(null)
                    }}
                    onKeyDown={(e) => {
                      if (e.key === 'Escape') {
                        e.stopPropagation()
                        onEditingTextChange(null)
                      }
                    }}
                    className="w-auto max-w-full resize-none border-none bg-black/25 text-center font-bold leading-[1.24] outline-none ring-2 ring-[#3390ec]"
                    style={{
                      fontSize: `${fontPx}px`,
                      ...textStyle,
                    }}
                  />
                ) : (
                  <div
                    className="whitespace-pre-wrap break-words text-center font-bold leading-[1.24]"
                    style={{
                      fontSize: `${fontPx}px`,
                      ...textStyle,
                    }}
                  >
                    {item.text}
                  </div>
                )}

                {selected && activeTab !== 'brush' && !editing && (
                  <>
                    <button
                      type="button"
                      aria-label="Видалити текст"
                      onPointerDown={(e) => e.stopPropagation()}
                      onClick={(e) => {
                        e.stopPropagation()
                        onDeleteText(item.id)
                      }}
                      className="pointer-events-auto absolute -right-3 -top-3 flex h-6 w-6 items-center justify-center rounded-full bg-red-500 text-xs font-bold text-white shadow-md hover:bg-red-600"
                    >
                      ✕
                    </button>
                    <div
                      role="presentation"
                      title="Масштаб та поворот"
                      onPointerDown={(e) => startOverlayDrag(e, 'transform', 'text', item)}
                      onPointerMove={moveOverlayDrag}
                      onPointerUp={endOverlayDrag}
                      onPointerCancel={endOverlayDrag}
                      className="pointer-events-auto absolute -bottom-3 -right-3 flex h-6 w-6 cursor-nwse-resize items-center justify-center rounded-full border-2 border-[#3390ec] bg-white text-[10px] text-[#3390ec] shadow-md"
                    >
                      ↻
                    </div>
                  </>
                )}
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
