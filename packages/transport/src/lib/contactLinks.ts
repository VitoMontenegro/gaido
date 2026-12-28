import type { CarrierContactChannel } from '@gaido/api-client/api/types/carrier'

const PHONE = /^\+?[\d\s().-]{5,}$/
const TELEGRAM_NAME = /^@?([A-Za-z0-9_]{4,32})$/
const TELEGRAM_URL = /^(?:https?:\/\/)?(?:t\.me|telegram\.me)\/(\+?[A-Za-z0-9_]{4,32})\/?$/i
const EMAIL = /^[^\s@?&#]+@[^\s@?&#]+$/

/** Адреса для дзвінка чи переходу в канал. Порожньо — безпечного посилання немає, показуємо лише текст. */
export function contactHref(channel: CarrierContactChannel, raw: string): string {
  const value = raw.trim()
  const digits = value.replace(/\D/g, '')
  const isPhone = PHONE.test(value)
  switch (channel) {
    case 'phone':
      return isPhone ? `tel:${value.startsWith('+') ? '+' : ''}${digits}` : ''
    case 'email':
      return EMAIL.test(value) ? `mailto:${value}` : ''
    case 'whatsapp':
      return isPhone ? `https://wa.me/${digits}` : ''
    case 'viber':
      return isPhone ? `viber://chat?number=%2B${digits}` : ''
    case 'telegram': {
      if (isPhone) return `https://t.me/+${digits}`
      const name = (TELEGRAM_URL.exec(value) ?? TELEGRAM_NAME.exec(value))?.[1]
      return name ? `https://t.me/${name}` : ''
    }
  }
}
