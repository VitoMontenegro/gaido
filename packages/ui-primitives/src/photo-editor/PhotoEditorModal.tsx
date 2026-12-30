import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import {
  DEFAULT_COLOR_ADJUSTMENTS,
  EMPTY_DRAW_STATE,
  FULL_CROP_RECT,
  cropViewportToFull,
  findClosestAspectPresetId,
  fitCropToAspect,
  flipDrawLayerX,
  flipRectX,
  getAspectRatioValue,
  getOrientedDimensions,
  hasAnyChanges,
  rotateAngleCCW,
  rotateDrawLayerCCW,
  rotateRectCCW,
} from './math'
import { exportEditedPhoto } from './canvasRenderer'
import { CropStage } from './CropStage'
import { CropToolbar } from './CropToolbar'
import { DrawStage } from './DrawStage'
import { DrawToolbar } from './DrawToolbar'
import type {
  AspectPresetId,
  BrushTool,
  DrawLayerState,
  DrawTab,
  EditorMode,
  EditorState,
  PhotoEditorModalProps,
  StickerItem,
  StrokeItem,
  TextItem,
} from './types'

function cloneDraw(draw: DrawLayerState): DrawLayerState {
  return {
    strokes: draw.strokes.map((s) => ({ ...s, points: s.points.map((p) => ({ ...p })) })),
    stickers: draw.stickers.map((s) => ({ ...s })),
    texts: draw.texts.map((t) => ({ ...t })),
  }
}

function makeId(prefix: string): string {
  return `${prefix}_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
}

export function PhotoEditorModal({
  imageSrc,
  title = 'Редактор фото',
  initialAspect,
  lockInitialAspect = false,
  outputFormat,
  maxDimension = 2400,
  minWidthWarning,
  onCancel,
  onApply,
}: PhotoEditorModalProps) {
  const [img, setImg] = useState<HTMLImageElement | null>(null)
  const [loadError, setLoadError] = useState('')
  const [busy, setBusy] = useState(false)
  const [exportError, setExportError] = useState('')

  const [mode, setMode] = useState<EditorMode>('crop')
  const [drawTab, setDrawTab] = useState<DrawTab>('brush')
  const [brushTool, setBrushTool] = useState<BrushTool>('pen')
  const [activeColor, setActiveColor] = useState('#ef4444')
  const [brushSize, setBrushSize] = useState(0.012)

  const [selectedOverlayId, setSelectedOverlayId] = useState<string | null>(null)
  const [editingTextId, setEditingTextId] = useState<string | null>(null)

  const [state, setState] = useState<EditorState>(() => ({
    rotation: 0,
    flipX: false,
    crop: FULL_CROP_RECT,
    aspectId: lockInitialAspect ? findClosestAspectPresetId(initialAspect) : 'original',
    colors: DEFAULT_COLOR_ADJUSTMENTS,
    draw: EMPTY_DRAW_STATE,
  }))

  // Snapshot when entering draw mode so ✕ / Esc cancels the current drawing session.
  const drawSnapshotRef = useRef<DrawLayerState>(EMPTY_DRAW_STATE)
  const [undoStack, setUndoStack] = useState<DrawLayerState[]>([])
  const [redoStack, setRedoStack] = useState<DrawLayerState[]>([])
  const initialCropRef = useRef(FULL_CROP_RECT)

  const [mounted, setMounted] = useState(false)

  useEffect(() => {
    setMounted(true)
  }, [])

  // Lock body scroll while open.
  useEffect(() => {
    if (!mounted) return
    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prevOverflow
    }
  }, [mounted])

  // Load source image once.
  useEffect(() => {
    let active = true
    const image = new Image()
    image.decoding = 'async'
    image.crossOrigin = 'anonymous'
    image.onload = () => {
      if (!active) return
      setImg(image)
      setLoadError('')
      if (lockInitialAspect && initialAspect && initialAspect > 0) {
        const fitted = fitCropToAspect(
          FULL_CROP_RECT,
          initialAspect,
          image.naturalWidth,
          image.naturalHeight,
        )
        initialCropRef.current = fitted
        setState((prev) => ({
          ...prev,
          crop: fitted,
          aspectId: findClosestAspectPresetId(initialAspect),
        }))
      } else {
        initialCropRef.current = FULL_CROP_RECT
      }
    }
    image.onerror = () => {
      if (!active) return
      setLoadError('Не вдалося завантажити зображення')
    }
    image.src = imageSrc
    return () => {
      active = false
    }
  }, [imageSrc, initialAspect, lockInitialAspect])

  const enterDrawMode = useCallback(() => {
    setState((current) => {
      drawSnapshotRef.current = cloneDraw(current.draw)
      return current
    })
    setUndoStack([])
    setRedoStack([])
    setSelectedOverlayId(null)
    setEditingTextId(null)
    setMode('draw')
  }, [])

  const cancelDrawSession = useCallback(() => {
    const snapshot = cloneDraw(drawSnapshotRef.current)
    setState((prev) => ({ ...prev, draw: snapshot }))
    setUndoStack([])
    setRedoStack([])
    setSelectedOverlayId(null)
    setEditingTextId(null)
    setMode('crop')
  }, [])

  const confirmDrawSession = useCallback(() => {
    setUndoStack([])
    setRedoStack([])
    setSelectedOverlayId(null)
    setEditingTextId(null)
    setMode('crop')
  }, [])

  const pushUndo = useCallback((currentDraw: DrawLayerState) => {
    setUndoStack((prev) => [...prev.slice(-39), cloneDraw(currentDraw)])
    setRedoStack([])
  }, [])

  const handleUndo = useCallback(() => {
    setUndoStack((prevUndo) => {
      if (prevUndo.length === 0) return prevUndo
      const previous = prevUndo[prevUndo.length - 1]
      setState((current) => {
        setRedoStack((prevRedo) => [...prevRedo.slice(-39), cloneDraw(current.draw)])
        return { ...current, draw: cloneDraw(previous) }
      })
      return prevUndo.slice(0, -1)
    })
  }, [])

  const handleRedo = useCallback(() => {
    setRedoStack((prevRedo) => {
      if (prevRedo.length === 0) return prevRedo
      const next = prevRedo[prevRedo.length - 1]
      setState((current) => {
        setUndoStack((prevUndo) => [...prevUndo.slice(-39), cloneDraw(current.draw)])
        return { ...current, draw: cloneDraw(next) }
      })
      return prevRedo.slice(0, -1)
    })
  }, [])

  const handleRotateCCW = useCallback(() => {
    setState((prev) => ({
      ...prev,
      rotation: rotateAngleCCW(prev.rotation),
      crop: rotateRectCCW(prev.crop),
      draw: rotateDrawLayerCCW(prev.draw),
    }))
  }, [])

  const handleFlipX = useCallback(() => {
    setState((prev) => ({
      ...prev,
      flipX: !prev.flipX,
      crop: flipRectX(prev.crop),
      draw: flipDrawLayerX(prev.draw),
    }))
  }, [])

  const handleSelectAspect = useCallback(
    (presetId: AspectPresetId) => {
      if (!img) return
      setState((prev) => {
        const oriented = getOrientedDimensions(img.naturalWidth, img.naturalHeight, prev.rotation)
        const targetRatio =
          presetId === 'original'
            ? oriented.width / oriented.height
            : getAspectRatioValue(presetId, oriented.width, oriented.height)
        const nextCrop =
          targetRatio && targetRatio > 0
            ? fitCropToAspect(prev.crop, targetRatio, oriented.width, oriented.height)
            : FULL_CROP_RECT
        return { ...prev, aspectId: presetId, crop: nextCrop }
      })
    },
    [img],
  )

  const handleResetAll = useCallback(() => {
    setState({
      rotation: 0,
      flipX: false,
      crop: lockInitialAspect ? initialCropRef.current : FULL_CROP_RECT,
      aspectId: lockInitialAspect ? findClosestAspectPresetId(initialAspect) : 'original',
      colors: DEFAULT_COLOR_ADJUSTMENTS,
      draw: EMPTY_DRAW_STATE,
    })
    setUndoStack([])
    setRedoStack([])
    setSelectedOverlayId(null)
    setEditingTextId(null)
  }, [initialAspect, lockInitialAspect])

  const handleApply = useCallback(async () => {
    if (!img || busy) return
    setBusy(true)
    setExportError('')
    try {
      const { file, canvas } = await exportEditedPhoto(img, state, {
        outputFormat,
        maxDimension,
        quality: 0.92,
      })
      await onApply(file, canvas)
    } catch (e) {
      setExportError(e instanceof Error ? e.message : 'Помилка збереження фото')
    } finally {
      setBusy(false)
    }
  }, [img, busy, state, outputFormat, maxDimension, onApply])

  // Keyboard shortcuts
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null
      const isEditingInput =
        Boolean(editingTextId) ||
        target?.tagName === 'TEXTAREA' ||
        (target?.tagName === 'INPUT' && (target as HTMLInputElement).type === 'text')

      const meta = e.metaKey || e.ctrlKey

      if (e.key === 'Escape') {
        e.preventDefault()
        if (editingTextId) {
          setEditingTextId(null)
          return
        }
        if (mode === 'draw') {
          cancelDrawSession()
        } else if (!busy) {
          onCancel()
        }
        return
      }

      if (meta && (e.key === 'd' || e.key === 'D') && !isEditingInput) {
        e.preventDefault()
        if (mode === 'crop' && img && !busy) enterDrawMode()
        return
      }

      if (meta && (e.key === 'z' || e.key === 'Z') && mode === 'draw' && !isEditingInput) {
        e.preventDefault()
        if (e.shiftKey) handleRedo()
        else handleUndo()
        return
      }

      if (e.key === 'Enter' && !isEditingInput) {
        e.preventDefault()
        if (mode === 'draw') {
          confirmDrawSession()
        } else if (img && !busy) {
          void handleApply()
        }
      }
    }

    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [
    mode,
    img,
    busy,
    editingTextId,
    enterDrawMode,
    cancelDrawSession,
    confirmDrawSession,
    handleUndo,
    handleRedo,
    handleApply,
    onCancel,
  ])

  const handleCommitStroke = useCallback(
    (stroke: StrokeItem) => {
      setState((prev) => {
        pushUndo(prev.draw)
        return {
          ...prev,
          draw: {
            ...prev.draw,
            strokes: [...prev.draw.strokes, stroke],
          },
        }
      })
    },
    [pushUndo],
  )

  const handleAddSticker = useCallback(
    (emoji: string) => {
      setState((prev) => {
        pushUndo(prev.draw)
        const center = cropViewportToFull({ x: 0.5, y: 0.5 }, prev.crop)
        const sticker: StickerItem = {
          id: makeId('stk'),
          emoji,
          x: center.x,
          y: center.y,
          scale: 1,
          rotation: 0,
        }
        setSelectedOverlayId(sticker.id)
        return {
          ...prev,
          draw: { ...prev.draw, stickers: [...prev.draw.stickers, sticker] },
        }
      })
    },
    [pushUndo],
  )

  const handleUpdateSticker = useCallback(
    (id: string, patch: Partial<StickerItem>, commit = false) => {
      setState((prev) => {
        if (commit) pushUndo(prev.draw)
        return {
          ...prev,
          draw: {
            ...prev.draw,
            stickers: prev.draw.stickers.map((s) => (s.id === id ? { ...s, ...patch } : s)),
          },
        }
      })
    },
    [pushUndo],
  )

  const handleDeleteSticker = useCallback(
    (id: string) => {
      setState((prev) => {
        pushUndo(prev.draw)
        return {
          ...prev,
          draw: {
            ...prev.draw,
            stickers: prev.draw.stickers.filter((s) => s.id !== id),
          },
        }
      })
      setSelectedOverlayId((cur) => (cur === id ? null : cur))
    },
    [pushUndo],
  )

  const handleAddText = useCallback(() => {
    const id = makeId('txt')
    setState((prev) => {
      pushUndo(prev.draw)
      const center = cropViewportToFull({ x: 0.5, y: 0.5 }, prev.crop)
      const item: TextItem = {
        id,
        text: 'Текст',
        x: center.x,
        y: center.y,
        color: activeColor,
        bgStyle: 'filled',
        fontSize: 0.064,
        scale: 1,
        rotation: 0,
      }
      return {
        ...prev,
        draw: { ...prev.draw, texts: [...prev.draw.texts, item] },
      }
    })
    setSelectedOverlayId(id)
    setEditingTextId(id)
  }, [activeColor, pushUndo])

  const handleUpdateText = useCallback(
    (id: string, patch: Partial<TextItem>, commit = false) => {
      setState((prev) => {
        if (commit) pushUndo(prev.draw)
        return {
          ...prev,
          draw: {
            ...prev.draw,
            texts: prev.draw.texts.map((t) => (t.id === id ? { ...t, ...patch } : t)),
          },
        }
      })
    },
    [pushUndo],
  )

  const handleDeleteText = useCallback(
    (id: string) => {
      setState((prev) => {
        pushUndo(prev.draw)
        return {
          ...prev,
          draw: {
            ...prev.draw,
            texts: prev.draw.texts.filter((t) => t.id !== id),
          },
        }
      })
      setSelectedOverlayId((cur) => (cur === id ? null : cur))
      setEditingTextId((cur) => (cur === id ? null : cur))
    },
    [pushUndo],
  )

  const selectedText = useMemo(
    () => state.draw.texts.find((t) => t.id === selectedOverlayId) ?? null,
    [state.draw.texts, selectedOverlayId],
  )

  const sizeWarningText = useMemo(() => {
    if (!img || !minWidthWarning) return ''
    const oriented = getOrientedDimensions(img.naturalWidth, img.naturalHeight, state.rotation)
    const cropW = Math.round(oriented.width * state.crop.w)
    const cropH = Math.round(oriented.height * state.crop.h)
    if (cropW >= minWidthWarning) return ''
    return `Кадр ${cropW}×${cropH} px, потрібно від ${minWidthWarning} px завширшки.`
  }, [img, minWidthWarning, state.rotation, state.crop])

  const changesPresent = hasAnyChanges(state, initialCropRef.current)

  if (!mounted || typeof document === 'undefined') return null

  return createPortal(
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title}
      className="fixed inset-0 z-[9999] flex h-dvh w-screen flex-col overflow-hidden bg-[#1c1c1c] text-white"
    >
      {/* Top minimal title bar */}
      <div className="flex shrink-0 items-center justify-between px-4 pb-1 pt-[max(0.6rem,env(safe-area-inset-top))]">
        <span className="truncate text-sm font-medium text-white/80">{title}</span>
        {exportError && (
          <span className="ml-3 truncate text-xs text-red-400" role="alert">
            {exportError}
          </span>
        )}
      </div>

      {/* Main stage */}
      {loadError ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-3 p-6 text-center">
          <p className="text-sm text-red-300">{loadError}</p>
          <button
            type="button"
            onClick={onCancel}
            className="rounded-full bg-white/15 px-4 py-2 text-sm font-medium text-white hover:bg-white/25"
          >
            Закрити
          </button>
        </div>
      ) : !img ? (
        <div className="flex flex-1 items-center justify-center text-sm text-white/60">
          Завантаження…
        </div>
      ) : mode === 'crop' ? (
        <>
          <CropStage
            img={img}
            state={state}
            lockInitialAspect={lockInitialAspect ? initialAspect : null}
            onCropChange={(nextCrop) => setState((prev) => ({ ...prev, crop: nextCrop }))}
          />
          <CropToolbar
            aspectId={state.aspectId}
            lockAspect={lockInitialAspect}
            colors={state.colors}
            hasChanges={changesPresent}
            busy={busy}
            sizeWarning={sizeWarningText}
            onCancel={onCancel}
            onResetAll={handleResetAll}
            onRotateCCW={handleRotateCCW}
            onFlipX={handleFlipX}
            onEnterDraw={enterDrawMode}
            onSelectAspect={handleSelectAspect}
            onColorsChange={(colors) => setState((prev) => ({ ...prev, colors }))}
            onResetColors={() => setState((prev) => ({ ...prev, colors: DEFAULT_COLOR_ADJUSTMENTS }))}
            onDone={() => void handleApply()}
          />
        </>
      ) : (
        <>
          <DrawStage
            img={img}
            state={state}
            activeTab={drawTab}
            activeTool={brushTool}
            activeColor={activeColor}
            brushSize={brushSize}
            selectedOverlayId={selectedOverlayId}
            editingTextId={editingTextId}
            onSelectOverlay={setSelectedOverlayId}
            onEditingTextChange={setEditingTextId}
            onCommitStroke={handleCommitStroke}
            onUpdateSticker={handleUpdateSticker}
            onDeleteSticker={handleDeleteSticker}
            onUpdateText={handleUpdateText}
            onDeleteText={handleDeleteText}
          />
          <DrawToolbar
            activeTab={drawTab}
            activeTool={brushTool}
            activeColor={activeColor}
            brushSize={brushSize}
            canUndo={undoStack.length > 0}
            canRedo={redoStack.length > 0}
            selectedText={selectedText}
            onTabChange={setDrawTab}
            onToolChange={setBrushTool}
            onColorChange={setActiveColor}
            onBrushSizeChange={setBrushSize}
            onUndo={handleUndo}
            onRedo={handleRedo}
            onAddSticker={handleAddSticker}
            onAddText={handleAddText}
            onUpdateSelectedText={(patch) => {
              if (!selectedText) return
              handleUpdateText(selectedText.id, patch, true)
            }}
            onCancelDraw={cancelDrawSession}
            onConfirmDraw={confirmDrawSession}
          />
        </>
      )}
    </div>,
    document.body,
  )
}
