import type { ReactNode } from 'react'
import type { Contacts } from '@gaido/api-client/api/types/catalog'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import RevealContactsButton from '@gaido/ui-primitives/RevealContactsButton'
import GuideContactPills, { guideContactLinks } from './GuideContactPills'

const LINK_CHANNELS = ['telegram', 'email', 'whatsapp', 'viber']

type Props = {
  guideId?: number
  contacts?: Contacts
  className?: string
  onContactClick?: (key: string) => void
  /** Що показати, коли контактів немає. */
  empty?: ReactNode
}

export default function GuideContactReveal({ guideId, contacts, className, onContactClick, empty = null }: Props) {
  const { contacts: revealed, loading, error, reveal } = useRevealContacts('guide', guideId)
  const available = !!contacts?.visible && !!contacts.channels?.some((c) => LINK_CHANNELS.includes(c))

  if (!guideId || !available) return <>{empty}</>
  if (revealed) {
    return (
      <GuideContactPills
        links={guideContactLinks({ visible: true, ...revealed })}
        className={className}
        onContactClick={onContactClick}
      />
    )
  }
  return (
    <div className={className}>
      <RevealContactsButton loading={loading} error={error} onClick={reveal} className="btn-secondary w-full" />
    </div>
  )
}
