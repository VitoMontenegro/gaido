import { useId, useState, type KeyboardEvent, type ReactNode, type Ref } from 'react'
import { cn } from './cn'
import { matchOptions, type SuggestOption } from './suggest'

type Props<T extends SuggestOption> = {
  id: string
  label: string
  placeholder?: string
  icon?: ReactNode
  value: string
  onChange: (text: string) => void
  onPick: (option: T) => void
  options: readonly T[]
  /** Що показати, поки людина нічого не ввела. */
  defaults?: readonly T[]
  /** Рядок замість списку, якщо збігів немає; порожньо — список просто не відкривається. */
  emptyText?: string
  error?: string
  maxLength?: number
  onOpen?: () => void
  inputRef?: Ref<HTMLInputElement>
  className?: string
}

/**
 * Поле пошуку з підказками, очищенням і керуванням з клавіатури (combobox).
 * Введений текст лишається вільним: Enter без вибраної підказки надсилає форму.
 */
export default function SuggestField<T extends SuggestOption>({
  id, label, placeholder, icon, value, onChange, onPick, options, defaults = [], emptyText, error, maxLength, onOpen, inputRef, className,
}: Props<T>) {
  const listId = useId()
  const [open, setOpen] = useState(false)
  // Поки текст не змінили, показуємо варіанти за замовчуванням, а не збіги з уже вибраним.
  const [typed, setTyped] = useState(false)
  const [active, setActive] = useState(-1)

  const searching = typed && value.trim() !== ''
  const matches = open ? (searching ? matchOptions(options, value) : defaults) : []
  const showEmpty = open && searching && matches.length === 0 && Boolean(emptyText)
  const expanded = matches.length > 0 || showEmpty

  const show = () => {
    if (open) return
    setOpen(true)
    setTyped(false)
    setActive(-1)
    onOpen?.()
  }
  const close = () => {
    setOpen(false)
    setActive(-1)
  }
  const pick = (option: T) => {
    onPick(option)
    setTyped(false)
    close()
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (!open) return show()
      if (!matches.length) return
      const next = e.key === 'ArrowDown' ? (active + 1) % matches.length : (active <= 0 ? matches.length : active) - 1
      setActive(next)
      document.getElementById(`${listId}-${next}`)?.scrollIntoView({ block: 'nearest' })
    } else if (e.key === 'Enter') {
      if (matches[active]) {
        e.preventDefault()
        pick(matches[active])
      } else close()
    } else if (e.key === 'Escape' && expanded) {
      e.preventDefault()
      close()
    }
  }

  return (
    <div className={cn('relative min-w-0', className)}>
      <label htmlFor={id} className="sr-only">{label}</label>
      <div className="relative">
        {icon && <span className="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-teal-deep" aria-hidden>{icon}</span>}
        <input
          ref={inputRef}
          id={id}
          type="text"
          role="combobox"
          aria-expanded={expanded}
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={matches[active] ? `${listId}-${active}` : undefined}
          aria-invalid={Boolean(error)}
          aria-describedby={error ? `${id}-error` : undefined}
          autoComplete="off"
          enterKeyHint="search"
          maxLength={maxLength}
          placeholder={placeholder}
          className={cn(
            'vezu-focus min-h-13 w-full rounded-[13px] border border-[#c9dcdc] bg-white py-3 pr-12 text-base text-ink placeholder:text-[#5b676b] focus-visible:outline-offset-0',
            icon ? 'pl-11' : 'pl-4',
            error && 'border-red-700',
          )}
          value={value}
          onClick={show}
          onChange={(e) => {
            if (!open) onOpen?.()
            setOpen(true)
            setTyped(true)
            setActive(-1)
            onChange(e.target.value)
          }}
          onKeyDown={onKeyDown}
          onBlur={close}
        />
        {value && (
          <button
            type="button"
            className="vezu-focus absolute right-1 top-1/2 flex h-11 w-11 -translate-y-1/2 items-center justify-center rounded-[13px] text-[#4d595e] hover:text-ink focus-visible:outline-offset-0"
            aria-label={`Очистити поле «${label}»`}
            onClick={() => {
              onChange('')
              document.getElementById(id)?.focus()
            }}
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" aria-hidden>
              <path d="M6 6l12 12M18 6 6 18" />
            </svg>
          </button>
        )}
      </div>
      <ul
        id={listId}
        role="listbox"
        aria-label={label}
        hidden={!expanded}
        className="absolute inset-x-0 top-full z-30 mt-1 max-h-72 overflow-y-auto rounded-xl border border-border bg-surface py-1 text-left text-ink shadow-[0_12px_40px_rgba(15,26,40,0.16)]"
      >
        {matches.map((option, i) => (
          <li
            key={option.key}
            id={`${listId}-${i}`}
            role="option"
            aria-selected={i === active}
            className={cn('min-h-11 cursor-pointer px-4 py-2.5 [overflow-wrap:anywhere] hover:bg-[#edfafa]', i === active && 'bg-[#e1f7f4]')}
            // preventDefault — щоб поле не втратило фокус раніше за вибір.
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => pick(option)}
          >
            {option.label}
            {option.hint && <span className="ml-2 text-sm text-muted">{option.hint}</span>}
          </li>
        ))}
        {showEmpty && <li className="px-4 py-2.5 text-sm text-muted" role="presentation">{emptyText}</li>}
      </ul>
      {error && <p id={`${id}-error`} className="mt-1 text-sm text-red-700" role="alert">{error}</p>}
    </div>
  )
}
