import type { HomeBackground } from '@gaido/api-client/api/types/home'

/** Фон смуги на всю ширину. У цитати і «Долучайтеся» це фон панелі. */
export const HOME_BACKGROUND: Record<HomeBackground, string> = {
  white: 'bg-surface',
  mint: 'bg-mint',
  page: 'bg-page',
}
