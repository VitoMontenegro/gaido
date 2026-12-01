import { describe, expect, it } from 'vitest'
import {
  autoVideoPosterUrl,
  isYoutubePlaceholderThumb,
  toVideoEmbedUrl,
  youtubePosterUrl,
  youtubeVideoId,
} from './videoEmbed'

describe('youtubeVideoId', () => {
  it('parses watch url', () => {
    expect(youtubeVideoId('https://www.youtube.com/watch?v=dQw4w9WgXcQ')).toBe('dQw4w9WgXcQ')
  })

  it('parses youtu.be url', () => {
    expect(youtubeVideoId('https://youtu.be/dQw4w9WgXcQ?t=12')).toBe('dQw4w9WgXcQ')
  })

  it('parses embed url', () => {
    expect(youtubeVideoId('https://www.youtube.com/embed/dQw4w9WgXcQ')).toBe('dQw4w9WgXcQ')
  })
})

describe('autoVideoPosterUrl', () => {
  it('builds ytimg poster', () => {
    expect(autoVideoPosterUrl('https://youtu.be/abc123XYZ')).toBe(
      youtubePosterUrl('abc123XYZ'),
    )
  })

  it('returns empty for non-youtube', () => {
    expect(autoVideoPosterUrl('https://vimeo.com/123')).toBe('')
  })
})

describe('youtubePosterUrl', () => {
  it('uses sd and hq filenames', () => {
    expect(youtubePosterUrl('Xq3zJ4bK6cw', 'sd')).toBe(
      'https://i.ytimg.com/vi/Xq3zJ4bK6cw/sddefault.jpg',
    )
    expect(youtubePosterUrl('Xq3zJ4bK6cw', 'hq')).toBe(
      'https://i.ytimg.com/vi/Xq3zJ4bK6cw/hqdefault.jpg',
    )
  })
})

describe('isYoutubePlaceholderThumb', () => {
  it('detects the 120×90 maxres stub', () => {
    expect(isYoutubePlaceholderThumb(120, 90)).toBe(true)
    expect(isYoutubePlaceholderThumb(640, 480)).toBe(false)
  })
})

describe('toVideoEmbedUrl', () => {
  it('converts youtube watch to embed', () => {
    expect(toVideoEmbedUrl('https://www.youtube.com/watch?v=abc123')).toBe(
      'https://www.youtube.com/embed/abc123',
    )
  })
})
