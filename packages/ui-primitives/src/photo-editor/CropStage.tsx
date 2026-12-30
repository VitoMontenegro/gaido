import { useCallback, useEffect, useRef, useState } from 'react'
import { getAspectRatioValue, getOrientedDimensions, resizeCropRect } from './math'
import { renderFullScene } from './canvasRenderer'
import type { CropHandle, EditorState, NormalizedRect } from './types'

type CropStageProps = {
  img: HTMLImageElement
  state: EditorState
  zoom?: number
  lockInitialAspect?: number | null
  onCropChange: (nextCrop: NormalizedRect) => void
}

type DragSession = {
  handle: CropHandle
  startX: number
  startY: number
  startCrop: NormalizedRect
  pointerId: number
}

const HANDLES: { id: CropHandle; className: string }[] = [
  { id: 'nw', className: '-left-2 -top-2 h-6 w-6 cursor-nwse-resize' },
  { id: 'ne', className: '-right-2 -top-2 h-6 w-6 cursor-nesw-resize' },
  { id: 'sw', className: '-bottom-2 -left-2 h-6 w-6 cursor-nesw-resize' },
  { id: 'se', className: '-bottom-2 -right-2 h-6 w-6 cursor-nwse-resize' },
  { id: 'n', className: '-top-2 left-4 right-4 h-4 cursor-ns-resize' },
  { id: 's', className: '-bottom-2 left-4 right-4 h-4 cursor-ns-resize' },
  { id: 'w', className: '-left-2 bottom-4 top-4 w-4 cursor-ew-resize' },
  { id: 'e', className: '-right-2 bottom-4 top-4 w-4 cursor-ew-resize' },
]

export function CropStage({
  img,
  state,
  zoom,
  lockInitialAspect,
  onCropChange,
}: CropStageProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const dragRef = useRef<DragSession | null>(null)
  const [boxSize, setBoxSize] = useState<{ w: number; h: number }>({ w: 0, h: 0 })
  const [dragging, setDragging] = useState(false)

  const oriented = getOrientedDimensions(img.naturalWidth, img.naturalHeight, state.rotation)
  const lockedAspect =
    lockInitialAspect && lockInitialAspect > 0
      ? lockInitialAspect
      : getAspectRatioValue(state.aspectId, oriented.width, oriented.height)

  const updateBoxSize = useCallback(() => {
    const el = containerRef.current
    if (!el) return
    const rect = el.getBoundingClientRect()
    const margin = zoom ? 40 : 0
    const maxW = Math.max(40, rect.width - margin)
    const maxH = Math.max(40, rect.height - margin)
    const ratio = oriented.width / oriented.height
    let w = maxW
    let h = w / ratio
    if (h > maxH) {
      h = maxH
      w = h * ratio
    }
    setBoxSize({ w: Math.round(w * (zoom ?? 1)), h: Math.round(h * (zoom ?? 1)) })
  }, [oriented.width, oriented.height, zoom])

  useEffect(() => {
    updateBoxSize()
    const el = containerRef.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => updateBoxSize())
    observer.observe(el)
    return () => observer.disconnect()
  }, [updateBoxSize])

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas || boxSize.w <= 0 || boxSize.h <= 0) return
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    renderFullScene(canvas, img, state, boxSize.w * dpr, boxSize.h * dpr)
  }, [img, state, boxSize])

  const startDrag = (handle: CropHandle) => (e: React.PointerEvent<HTMLElement>) => {
    e.stopPropagation()
    e.currentTarget.setPointerCapture(e.pointerId)
    dragRef.current = {
      handle,
      startX: e.clientX,
      startY: e.clientY,
      startCrop: state.crop,
      pointerId: e.pointerId,
    }
    setDragging(true)
  }

  const handlePointerMove = (e: React.PointerEvent<HTMLElement>) => {
    const session = dragRef.current
    if (!session || session.pointerId !== e.pointerId) return
    if (boxSize.w <= 0 || boxSize.h <= 0) return
    const dxNorm = (e.clientX - session.startX) / boxSize.w
    const dyNorm = (e.clientY - session.startY) / boxSize.h
    const next = resizeCropRect(
      session.startCrop,
      session.handle,
      dxNorm,
      dyNorm,
      lockedAspect,
      oriented.width,
      oriented.height,
    )
    onCropChange(next)
  }

  const endDrag = (e: React.PointerEvent<HTMLElement>) => {
    const session = dragRef.current
    if (!session || session.pointerId !== e.pointerId) return
    dragRef.current = null
    setDragging(false)
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      e.currentTarget.releasePointerCapture(e.pointerId)
    }
  }

  const leftPct = `${state.crop.x * 100}%`
  const topPct = `${state.crop.y * 100}%`
  const widthPct = `${state.crop.w * 100}%`
  const heightPct = `${state.crop.h * 100}%`
  const rightPct = `${(state.crop.x + state.crop.w) * 100}%`
  const bottomPct = `${(state.crop.y + state.crop.h) * 100}%`

  return (
    <div
      ref={containerRef}
      className={zoom
        ? 'relative flex min-h-0 flex-1 overflow-auto p-5'
        : 'relative flex min-h-0 flex-1 items-center justify-center overflow-hidden px-3 py-3 sm:px-6 sm:py-5'}
    >
      <div
        className={zoom ? 'relative m-auto shrink-0 touch-none select-none' : 'relative touch-none select-none'}
        style={{ width: boxSize.w || undefined, height: boxSize.h || undefined }}
      >
        <canvas
          ref={canvasRef}
          className="block h-full w-full rounded-[2px]"
          style={{ width: boxSize.w || undefined, height: boxSize.h || undefined }}
        />

        {/* Darkened overlay outside the crop frame */}
        <div
          className="pointer-events-none absolute inset-x-0 top-0"
          style={{ height: topPct, backgroundColor: 'rgba(0,0,0,0.62)' }}
        />
        <div
          className="pointer-events-none absolute inset-x-0 bottom-0"
          style={{ top: bottomPct, backgroundColor: 'rgba(0,0,0,0.62)' }}
        />
        <div
          className="pointer-events-none absolute left-0"
          style={{ top: topPct, bottom: `calc(100% - ${bottomPct})`, width: leftPct, backgroundColor: 'rgba(0,0,0,0.62)' }}
        />
        <div
          className="pointer-events-none absolute right-0"
          style={{ top: topPct, bottom: `calc(100% - ${bottomPct})`, left: rightPct, backgroundColor: 'rgba(0,0,0,0.62)' }}
        />

        {/* Interactive crop frame */}
        <div
          role="presentation"
          onPointerDown={startDrag('move')}
          onPointerMove={handlePointerMove}
          onPointerUp={endDrag}
          onPointerCancel={endDrag}
          className="absolute cursor-move touch-none border border-white/90"
          style={{ left: leftPct, top: topPct, width: widthPct, height: heightPct }}
        >
          {/* Rule-of-thirds grid while dragging */}
          <div
            className={`pointer-events-none absolute inset-0 transition-opacity duration-150 ${
              dragging ? 'opacity-100' : 'opacity-0'
            }`}
          >
            <div className="absolute inset-y-0 left-1/3 w-px bg-white/45" />
            <div className="absolute inset-y-0 left-2/3 w-px bg-white/45" />
            <div className="absolute inset-x-0 top-1/3 h-px bg-white/45" />
            <div className="absolute inset-x-0 top-2/3 h-px bg-white/45" />
          </div>

          {/* 4 prominent white corner L-markers */}
          <div className="pointer-events-none absolute -left-[2px] -top-[2px] h-5 w-5 border-l-[3px] border-t-[3px] border-white" />
          <div className="pointer-events-none absolute -right-[2px] -top-[2px] h-5 w-5 border-r-[3px] border-t-[3px] border-white" />
          <div className="pointer-events-none absolute -bottom-[2px] -left-[2px] h-5 w-5 border-b-[3px] border-l-[3px] border-white" />
          <div className="pointer-events-none absolute -bottom-[2px] -right-[2px] h-5 w-5 border-b-[3px] border-r-[3px] border-white" />

          {/* Corner and edge drag handles */}
          {HANDLES.map((h) => (
            <div
              key={h.id}
              role="presentation"
              onPointerDown={startDrag(h.id)}
              onPointerMove={handlePointerMove}
              onPointerUp={endDrag}
              onPointerCancel={endDrag}
              className={`absolute touch-none ${h.className}`}
            />
          ))}
        </div>
      </div>
    </div>
  )
}
