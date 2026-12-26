import { api } from './http'

export type SeoCrawlLink = { label: string; href: string }

/** Meta і тексти сторінки, які готує Go: ті самі, що в серверному HTML. */
export type SeoPageMeta = {
  title: string
  description: string
  canonical?: string
  og_image?: string
  no_index?: boolean
  json_ld?: string[]
  crawl_body?: {
    h1?: string
    paragraphs?: string[]
    sections?: Array<{ title: string; paragraphs: string[] | null; links?: SeoCrawlLink[] | null }>
    faq?: Array<{ question: string; answer: string }>
  }
  /** false — такої сторінки немає. */
  found?: boolean
}

export const seoApi = {
  /**
   * Без AbortSignal: Go однаково доводить запит до кінця й кешує відповідь на 60 с.
   */
  pageMeta: (path: string, host: string) =>
    api<SeoPageMeta>(`/api/v1/seo/page-meta?${new URLSearchParams({ path, host })}`),
}
