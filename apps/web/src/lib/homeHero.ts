import type { HomeImage, HomePagePayload } from '@gaido/api-client/api/types/home'
import { apiBase } from './pageMeta'

/** Фото банера для preload у серверному HTML. null — банер не перший або API не відповів. */
export async function fetchHomeHero(pathname: string): Promise<HomeImage | null> {
  if (!['/', '/svit', '/servis'].includes(pathname)) return null
  const suffix = pathname === '/' ? '' : `/banners${pathname}`
  try {
    // Без кешу: інакше після публікації сторінка ще хвилину просила б старе фото.
    const res = await fetch(`${apiBase()}/api/v1/home${suffix}`, { cache: 'no-store', signal: AbortSignal.timeout(2000) })
    if (!res.ok) return null
    if (suffix) return await res.json() as HomeImage
    const first = ((await res.json()) as HomePagePayload).blocks[0]
    return first?.type === 'hero' ? first.data.image : null
  } catch {
    return null
  }
}
