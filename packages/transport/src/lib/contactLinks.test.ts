import { describe, expect, it } from 'vitest'
import { contactHref } from './contactLinks'

describe('contactHref', () => {
  it('будує посилання для кожного каналу', () => {
    expect(contactHref('phone', '+38 (050) 111-22-33')).toBe('tel:+380501112233')
    expect(contactHref('email', 'info@west.ua')).toBe('mailto:info@west.ua')
    expect(contactHref('whatsapp', '+380501112233')).toBe('https://wa.me/380501112233')
    expect(contactHref('viber', '+380501112233')).toBe('viber://chat?number=%2B380501112233')
    for (const value of ['@west_line', 'west_line', 't.me/west_line', 'https://t.me/west_line']) {
      expect(contactHref('telegram', value)).toBe('https://t.me/west_line')
    }
  })

  it('не пропускає сторонні схеми й адреси', () => {
    for (const bad of ['javascript:alert(1)', 'https://evil.example/west', 'https://t.me.evil.example/west', 'data:text/html,x']) {
      for (const channel of ['phone', 'email', 'telegram', 'whatsapp', 'viber'] as const) {
        expect(contactHref(channel, bad)).toBe('')
      }
    }
    expect(contactHref('email', 'a@b.ua?bcc=x@y.ua')).toBe('')
  })
})
