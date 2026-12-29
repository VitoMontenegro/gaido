import type { HomeLink } from '@gaido/api-client/api/types/home'
import { guidesUrl } from '@gaido/site-urls/site'

/** Меню, коли GET /home не відповів. Розділів тут немає: серед них можуть бути закриті. */
export const PORTAL_FALLBACK_LINKS: HomeLink[] = [
  { id: 'home', visible: true, section: '', label: 'Головна', url: '/' },
  { id: 'forum', visible: true, section: '', label: 'Форум', url: guidesUrl('/forums') },
  { id: 'login', visible: true, section: '', label: 'Увійти', url: guidesUrl('/login') },
]
