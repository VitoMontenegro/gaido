import { cn } from './cn'
import { guidesUrl, portalUrl, servicesUrl, transportUrl } from '@gaido/site-urls/site'

export type SectionId = 'portal' | 'guides' | 'services' | 'transport'

export const SECTION_LINKS: { id: SectionId; label: string; href: () => string }[] = [
  { id: 'portal', label: 'Головна', href: () => portalUrl('/') },
  { id: 'services', label: 'Послуги', href: () => servicesUrl('/') },
  { id: 'transport', label: 'Перевезення', href: () => transportUrl('/') },
  { id: 'guides', label: 'Екскурсії', href: () => guidesUrl('/') },
]

export function sectionLinksExcept(current: SectionId) {
  return SECTION_LINKS.filter((item) => item.id !== current)
}

/** Cross-section links shown above the logo only while the header is over the hero. */
export function SectionTopNav({ current, className, linkClassName, lightBackground }: { current: SectionId; lightBackground?: boolean; className?: string; linkClassName?: string }) {
  const items = sectionLinksExcept(current)
  return (
    <nav aria-label="Розділи" className={cn('flex h-8 w-full min-w-0 items-center justify-end gap-3 overflow-x-auto', className)}>
      {items.map((item) => (
        <a
          key={item.id}
          href={item.href()}
          className={cn(
            'text-xs font-medium transition',
            lightBackground
              ? 'text-teal-deep hover:underline'
              : 'text-white hover:text-white [text-shadow:0_1px_2px_rgba(15,26,40,0.75),0_2px_10px_rgba(15,26,40,0.45)]',
            linkClassName,
          )}
        >
          {item.label}
        </a>
      ))}
    </nav>
  )
}
