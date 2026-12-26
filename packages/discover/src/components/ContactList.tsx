import type { Ref } from 'react'
import type { RevealedContacts } from '@gaido/api-client/hooks/useRevealContacts'
import { cn } from '@gaido/ui-primitives/cn'
import { contactLinks } from '../lib/contactLinks'
import ContactIcon from './ContactIcon'
import { FOCUS_RING } from './catalog/focusRing'

/** Розкриті контакти: посилання лише там, де воно безпечне. Фокус можна перенести на список. */
export default function ContactList({ contacts, label, ref }: { contacts: RevealedContacts; label: string; ref?: Ref<HTMLUListElement> }) {
  const links = contactLinks(contacts)
  return (
    <ul ref={ref} tabIndex={-1} aria-label={label} className="space-y-1.5 text-sm outline-none">
      {links.length === 0 && <li className="text-muted">Контактів поки немає.</li>}
      {links.map((link) => (
        <li key={link.channel} className="flex min-w-0 items-center gap-2">
          <ContactIcon channel={link.channel} className="h-5 w-5 shrink-0 text-muted" />
          <span className="sr-only">{link.label}:</span>
          {link.href ? (
            <a
              href={link.href}
              className={cn('min-w-0 rounded text-ink underline decoration-teal decoration-2 underline-offset-2 wrap-anywhere', FOCUS_RING)}
              {...(link.external ? { target: '_blank', rel: 'noopener noreferrer nofollow' } : {})}
            >
              {link.value}
            </a>
          ) : (
            <span className="min-w-0 wrap-anywhere">{link.value}</span>
          )}
        </li>
      ))}
    </ul>
  )
}
