import { useRef, type KeyboardEvent, type ReactNode } from 'react'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../catalog/focusRing'

export type BusinessTab = { id: string; label: string; content: ReactNode }

type Props = {
  tabs: BusinessTab[]
  active: string
  onSelect: (id: string) => void
}

/** Вкладки з клавіатурою за WAI-ARIA: стрілки, Home, End. */
export default function BusinessTabs({ tabs, active, onSelect }: Props) {
  const listRef = useRef<HTMLDivElement>(null)

  const onKeyDown = (event: KeyboardEvent) => {
    const index = tabs.findIndex((t) => t.id === active)
    const next = {
      ArrowRight: (index + 1) % tabs.length,
      ArrowLeft: (index - 1 + tabs.length) % tabs.length,
      Home: 0,
      End: tabs.length - 1,
    }[event.key]
    if (next === undefined) return
    event.preventDefault()
    onSelect(tabs[next].id)
    listRef.current?.querySelectorAll<HTMLElement>('[role="tab"]')[next]?.focus()
  }

  return (
    <div className="space-y-4">
      <div ref={listRef} role="tablist" aria-label="Розділи сторінки бізнесу" className="flex flex-wrap gap-2" onKeyDown={onKeyDown}>
        {tabs.map((tab) => {
          const selected = tab.id === active
          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              id={`tab-${tab.id}`}
              aria-selected={selected}
              aria-controls={`panel-${tab.id}`}
              tabIndex={selected ? 0 : -1}
              onClick={() => onSelect(tab.id)}
              className={cn(
                'inline-flex min-h-12 items-center rounded-xl border px-4 text-base font-medium transition',
                selected ? 'border-teal-deep bg-teal-deep text-white' : 'border-border bg-surface text-ink hover:bg-tint',
                FOCUS_RING,
              )}
            >
              {tab.label}
            </button>
          )
        })}
      </div>
      {tabs.map((tab) => (
        <div key={tab.id} role="tabpanel" id={`panel-${tab.id}`} aria-labelledby={`tab-${tab.id}`} hidden={tab.id !== active} className="space-y-6">
          {tab.content}
        </div>
      ))}
    </div>
  )
}
