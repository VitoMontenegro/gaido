import { useEffect, useRef } from 'react'
import type { Job } from '@gaido/api-client/api/types/jobs'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import { cn } from '@gaido/ui-primitives/cn'
import { CONTACT_LABELS } from '../../lib/contactLinks'
import ContactIcon from '../ContactIcon'
import ContactList from '../ContactList'
import { FOCUS_RING } from '../catalog/focusRing'

/** «Відгукнутися» розкриває контакти: їх немає в самій сторінці. */
export default function JobApply({ job }: { job: Job }) {
  const { contacts, loading, error, reveal } = useRevealContacts('job', job.id)
  const listRef = useRef<HTMLUListElement>(null)
  const clicked = useRef(false)

  useEffect(() => {
    if (contacts && clicked.current) {
      clicked.current = false
      listRef.current?.focus()
    }
  }, [contacts])

  return (
    <section aria-labelledby="job-apply" className="space-y-3 rounded-[28px] border border-divider bg-surface p-5 shadow-[0_2px_10px_rgba(0,0,0,0.04)]">
      <h2 id="job-apply" className="section-title-sm">Відгук на вакансію</h2>
      {job.contact_channels.length === 0 ? (
        <p className="text-sm text-muted">Контакти за цією вакансією зараз недоступні.</p>
      ) : contacts ? (
        <ContactList ref={listRef} contacts={contacts} label={`Контакти: ${job.title}`} />
      ) : (
        <>
          <ul className="flex flex-wrap gap-2 text-muted" aria-label="Способи звʼязку">
            {job.contact_channels.map((channel) => (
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
            {loading ? 'Зачекайте…' : 'Відгукнутися'}
          </button>
        </>
      )}
      {error && <p className="text-sm text-red-700" role="alert">{error}</p>}
    </section>
  )
}
