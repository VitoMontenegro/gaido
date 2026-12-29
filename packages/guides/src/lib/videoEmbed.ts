import { videoSource } from './videoSource'

export function youtubeVideoId(url: string): string | null {
  const source = videoSource(url)
  return source?.kind === 'youtube' ? source.url.split('/embed/')[1] : null
}

export type YoutubePosterQuality = 'maxres' | 'sd' | 'hq'

const posterFile: Record<YoutubePosterQuality, string> = {
  maxres: 'maxresdefault',
  sd: 'sddefault',
  hq: 'hqdefault',
}

export function youtubePosterUrl(id: string, quality: YoutubePosterQuality = 'maxres') {
  return `https://i.ytimg.com/vi/${id}/${posterFile[quality]}.jpg`
}

/** YouTube отдаёт 404 maxres как крошечный JPEG 120×90 — браузер считает его успешным кадром. */
export function isYoutubePlaceholderThumb(width: number, height: number) {
  return width <= 120 && height <= 90
}

export function toVideoEmbedUrl(url: string): string {
  return videoSource(url)?.url ?? url.trim()
}

export function autoVideoPosterUrl(url: string): string {
  const ytId = youtubeVideoId(url)
  return ytId ? youtubePosterUrl(ytId) : ''
}
