import { useEffect, useRef } from 'react'
import type { PublicProvider } from '@gaido/api-client/api/types/discover'
import { useRevealContacts, type ContactChannel } from '@gaido/api-client/hooks/useRevealContacts'
import { cn } from '@gaido/ui-primitives/cn'
import { CONTACT_LABELS } from '../../lib/contactLinks'
import ContactIcon from '../ContactIcon'
import ContactList from '../ContactList'
import { FOCUS_RING } from '../catalog/focusRing'

/** Значення контактів приходять лише після натискання. */
export default function BusinessContacts({ business }: { business: PublicProvider }) {
  const { contacts, loading, error, reveal } = useRevealContacts('provider', business.id)
  const listRef = useRef<HTMLUListElement>(null)
  const clicked = useRef(false)
  const channels = (business.contact_channels ?? []) as ContactChannel[]

  useEffect(() => {
    if (contacts && clicked.current) {
      clicked.current = false
      listRef.current?.focus()
    }
  }, [contacts])

  return (
    <section aria-labelledby="business-contacts" className="space-y-3 rounded-[28px] border border-divider bg-surface p-5 shadow-[0_2px_10px_rgba(0,0,0,0.04)]">
      <h2 id="business-contacts" className="section-title-sm">Контакти</h2>
      {!business.contacts_unlocked ? (
        <p className="text-sm text-muted">Контакти цього бізнесу зараз недоступні.</p>
      ) : channels.length === 0 ? (
        <p className="text-sm text-muted">Контактів поки немає.</p>
      ) : contacts ? (
        <ContactList ref={listRef} contacts={contacts} label={`Контакти: ${business.display_name}`} />
      ) : (
        <>
          <ul className="flex flex-wrap gap-2 text-muted" aria-label="Способи звʼязку">
            {channels.map((channel) => (
              <li key={channel} title={CONTACT_LABELS[channel]}>
                <ContactIcon channel={channel} />
                <span className="sr-only">{CONTACT_LABELS[channel]}</span>
              </li>
            ))}
          </ul>
          <button
            type="button"
            className={cn('btn-primary min-h-12 w-full px-5', FOCUS_RING)}
            aria-disabled={loading}
            onClick={() => {
              clicked.current = true
              reveal()
            }}
          >
            {loading ? 'Зачекайте…' : 'Показати контакти'}
          </button>
        </>
      )}
      {error && <p className="text-sm text-red-700" role="alert">{error}</p>}
    </section>
  )
}
