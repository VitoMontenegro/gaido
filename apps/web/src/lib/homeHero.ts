import type { HomeImage, HomePagePayload } from '@gaido/api-client/api/types/home'
import { apiBase } from './pageMeta'

/** Фото банера для preload у серверному HTML. null — банер не перший або API не відповів. */
export async function fetchHomeHero(): Promise<HomeImage | null> {
  try {
    // Без кешу: інакше після публікації сторінка ще хвилину просила б старе фото.
    const res = await fetch(`${apiBase()}/api/v1/home`, { cache: 'no-store', signal: AbortSignal.timeout(2000) })
    if (!res.ok) return null
    const first = ((await res.json()) as HomePagePayload).blocks[0]
    return first?.type === 'hero' ? first.data.image : null
  } catch {
    return null
  }
}
