import { describe, expect, it } from 'vitest'
import { contactLinks, safeHttpUrl } from './contactLinks'
import { plural } from './plural'

const href = (contacts: Parameters<typeof contactLinks>[0]) => contactLinks(contacts)[0]?.href

describe('contactLinks', () => {
  it('builds links from nicknames, phones and URLs', () => {
    expect(href({ telegram: '@olena_beauty' })).toBe('https://t.me/olena_beauty')
    expect(href({ telegram: 't.me/olena' })).toBe('https://t.me/olena')
    expect(href({ whatsapp: '+49 170 123-45-67' })).toBe('https://wa.me/491701234567')
    expect(href({ phone: '+49 170 1234567' })).toBe('tel:+491701234567')
    expect(href({ instagram: 'olena.beauty' })).toBe('https://www.instagram.com/olena.beauty')
    expect(href({ email: 'a@b.ua' })).toBe('mailto:a@b.ua')
  })

  it('allows only http(s) for external links', () => {
    for (const bad of ['javascript:alert(1)', 'data:text/html,x', 'ftp://a.ua', 'https://user:pass@a.ua', 'viber://chat']) {
      expect(safeHttpUrl(bad)).toBe('')
    }
    expect(href({ website: 'javascript:alert(1)' })).toBe('')
    expect(href({ telegram: 'javascript:alert(1)' })).toBe('')
    expect(safeHttpUrl('example.com:8080/a')).toBe('https://example.com:8080/a')
  })

  it('shows a Viber number as text', () => {
    expect(contactLinks({ viber: '+380501112233' })).toEqual([
      { channel: 'viber', label: 'Viber', value: '+380501112233', href: '', external: false },
    ])
  })
})

describe('plural', () => {
  it('picks the Ukrainian form', () => {
    const word = (n: number) => plural(n, 'бізнес', 'бізнеси', 'бізнесів')
    expect([1, 2, 5, 11, 12, 21, 24, 111].map(word)).toEqual([
      'бізнес', 'бізнеси', 'бізнесів', 'бізнесів', 'бізнесів', 'бізнес', 'бізнеси', 'бізнесів',
    ])
  })
})
