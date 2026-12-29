import { describe, expect, it } from 'vitest'
import type { HomeImage } from '@gaido/api-client/api/types/home'
import { homeImageSources, homePhotoSrc } from './homeImage'

const image = (desktop: string, mobile = ''): HomeImage => ({
  desktop: { url: desktop, focus_x: 30, focus_y: 40 },
  mobile: { url: mobile, focus_x: 60, focus_y: 70 },
  alt: '',
})

describe('homeImageSources', () => {
  it('без фото для телефона бере одне фото', () => {
    expect(homeImageSources(image('/images/home/portal-hero-584.webp'))).toEqual({
      desktop: { src: '/images/home/portal-hero-584.webp', avif: '/images/home/portal-hero-584.avif', position: '30% 40%' },
      phone: null,
    })
  })

  it('окреме фото для телефона має власний фокус', () => {
    const sources = homeImageSources(image('/images/home/portal-about-1402.webp', '/images/home/portal-about-700.webp'))
    expect(sources?.phone).toEqual({
      src: '/images/home/portal-about-700.webp',
      avif: '/images/home/portal-about-700.avif',
      position: '60% 70%',
    })
  })

  it('не вигадує AVIF для старих і завантажених файлів', () => {
    expect(homeImageSources(image('/images/home/guides.webp'))?.desktop.avif).toBe('')
    expect(homeImageSources(image('0f3c.webp'))?.desktop.avif).toBe('')
  })

  it('лише фото для телефона показує всюди, без фото повертає null', () => {
    expect(homeImageSources(image('', 'a.webp'))).toMatchObject({ desktop: { position: '60% 70%' }, phone: null })
    expect(homeImageSources(image(''))).toBeNull()
  })
})

describe('homePhotoSrc', () => {
  it('ключ медіасховища веде на адресу від кореня сайту', () => {
    expect(homePhotoSrc('0f3c.webp')).toBe('/api/v1/media/public/0f3c.webp')
    expect(homePhotoSrc('https://example.com/a.jpg')).toBe('https://example.com/a.jpg')
  })
})
