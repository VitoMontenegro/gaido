import { describe, expect, it } from 'vitest'
import { photoFileProblem, photoWidthWarning } from './imageProcess'

const file = (name: string, type: string, size = 1000) => ({ name, type, size })

describe('фото головної', () => {
  it('приймає лише растрові фото', () => {
    expect(photoFileProblem(file('a.jpg', 'image/jpeg'))).toBe('')
    expect(photoFileProblem(file('a.HEIC', ''))).toBe('')
    expect(photoFileProblem(file('a.svg', 'image/svg+xml'))).not.toBe('')
    expect(photoFileProblem(file('a.gif', 'image/gif'))).not.toBe('')
    expect(photoFileProblem(file('a.pdf', 'application/pdf'))).not.toBe('')
    expect(photoFileProblem(file('a', ''))).not.toBe('')
  })

  it('обмежує розмір файлу', () => {
    expect(photoFileProblem(file('a.png', 'image/png', 41 * 1024 * 1024))).toContain('завеликий')
  })

  it('попереджає про вузьке фото, а рівне межі пропускає', () => {
    expect(photoWidthWarning(1920, 960, 1920)).toBe('')
    expect(photoWidthWarning(584, 251, 1920)).toContain('584×251')
    expect(photoWidthWarning(0, 0, 900)).toBe('')
  })
})
