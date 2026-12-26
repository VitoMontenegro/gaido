import type { ContactChannel, RevealedContacts } from '@gaido/api-client/hooks/useRevealContacts'

export const CONTACT_LABELS: Record<ContactChannel, string> = {
  phone: 'Телефон',
  email: 'Email',
  telegram: 'Telegram',
  whatsapp: 'WhatsApp',
  viber: 'Viber',
  instagram: 'Instagram',
  facebook: 'Facebook',
  website: 'Сайт',
}

export type ContactLink = {
  channel: ContactChannel
  label: string
  value: string
  /** Порожньо, якщо безпечного посилання немає: тоді показуємо лише текст. */
  href: string
  external: boolean
}

const PHONE = /^\+?[\d\s().-]{5,}$/

/** Зовнішнє посилання дозволене лише з http(s); адресу без схеми доповнюємо https://. */
export function safeHttpUrl(raw: string): string {
  const value = raw.trim()
  if (!value) return ''
  const withScheme = /^[a-z][a-z\d+.-]*:/i.test(value) && !/^[a-z\d.-]+:\d+(\/|$)/i.test(value) ? value : `https://${value}`
  try {
    const url = new URL(withScheme)
    const allowed = url.protocol === 'http:' || url.protocol === 'https:'
    return allowed && !url.username && !url.password && url.hostname.includes('.') ? url.href : ''
  } catch {
    return ''
  }
}

function socialUrl(host: string, value: string): string {
  if (/[:/]/.test(value)) return safeHttpUrl(value)
  const nick = value.replace(/^@/, '')
  return /^[\w.-]+$/.test(nick) ? `https://${host}/${nick}` : ''
}

function hrefFor(channel: ContactChannel, value: string): string {
  const digits = value.replace(/\D/g, '')
  const isPhone = PHONE.test(value)
  switch (channel) {
    case 'phone':
      return isPhone ? `tel:${value.startsWith('+') ? '+' : ''}${digits}` : ''
    case 'email':
      return /^[^\s@?&]+@[^\s@?&]+$/.test(value) ? `mailto:${value}` : ''
    case 'telegram':
      return isPhone ? `https://t.me/+${digits}` : socialUrl('t.me', value)
    case 'whatsapp':
      return isPhone ? `https://wa.me/${digits}` : /[:/]/.test(value) ? safeHttpUrl(value) : ''
    case 'viber':
      return /[:/]/.test(value) ? safeHttpUrl(value) : ''
    case 'instagram':
      return socialUrl('www.instagram.com', value)
    case 'facebook':
      return socialUrl('www.facebook.com', value)
    case 'website':
      return safeHttpUrl(value)
  }
}

export function contactLinks(contacts: RevealedContacts): ContactLink[] {
  return (Object.keys(CONTACT_LABELS) as ContactChannel[]).flatMap((channel) => {
    const value = contacts[channel]?.trim()
    if (!value) return []
    const href = hrefFor(channel, value)
    return [{ channel, label: CONTACT_LABELS[channel], value, href, external: href.startsWith('http') }]
  })
}
