import { cn } from '@gaido/ui-primitives/cn'

const PATHS = {
  housing: 'M3 11 12 3l9 8M5 9.5V21h14V9.5M10 21v-6h4v6',
  beauty: 'M12 5c2 2 3 4.500 3 7s-1 4.500-3 6c-2-1.500-3-3.500-3-6s1-5 3-7ZM12 18c-5 1-8.500-1.500-9.500-7 3 0 5 .5 6.500 2M12 18c5 1 8.500-1.500 9.500-7-3 0-5 .5-6.500 2M6 21h12',
  restaurants: 'M5 3v6a3 3 0 0 0 6 0V3M8 3v18M19 21V3c-3 1.500-4.500 5-4 10h4',
  transport: 'M3 17v-5l2.500-5.500Q6 5 7.500 5h9q1.500 0 2 1.500L21 12v5H3ZM3 12h18M5 17v2h3v-2M16 17v2h3v-2M6.500 14.500h1M16.500 14.500h1',
  kids: 'M2 9l10-5 10 5-10 5L2 9ZM6 11v5c3.500 3 8.500 3 12 0v-5M22 9v6',
  'home-garden': 'M12 21v-9M12 13c0-4-3-7-8-7 0 4 3 7 8 7ZM12 12c0-4 3-8 8-8 0 5-3 8-8 8ZM7 21h10',
  construction: 'M3 18h18M5 18v-3a7 7 0 0 1 14 0v3M10 8.500V5h4v3.500M10 8.500V12M14 8.500V12M2 21h20v-3H2v3Z',
  business: 'M5 5h14v10H5V5ZM2 19h20M4 19l1-4M20 19l-1-4',
  legal: 'M12 4v16M7 20h10M4 7h16M4 7l-3 7a3 3 0 0 0 6 0L4 7ZM20 7l-3 7a3 3 0 0 0 6 0l-3-7Z',
  support: 'M12 20 4.500 12.500a5 5 0 0 1 7.500-6.500 5 5 0 0 1 7.500 6.500L12 20Z',
  travel: 'M10.500 9V4.500a1.500 1.500 0 0 1 3 0V9l8 5v2l-8-2.500V18l2.500 2v1.500L12 20.500l-4 1V20l2.500-2v-4.500l-8 2.500v-2l8-5Z',
  health: 'M3 7h18v13H3V7ZM8 7V4h8v3M12 10v7M8.500 13.500h7',
  'photo-video': 'M3 7h4l2-3h6l2 3h4v13H3V7ZM16 13a4 4 0 1 1-8 0 4 4 0 1 1 8 0',
  it: 'm8 7-6 5 6 5M16 7l6 5-6 5M14 4l-4 16',
  jobs: 'M3 7h18v13H3V7ZM8 7V4h8v3M3 12q9 4 18 0M12 12v3',
  forum: 'M12 4c5 0 9 3.100 9 7.500S17 19 12 19q-1.500 0-3-.4L4 21l1.500-4.500Q3 14.500 3 11.500C3 7.100 7 4 12 4Z',
  chevron: 'm9 5 7 7-7 7',
  arrow: 'M3 12h18m-7-7 7 7-7 7',
  fallback: 'M4 4h6v6H4V4ZM14 4h6v6h-6V4ZM4 14h6v6H4v-6ZM14 14h6v6h-6v-6Z',
} as const

export type ServiceIconName = keyof typeof PATHS

/** Ключ з API може бути невідомим фронту: тоді запасна іконка. */
export default function ServiceIcon({ name, className }: { name: string; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn('h-6 w-6 shrink-0', className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden
    >
      <path d={Object.hasOwn(PATHS, name) ? PATHS[name as ServiceIconName] : PATHS.fallback} />
    </svg>
  )
}
