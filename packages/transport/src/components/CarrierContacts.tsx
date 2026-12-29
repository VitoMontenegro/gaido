import { useState } from 'react'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import type { CarrierContactChannel } from '@gaido/api-client/api/types/carrier'
import { contactNames } from '../lib/carrierLabels'
import { contactHref } from '../lib/contactLinks'
import LoginForContacts from './LoginForContacts'

const channels = Object.keys(contactNames) as CarrierContactChannel[]

const actionNames: Record<CarrierContactChannel, string> = {
  phone: 'Подзвонити',
  email: 'Написати листа',
  whatsapp: 'Відкрити WhatsApp',
  telegram: 'Відкрити Telegram',
  viber: 'Відкрити Viber',
}

/** Контакти приходять окремим запитом лише після натискання й тільки тим, хто увійшов. */
export default function CarrierContacts({ rideId }: { rideId: number }) {
  const { data: me } = useMe()
  const { contacts, loading, error, reveal } = useRevealContacts('ride', rideId)
  const [channel, setChannel] = useState<CarrierContactChannel | null>(null)
  const [copied, setCopied] = useState('')

  const value = channel ? contacts?.[channel] : undefined
  const href = channel && value ? contactHref(channel, value) : ''

  const copy = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      setCopied('Скопійовано')
    } catch {
      setCopied('Не вдалося скопіювати. Виділіть контакт вручну')
    }
  }

  return (
    <section aria-labelledby="carrier-contacts" className="space-y-3">
      <h3 id="carrier-contacts" className="font-display text-lg font-bold uppercase text-ink">Контакти перевізника</h3>
      {!me ? (
        <LoginForContacts className="link-accent" />
      ) : (
        <>
          <ul className="flex flex-wrap gap-2">
            {channels.map((key) => (
              <li key={key}>
                <button
                  type="button"
                  className="vezu-focus min-h-11 min-w-11 rounded-xl bg-teal-deep px-4 text-sm font-medium text-white aria-pressed:bg-teal-deep-active"
                  aria-pressed={channel === key}
                  onClick={() => {
                    setChannel(key)
                    setCopied('')
                    reveal()
                  }}
                >
                  {contactNames[key]}
                </button>
              </li>
            ))}
          </ul>
          <div aria-live="polite" className="space-y-2">
            {channel && loading && <p className="text-sm text-muted">Завантаження…</p>}
            {channel && error && !contacts && <p className="text-sm text-red-700">{error}</p>}
            {channel && contacts && !value && <p className="text-sm text-muted">Перевізник не вказав цей контакт</p>}
            {value && (
              <>
                <p className="font-medium text-ink [overflow-wrap:anywhere]">{value}</p>
                <div className="flex flex-wrap items-center gap-3">
                  {href && (
                    <a
                      href={href}
                      className="btn-accent min-h-11"
                      {...(href.startsWith('https') ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
                    >
                      {actionNames[channel!]}
                    </a>
                  )}
                  <button type="button" className="btn-secondary min-h-11" onClick={() => void copy(value)}>
                    Копіювати
                  </button>
                  {copied && <span className="text-sm text-muted">{copied}</span>}
                </div>
              </>
            )}
          </div>
        </>
      )}
    </section>
  )
}
