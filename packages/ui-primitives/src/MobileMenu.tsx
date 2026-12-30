import type { ReactNode, Ref } from 'react'
import { cn } from './cn'

function MenuIcon({ open }: { open: boolean }) {
  return (
    <svg viewBox="0 0 24 24" className="h-6 w-6" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      {open ? (
        <path strokeLinecap="round" d="M6 6l12 12M18 6L6 18" />
      ) : (
        <>
          <path strokeLinecap="round" d="M4 7h16" />
          <path strokeLinecap="round" d="M4 12h16" />
          <path strokeLinecap="round" d="M4 17h16" />
        </>
      )}
    </svg>
  )
}

type ButtonProps = {
  open: boolean
  onToggle: () => void
  ref?: Ref<HTMLButtonElement>
  className?: string
}

export function MobileMenuButton({ open, onToggle, ref, className }: ButtonProps) {
  return (
    <button
      ref={ref}
      type="button"
      className={cn(
        '-mr-2 inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl text-ink transition-colors hover:bg-tint focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-deep',
        className,
      )}
      aria-expanded={open}
      aria-controls="mobile-nav"
      aria-label={open ? 'Закрити меню' : 'Відкрити меню'}
      onClick={onToggle}
    >
      <MenuIcon open={open} />
    </button>
  )
}

type PanelProps = {
  children: ReactNode
  /** Додатковий рядок посилань над логотипом на всіх екранах або від 640 px. */
  sections?: 'always' | 'sm'
}

export function MobileMenuPanel({ children, sections }: PanelProps) {
  return (
    <nav
      id="mobile-nav"
      aria-label="Мобільна навігація"
      className={cn(
        'absolute inset-x-0 top-14 max-h-[calc(100dvh-3.5rem)] overflow-y-auto border-b border-divider bg-surface px-5 py-4 shadow-[0_16px_40px_rgba(0,0,0,0.08)] md:top-18 md:max-h-[calc(100dvh-4.5rem)]',
        sections === 'always' && 'top-[94px] max-h-[calc(100dvh-94px)]',
        sections === 'sm' && 'sm:top-[94px] sm:max-h-[calc(100dvh-94px)]',
        sections && 'md:top-26 md:max-h-[calc(100dvh-104px)]',
      )}
    >
      {children}
    </nav>
  )
}
