import { COLOR_PRESETS } from './math'
import type { BrushTool, DrawTab, TextBgStyle, TextItem } from './types'

type DrawToolbarProps = {
  activeTab: DrawTab
  activeTool: BrushTool
  activeColor: string
  brushSize: number
  canUndo: boolean
  canRedo: boolean
  selectedText: TextItem | null
  onTabChange: (tab: DrawTab) => void
  onToolChange: (tool: BrushTool) => void
  onColorChange: (color: string) => void
  onBrushSizeChange: (size: number) => void
  onUndo: () => void
  onRedo: () => void
  onAddSticker: (emoji: string) => void
  onAddText: () => void
  onUpdateSelectedText: (patch: Partial<TextItem>) => void
  onCancelDraw: () => void
  onConfirmDraw: () => void
}

const STICKER_EMOJIS = [
  '😀', '😍', '🔥', '❤️', '👍', '👏', '🎉', '✨',
  '⭐', '😎', '🤩', '😂', '🥰', '🙏', '💯', '🚀',
  '📍', '📌', '✅', '⚠️', '🇺🇦', '🌍', '📸', '🧭',
] as const

const BRUSHES: { id: BrushTool; label: string }[] = [
  { id: 'pen', label: 'Ручка' },
  { id: 'arrow', label: 'Стрілка' },
  { id: 'marker', label: 'Маркер' },
  { id: 'neon', label: 'Неон' },
  { id: 'blur', label: 'Розмиття' },
  { id: 'eraser', label: 'Гумка' },
]

function BrushTipIcon({ tool, color }: { tool: BrushTool; color: string }) {
  const tipColor = tool === 'eraser' ? '#f472b6' : tool === 'blur' ? '#93c5fd' : color

  switch (tool) {
    case 'pen':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <path d="M14 4L9 18h10L14 4z" fill={tipColor} />
          <path d="M9 18h10l1 30H8l1-30z" fill="#e5e7eb" />
          <rect x="8" y="18" width="12" height="4" fill={tipColor} opacity="0.85" />
        </svg>
      )
    case 'arrow':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <path d="M14 3l8 12h-5v11h-6V15H6l8-12z" fill={tipColor} />
          <rect x="8" y="26" width="12" height="22" rx="2" fill="#d1d5db" />
        </svg>
      )
    case 'marker':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <path d="M10 4l8 3v11h-8V4z" fill={tipColor} opacity="0.8" />
          <rect x="7" y="18" width="14" height="30" rx="2" fill="#cbd5e1" />
          <rect x="7" y="20" width="14" height="7" fill={tipColor} />
        </svg>
      )
    case 'neon':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <ellipse cx="14" cy="11" rx="7" ry="8" fill={tipColor} opacity="0.38" />
          <path d="M11 5h6l2 13H9L11 5z" fill={tipColor} />
          <path d="M12.5 7h3l0.7 10h-4.4L12.5 7z" fill="#ffffff" />
          <rect x="8" y="18" width="12" height="30" rx="2" fill="#374151" />
          <rect x="8" y="18" width="12" height="4" fill={tipColor} />
        </svg>
      )
    case 'blur':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <circle cx="14" cy="12" r="7" fill="none" stroke="#93c5fd" strokeWidth="2.5" strokeDasharray="3 2" />
          <circle cx="14" cy="12" r="3.5" fill="#bfdbfe" opacity="0.8" />
          <rect x="8" y="21" width="12" height="27" rx="2" fill="#64748b" />
        </svg>
      )
    case 'eraser':
      return (
        <svg viewBox="0 0 28 48" className="h-10 w-6">
          <rect x="7" y="6" width="14" height="14" rx="3" fill="#f9a8d4" />
          <rect x="7" y="18" width="14" height="30" rx="2" fill="#e5e7eb" />
          <rect x="7" y="18" width="14" height="5" fill="#38bdf8" />
        </svg>
      )
  }
}

function ColorPalette({
  activeColor,
  onColorChange,
}: {
  activeColor: string
  onColorChange: (color: string) => void
}) {
  return (
    <div className="flex flex-wrap items-center justify-center gap-1.5 sm:gap-2">
      {/* Rainbow color wheel input */}
      <label
        title="Обрати колір"
        className="relative flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center overflow-hidden rounded-full ring-2 ring-white/40 transition hover:scale-105 sm:h-7 sm:w-7"
        style={{
          background:
            'conic-gradient(#ef4444, #f97316, #facc15, #22c55e, #06b6d4, #3b82f6, #a855f7, #ec4899, #ef4444)',
        }}
      >
        <input
          type="color"
          value={activeColor}
          onChange={(e) => onColorChange(e.target.value)}
          aria-label="Власний колір"
          className="h-10 w-10 cursor-pointer opacity-0"
        />
      </label>

      {COLOR_PRESETS.map((hex) => {
        const selected = activeColor.toLowerCase() === hex.toLowerCase()
        return (
          <button
            key={hex}
            type="button"
            onClick={() => onColorChange(hex)}
            aria-label={`Колір ${hex}`}
            aria-pressed={selected}
            className={`h-5 w-5 shrink-0 rounded-full transition sm:h-6 sm:w-6 ${
              selected ? 'scale-110 ring-2 ring-white ring-offset-2 ring-offset-[#262626]' : 'hover:scale-105'
            }`}
            style={{ backgroundColor: hex }}
          />
        )
      })}
    </div>
  )
}

export function DrawToolbar({
  activeTab,
  activeTool,
  activeColor,
  brushSize,
  canUndo,
  canRedo,
  selectedText,
  onTabChange,
  onToolChange,
  onColorChange,
  onBrushSizeChange,
  onUndo,
  onRedo,
  onAddSticker,
  onAddText,
  onUpdateSelectedText,
  onCancelDraw,
  onConfirmDraw,
}: DrawToolbarProps) {
  const bgOptions: { id: TextBgStyle; label: string }[] = [
    { id: 'none', label: 'Без фону' },
    { id: 'filled', label: 'Заливка' },
    { id: 'outline', label: 'Контур' },
  ]

  return (
    <div className="relative z-20 flex w-full shrink-0 flex-col items-center gap-2 px-2 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-1 sm:px-4">
      {/* Contextual panel above the bottom segment bar */}
      <div className="w-full max-w-[520px] rounded-2xl border border-white/10 bg-[#262626]/95 px-3 py-2.5 text-white shadow-2xl backdrop-blur-md">
        {activeTab === 'brush' && (
          <div className="flex flex-col gap-2.5">
            <ColorPalette activeColor={activeColor} onColorChange={onColorChange} />

            {/* Size slider + Undo / Redo */}
            <div className="flex items-center gap-2.5">
              <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-white/70" />
              <input
                type="range"
                min={0.004}
                max={0.05}
                step={0.001}
                value={brushSize}
                onChange={(e) => onBrushSizeChange(Number(e.target.value))}
                aria-label="Товщина пензля"
                className="h-1.5 min-w-0 flex-1 cursor-pointer appearance-none rounded-full bg-white/20 accent-[#3390ec]"
              />
              <span className="h-3.5 w-3.5 shrink-0 rounded-full bg-white/90" />

              <div className="ml-1 flex shrink-0 items-center gap-1">
                <button
                  type="button"
                  onClick={onUndo}
                  disabled={!canUndo}
                  title="Скасувати дію (⌘Z)"
                  aria-label="Скасувати дію"
                  className="flex h-8 w-8 items-center justify-center rounded-full bg-white/10 text-white/90 transition hover:bg-white/20 disabled:opacity-30"
                >
                  <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M9 14L4 9l5-5" />
                    <path d="M20 20v-7a4 4 0 0 0-4-4H4" />
                  </svg>
                </button>
                <button
                  type="button"
                  onClick={onRedo}
                  disabled={!canRedo}
                  title="Повернути дію (⌘⇧Z)"
                  aria-label="Повернути дію"
                  className="flex h-8 w-8 items-center justify-center rounded-full bg-white/10 text-white/90 transition hover:bg-white/20 disabled:opacity-30"
                >
                  <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M15 14l5-5-5-5" />
                    <path d="M4 20v-7a4 4 0 0 1 4-4h12" />
                  </svg>
                </button>
              </div>
            </div>

            {/* 6 vertical stylized brushes */}
            <div className="grid grid-cols-6 items-end gap-0.5 pt-1 sm:gap-1">
              {BRUSHES.map((brush) => {
                const active = activeTool === brush.id
                return (
                  <button
                    key={brush.id}
                    type="button"
                    onClick={() => onToolChange(brush.id)}
                    aria-pressed={active}
                    className={`flex flex-col items-center justify-end gap-0.5 overflow-hidden rounded-xl pt-1.5 transition-transform duration-150 ${
                      active
                        ? '-translate-y-2 bg-white/12 text-white'
                        : 'text-white/60 hover:bg-white/5 hover:text-white/90'
                    }`}
                  >
                    <BrushTipIcon tool={brush.id} color={activeColor} />
                    <span className="max-w-full whitespace-nowrap px-0.5 pb-1 text-[9px] font-medium leading-tight tracking-tight min-[370px]:text-[10px] min-[370px]:tracking-normal">
                      {brush.label}
                    </span>
                  </button>
                )
              })}
            </div>
          </div>
        )}

        {activeTab === 'sticker' && (
          <div className="grid grid-cols-8 gap-1.5 sm:grid-cols-12">
            {STICKER_EMOJIS.map((emoji) => (
              <button
                key={emoji}
                type="button"
                onClick={() => onAddSticker(emoji)}
                className="flex h-9 w-full items-center justify-center rounded-lg text-xl transition hover:scale-110 hover:bg-white/10"
                aria-label={`Додати стікер ${emoji}`}
              >
                {emoji}
              </button>
            ))}
          </div>
        )}

        {activeTab === 'text' && (
          <div className="flex flex-col gap-2.5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <button
                type="button"
                onClick={onAddText}
                className="rounded-full bg-[#3390ec] px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-[#2a80d6]"
              >
                + Текст
              </button>

              <div className="flex items-center gap-1 rounded-full bg-white/10 p-0.5">
                {bgOptions.map((opt) => {
                  const active = (selectedText?.bgStyle ?? 'filled') === opt.id
                  return (
                    <button
                      key={opt.id}
                      type="button"
                      onClick={() => {
                        if (selectedText) onUpdateSelectedText({ bgStyle: opt.id })
                      }}
                      className={`rounded-full px-2.5 py-1 text-[11px] font-medium transition ${
                        active ? 'bg-white text-[#1c1c1c]' : 'text-white/75 hover:text-white'
                      }`}
                    >
                      {opt.label}
                    </button>
                  )
                })}
              </div>
            </div>

            {selectedText && (
              <label className="flex items-center gap-2 text-[11px] text-white/75">
                <span className="shrink-0">Розмір</span>
                <input
                  type="range"
                  min={0.03}
                  max={0.14}
                  step={0.004}
                  value={selectedText.fontSize}
                  onChange={(e) => onUpdateSelectedText({ fontSize: Number(e.target.value) })}
                  className="h-1.5 min-w-0 flex-1 cursor-pointer appearance-none rounded-full bg-white/20 accent-[#3390ec]"
                />
              </label>
            )}

            <ColorPalette
              activeColor={selectedText?.color ?? activeColor}
              onColorChange={(hex) => {
                onColorChange(hex)
                if (selectedText) onUpdateSelectedText({ color: hex })
              }}
            />
          </div>
        )}
      </div>

      {/* Bottom row: ✕ | [Малювати | Стікер | Текст] | ✓ */}
      <div className="flex w-full max-w-[520px] items-center justify-between gap-1.5 sm:gap-2">
        <button
          type="button"
          onClick={onCancelDraw}
          aria-label="Скасувати зміни малювання"
          className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#2f2f2f] text-base text-white/90 shadow-lg transition hover:bg-[#3a3a3a] sm:h-11 sm:w-11 sm:text-lg"
        >
          ✕
        </button>

        <div
          role="tablist"
          aria-label="Режими малювання"
          className="flex min-w-0 flex-1 items-center justify-center rounded-full bg-[#2b2b2b] p-0.5 shadow-lg min-[400px]:flex-initial sm:p-1"
        >
          {(
            [
              { id: 'brush', label: 'Малювати' },
              { id: 'sticker', label: 'Стікер' },
              { id: 'text', label: 'Текст' },
            ] as const
          ).map((tab) => {
            const active = activeTab === tab.id
            return (
              <button
                key={tab.id}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => onTabChange(tab.id)}
                className={`min-w-0 flex-1 whitespace-nowrap rounded-full px-2 py-1.5 text-[11px] font-medium transition min-[360px]:px-2.5 min-[360px]:text-[12px] sm:flex-initial sm:px-4 sm:text-[13px] ${
                  active ? 'bg-white text-[#1c1c1c]' : 'text-white/75 hover:text-white'
                }`}
              >
                {tab.label}
              </button>
            )
          })}
        </div>

        <button
          type="button"
          onClick={onConfirmDraw}
          aria-label="Застосувати малювання"
          className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#3390ec] text-base font-bold text-white shadow-lg transition hover:bg-[#2a80d6] sm:h-11 sm:w-11 sm:text-lg"
        >
          ✓
        </button>
      </div>
    </div>
  )
}
