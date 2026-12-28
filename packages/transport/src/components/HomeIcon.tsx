import { cn } from '@gaido/ui-primitives/cn'

const PATHS = {
  van: 'M5 18H2V7q0-2 2-2h12l3 6 3 2v5h-2M9 18h7M2 11h17M8 5v6M14 5v6M9 18a2 2 0 1 1-4 0 2 2 0 1 1 4 0M20 18a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
  ticket: 'M2 6q0-1 1-1h18q1 0 1 1v4a2 2 0 0 0 0 4v4q0 1-1 1H3q-1 0-1-1v-4a2 2 0 0 0 0-4ZM15 5v2m0 4v2m0 4v2',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0M15 15l6 6',
  external: 'M6 18 18 6M6 6h12v12',
  route: 'M7 18a2.5 2.5 0 1 1-5 0 2.5 2.5 0 1 1 5 0M7 18h11a3 3 0 0 0 0-6H6a3 3 0 0 1 0-6h11M22 6a2.5 2.5 0 1 1-5 0 2.5 2.5 0 1 1 5 0',
  arrow: 'M3 12h18m-7-7 7 7-7 7',
  chevron: 'm9 5 7 7-7 7',
  plus: 'M4 12h16M12 4v16',
} as const

export default function HomeIcon({ name, className }: { name: keyof typeof PATHS; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn('h-5.5 w-5.5 shrink-0', className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <path d={PATHS[name]} />
    </svg>
  )
}
