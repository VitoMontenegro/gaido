import { useEffect, useRef, useState } from 'react'
import { ASPECT_PRESETS, hasColorChanges } from './math'
import type { AspectPresetId, ColorAdjustments } from './types'

type CropToolbarProps = {
  aspectId: AspectPresetId
  lockAspect?: boolean
  colors: ColorAdjustments
  hasChanges: boolean
  busy: boolean
  sizeWarning?: string
  onCancel: () => void
  onResetAll: () => void
  onRotateCCW: () => void
  onFlipX: () => void
  onEnterDraw: () => void
  onSelectAspect: (presetId: AspectPresetId) => void
  onColorsChange: (next: ColorAdjustments) => void
  onResetColors: () => void
  onDone: () => void
}

const SLIDERS: { key: 'brightness' | 'contrast' | 'saturation' | 'warmth'; label: string }[] = [
  { key: 'brightness', label: 'Яскравість' },
  { key: 'contrast', label: 'Контраст' },
  { key: 'saturation', label: 'Насиченість' },
  { key: 'warmth', label: 'Теплота' },
]

export function CropToolbar({
  aspectId,
  lockAspect = false,
  colors,
  hasChanges,
  busy,
  sizeWarning,
  onCancel,
  onResetAll,
  onRotateCCW,
  onFlipX,
  onEnterDraw,
  onSelectAspect,
  onColorsChange,
  onResetColors,
  onDone,
}: CropToolbarProps) {
  const [aspectMenuOpen, setAspectMenuOpen] = useState(false)
  const [colorPanelOpen, setColorPanelOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  const colorPanelRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!aspectMenuOpen) return
    const onDown = (e: PointerEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setAspectMenuOpen(false)
      }
    }
    document.addEventListener('pointerdown', onDown)
    return () => document.removeEventListener('pointerdown', onDown)
  }, [aspectMenuOpen])

  const colorActive = hasColorChanges(colors)

  return (
    <div className="relative z-20 flex w-full shrink-0 flex-col items-center gap-2 px-2 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-1 sm:px-4">
      {sizeWarning && (
        <p className="max-w-md rounded-full bg-amber-500/20 px-3 py-1 text-center text-xs text-amber-200" role="status">
          {sizeWarning}
        </p>
      )}

      {/* Reset button above the bottom bar */}
      {hasChanges && !colorPanelOpen && (
        <button
          type="button"
          onClick={onResetAll}
          disabled={busy}
          className="rounded-full px-3 py-1 text-[11px] font-semibold uppercase tracking-[0.12em] text-white/75 transition hover:bg-white/10 hover:text-white disabled:opacity-40"
        >
          СКИНУТИ
        </button>
      )}

      {/* Compact dark color correction panel */}
      {colorPanelOpen && (
        <div
          ref={colorPanelRef}
          className="w-full max-w-[360px] rounded-2xl border border-white/10 bg-[#2a2a2a]/95 p-3 text-white shadow-2xl backdrop-blur-md"
        >
          <div className="mb-2.5 flex items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => onColorsChange({ ...colors, autoEnhance: !colors.autoEnhance })}
              className={`rounded-full px-3 py-1 text-xs font-medium transition ${
                colors.autoEnhance
                  ? 'bg-[#3390ec] text-white'
                  : 'bg-white/10 text-white/85 hover:bg-white/15'
              }`}
            >
              Автопокращення
            </button>
            <div className="flex items-center gap-2">
              {hasChanges && (
                <button
                  type="button"
                  onClick={onResetAll}
                  className="text-[11px] font-semibold uppercase tracking-wider text-white/60 transition hover:text-white"
                >
                  Скинути все
                </button>
              )}
              <button
                type="button"
                onClick={onResetColors}
                disabled={!colorActive}
                className="rounded-full bg-white/10 px-2.5 py-1 text-xs text-white/80 transition hover:bg-white/15 disabled:opacity-35"
              >
                Скинути
              </button>
            </div>
          </div>

          <div className="space-y-2">
            {SLIDERS.map((s) => {
              const value = colors[s.key]
              return (
                <label key={s.key} className="block">
                  <div className="mb-1 flex items-center justify-between text-[11px] text-white/75">
                    <span>{s.label}</span>
                    <span className="tabular-nums text-white/90">{value > 0 ? `+${value}` : value}</span>
                  </div>
                  <input
                    type="range"
                    min={-100}
                    max={100}
                    step={1}
                    value={value}
                    onChange={(e) => onColorsChange({ ...colors, [s.key]: Number(e.target.value) })}
                    className="h-1.5 w-full cursor-pointer appearance-none rounded-full bg-white/20 accent-[#3390ec]"
                  />
                </label>
              )
            })}
          </div>
        </div>
      )}

      {/* Bottom dark capsule toolbar */}
      <div className="relative flex w-full max-w-[540px] flex-wrap items-center justify-between gap-x-1 gap-y-1.5 rounded-2xl border border-white/10 bg-[#2b2b2b]/95 px-2 py-1.5 text-white shadow-2xl backdrop-blur-md min-[420px]:flex-nowrap sm:gap-2 sm:rounded-full sm:px-3">
        <button
          type="button"
          onClick={onCancel}
          disabled={busy}
          className="order-1 shrink-0 rounded-xl px-2.5 py-1.5 text-[13px] font-medium text-white/85 transition hover:bg-white/10 hover:text-white disabled:opacity-40 sm:rounded-full sm:px-3 sm:py-2 sm:text-sm"
        >
          Скасувати
        </button>

        <div className="order-3 flex w-full items-center justify-center gap-1 border-t border-white/10 pt-1 min-[420px]:order-2 min-[420px]:w-auto min-[420px]:border-t-0 min-[420px]:pt-0 sm:gap-1">
          {/* Rotate 90° CCW */}
          <button
            type="button"
            onClick={onRotateCCW}
            disabled={busy}
            title="Повернути на 90° вліво"
            aria-label="Повернути на 90° вліво"
            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-white/85 transition hover:bg-white/10 hover:text-white disabled:opacity-40"
          >
            <svg viewBox="0 0 24 24" className="h-[19px] w-[19px]" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
              <path d="M9 14L4 9l5-5" />
              <path d="M20 20v-7a4 4 0 0 0-4-4H4" />
            </svg>
          </button>

          {/* Flip horizontal */}
          <button
            type="button"
            onClick={onFlipX}
            disabled={busy}
            title="Відобразити по горизонталі"
            aria-label="Відобразити по горизонталі"
            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-white/85 transition hover:bg-white/10 hover:text-white disabled:opacity-40"
          >
            <svg viewBox="0 0 24 24" className="h-[19px] w-[19px]" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
              <path d="M12 3v18" />
              <path d="M8 7l-5 5 5 5V7z" />
              <path d="M16 7l5 5-5 5V7z" />
            </svg>
          </button>

          {/* Draw mode */}
          <button
            type="button"
            onClick={onEnterDraw}
            disabled={busy}
            title="Малювати (⌘D)"
            aria-label="Малювати (⌘D)"
            className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-white/85 transition hover:bg-white/10 hover:text-white disabled:opacity-40"
          >
            <svg viewBox="0 0 24 24" className="h-[19px] w-[19px]" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
              <path d="M18.37 2.63a2.12 2.12 0 0 1 3 3L14 13l-4 1 1-4Z" />
              <path d="M9 12a4 4 0 0 0-4 4c0 1.66-1.34 2-2 2 1.2 1.4 3.1 2 5 2a4 4 0 0 0 4-4" />
            </svg>
          </button>

          {/* Aspect ratio dropdown (white popup upward) */}
          <div ref={menuRef} className="relative">
            <button
              type="button"
              onClick={() => {
                if (lockAspect) return
                setColorPanelOpen(false)
                setAspectMenuOpen((prev) => !prev)
              }}
              disabled={busy || lockAspect}
              title="Пропорції"
              aria-label="Пропорції"
              aria-expanded={aspectMenuOpen}
              className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-full transition disabled:opacity-40 ${
                aspectMenuOpen || aspectId !== 'original'
                  ? 'bg-white/15 text-[#68b5ff]'
                  : 'text-white/85 hover:bg-white/10 hover:text-white'
              }`}
            >
              <svg viewBox="0 0 24 24" className="h-[19px] w-[19px]" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
                <rect x="4" y="6" width="16" height="12" rx="2" />
                <path d="M8 10h2v2" />
                <path d="M16 14h-2v-2" />
              </svg>
            </button>

            {aspectMenuOpen && (
              <div
                role="menu"
                aria-label="Вибір пропорцій"
                className="absolute bottom-full left-1/2 z-30 mb-3 w-36 -translate-x-1/2 overflow-hidden rounded-xl bg-white py-1.5 text-[#1c1c1c] shadow-2xl ring-1 ring-black/10"
              >
                {ASPECT_PRESETS.map((preset) => {
                  const active = aspectId === preset.id
                  return (
                    <button
                      key={preset.id}
                      type="button"
                      role="menuitemradio"
                      aria-checked={active}
                      onClick={() => {
                        onSelectAspect(preset.id)
                        setAspectMenuOpen(false)
                      }}
                      className={`flex w-full items-center justify-between px-3.5 py-2 text-left text-[13px] transition ${
                        active ? 'bg-[#3390ec]/10 font-semibold text-[#1d75cc]' : 'hover:bg-black/5'
                      }`}
                    >
                      <span>{preset.label}</span>
                      {active && (
                        <svg viewBox="0 0 20 20" className="h-4 w-4 text-[#3390ec]" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                          <path d="M4.5 10.5l3.5 3.5 7.5-7.5" />
                        </svg>
                      )}
                    </button>
                  )
                })}
              </div>
            )}
          </div>

          {/* Magic wand: color adjustments */}
          <button
            type="button"
            onClick={() => {
              setAspectMenuOpen(false)
              setColorPanelOpen((prev) => !prev)
            }}
            disabled={busy}
            title="Кольорокорекція"
            aria-label="Кольорокорекція"
            aria-expanded={colorPanelOpen}
            className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-full transition disabled:opacity-40 ${
              colorPanelOpen || colorActive
                ? 'bg-white/15 text-[#68b5ff]'
                : 'text-white/85 hover:bg-white/10 hover:text-white'
            }`}
          >
            <svg viewBox="0 0 24 24" className="h-[19px] w-[19px]" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round">
              <path d="M15 4V2" />
              <path d="M15 16v-2" />
              <path d="M8 9h2" />
              <path d="M20 9h2" />
              <path d="M17.8 11.8 19 13" />
              <path d="M17.8 6.2 19 5" />
              <path d="M12.2 6.2 11 5" />
              <path d="m3 21 9-9" />
              <path d="M12.2 11.8 11 13" />
            </svg>
          </button>
        </div>

        <button
          type="button"
          onClick={onDone}
          disabled={busy}
          className="order-2 shrink-0 rounded-xl bg-[#3390ec] px-3 py-1.5 text-[13px] font-semibold text-white transition hover:bg-[#2a80d6] disabled:opacity-50 min-[420px]:order-3 sm:rounded-full sm:px-4 sm:py-2 sm:text-sm"
        >
          {busy ? 'Збереження…' : 'Готово'}
        </button>
      </div>
    </div>
  )
}
