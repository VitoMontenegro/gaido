import type { HomePagePayload } from '@gaido/api-client/api/types/home'
import { guidesUrl, portalUrl, publicOrigin } from '@gaido/site-urls/site'

// Ті самі назва, опис і розмітка, що й у серверному HTML (Go: seo_copy.go, spa_home.go).
export const PORTAL_HOME_SEO_TITLE = 'Україномовні гіди, тури, перевезення та послуги за кордоном'
export const PORTAL_HOME_SEO_DESCRIPTION =
  'Екскурсії з україномовними гідами, тури, перевезення та квитки на автобус, лікарі, майстри й інші послуги для українців за кордоном. Без посередників.'

export function portalHomeSeoTitle() {
  return `${PORTAL_HOME_SEO_TITLE} | Gaido UA`
}

/** home — відповідь GET /home; доки її немає, запитань і пошуку в розмітці не буде. */
export function buildPortalHomeJsonLd(home?: HomePagePayload): Record<string, unknown>[] {
  const origin = publicOrigin()
  const apex = `${origin}${portalUrl('/')}`
  // Пошук веде в /svit: без жодного посилання цього розділу він вважається закритим.
  const links = home ? [...home.header.links, ...home.footer.columns.flatMap((column) => column.links)] : []
  const faq = home?.blocks.flatMap((block) => (block.type === 'faq' ? block.data.items : [])) ?? []
  const text = (value: string) => value.replace(/\s+/g, ' ').trim()
  const website: Record<string, unknown> = { '@context': 'https://schema.org', '@type': 'WebSite', name: 'Gaido UA', url: apex }
  if (links.some((link) => link.section === 'guides')) {
    website.potentialAction = {
      '@type': 'SearchAction',
      target: { '@type': 'EntryPoint', urlTemplate: `${origin}${guidesUrl('/search')}?q={search_term_string}` },
      'query-input': 'required name=search_term_string',
    }
  }
  const blocks: Record<string, unknown>[] = [
    {
      '@context': 'https://schema.org',
      '@type': 'Organization',
      name: 'Gaido UA',
      url: apex,
      description: PORTAL_HOME_SEO_DESCRIPTION,
      sameAs: ['https://www.instagram.com/gaido_ua/', 'https://www.facebook.com/profile.php?id=61593557160858'],
    },
    website,
  ]

  if (faq.length > 0) {
    blocks.push({
      '@context': 'https://schema.org',
      '@type': 'FAQPage',
      mainEntity: faq.map((item) => ({
        '@type': 'Question',
        name: item.question,
        acceptedAnswer: { '@type': 'Answer', text: text(item.answer) },
      })),
    })
  }

  return blocks
}
