import { useEffect, useRef } from 'react'
import type { Classified } from '@gaido/api-client/api/types/classifieds'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import { cn } from '@gaido/ui-primitives/cn'
import { CONTACT_LABELS } from '../../lib/contactLinks'
import ContactIcon from '../ContactIcon'
import ContactList from '../ContactList'
import { FOCUS_RING } from '../catalog/focusRing'

/** «Написати» розкриває контакти: їх немає в самій сторінці. */
export default function ClassifiedContacts({ item, showChannels = false }: { item: Classified; showChannels?: boolean }) {
  const { contacts, loading, error, reveal } = useRevealContacts('classified', item.id)
  const listRef = useRef<HTMLUListElement>(null)
  const clicked = useRef(false)

  useEffect(() => {
    if (contacts && clicked.current) {
      clicked.current = false
      listRef.current?.focus()
    }
  }, [contacts])

  if (item.contact_channels.length === 0) return <p className="text-sm text-muted">Контакти зараз недоступні.</p>
  if (contacts) return <ContactList ref={listRef} contacts={contacts} label={`Контакти: ${item.title}`} />

  return (
    <div className="space-y-3">
      {showChannels && (
        <ul className="flex flex-wrap gap-2 text-muted" aria-label="Способи звʼязку">
          {item.contact_channels.map((channel) => (
            <li key={channel} title={CONTACT_LABELS[channel]}>
              <ContactIcon channel={channel} />
              <span className="sr-only">{CONTACT_LABELS[channel]}</span>
            </li>
          ))}
        </ul>
      )}
      <button
        type="button"
        className={cn('btn-primary w-full px-5', FOCUS_RING)}
        aria-label={`Написати: ${item.title}`}
        aria-disabled={loading}
        onClick={() => {
          clicked.current = true
          reveal()
        }}
      >
        {loading ? 'Зачекайте…' : 'Написати'}
      </button>
      {error && <p className="text-sm text-red-700" role="alert">{error}</p>}
    </div>
  )
}
