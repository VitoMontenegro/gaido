import { useEffect } from 'react'
import { Helmet } from 'react-helmet-async'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { clipMetaDescription, DEFAULT_OG_IMAGE_KEY, SITE_NAME } from '@gaido/site-urls/brand'
import { absoluteUrl } from '@gaido/site-urls/site'
import { useDocumentTitle } from '@gaido/ui-primitives/useDocumentTitle'
import { useJsonLd } from '@gaido/ui-primitives/useJsonLd'

export { absoluteUrl }

export function resolveOgImage(image?: string) {
  const src = image?.trim() || DEFAULT_OG_IMAGE_KEY
  const resolved = resolveMediaUrl(src)
  return resolved ? absoluteUrl(resolved) : undefined
}

type SeoProps = {
  title: string
  description?: string
  path?: string
  image?: string
  noIndex?: boolean
  jsonLd?: Record<string, unknown> | Record<string, unknown>[]
}

/** Блоки JSON-LD з відповіді /seo/page-meta. */
export function parseJsonLd(blocks: string[] | undefined): Record<string, unknown>[] {
  return (blocks ?? []).flatMap((block) => {
    try {
      return [JSON.parse(block) as Record<string, unknown>]
    } catch {
      return []
    }
  })
}

export function DefaultSocialMeta() {
  const ogImage = resolveOgImage()

  return (
    <Helmet>
      {ogImage && <meta property="og:image" content={ogImage} />}
      <meta name="twitter:card" content="summary_large_image" />
      {ogImage && <meta name="twitter:image" content={ogImage} />}
    </Helmet>
  )
}

/**
 * Серверні теги (data-rh із SeoHead) лишаються в документі й після переходів усередині SPA,
 * а Helmet на React 19 лише додає свої поруч: canonical і опис першої сторінки «прилипали».
 * Вузли належать React, тому не видаляємо їх, а знімаємо атрибут, що надає їм значення.
 */
function useRetireServerHead(hasUrl: boolean, hasDescription: boolean, hasImage: boolean) {
  useEffect(() => {
    const retire = (selector: string, attribute: string) =>
      document.querySelectorAll(`${selector}[data-rh]`).forEach((node) => node.removeAttribute(attribute))
    // Без свого robots сторінка індексується, тому старий noindex не має лишатися.
    retire('meta[name="robots"]', 'name')
    retire('meta[property="og:title"]', 'property')
    retire('meta[name="twitter:title"]', 'name')
    if (hasUrl) {
      retire('link[rel="canonical"]', 'rel')
      retire('link[rel="alternate"][hreflang]', 'rel')
      retire('meta[property="og:url"]', 'property')
    }
    if (hasDescription) {
      retire('meta[name="description"]', 'name')
      retire('meta[property="og:description"]', 'property')
      retire('meta[name="twitter:description"]', 'name')
    }
    if (hasImage) {
      retire('meta[property="og:image"]', 'property')
      retire('meta[name="twitter:image"]', 'name')
    }
  })
}

export function Seo({ title, description, path, image, noIndex, jsonLd }: SeoProps) {
  const url = path ? absoluteUrl(path) : undefined
  const desc = clipMetaDescription(description ?? '')
  const ogImage = resolveOgImage(image)
  const scripts = Array.isArray(jsonLd) ? jsonLd : jsonLd ? [jsonLd] : []
  useDocumentTitle(title)
  useJsonLd(scripts)
  useRetireServerHead(Boolean(url), Boolean(desc), Boolean(ogImage))

  return (
    <Helmet prioritizeSeoTags>
      {noIndex && <meta name="robots" content="noindex, nofollow" />}
      {desc && <meta name="description" content={desc} />}
      {url && <link rel="canonical" href={url} />}
      {url && <link rel="alternate" hrefLang="uk" href={url} />}
      {url && <link rel="alternate" hrefLang="x-default" href={url} />}
      <meta property="og:site_name" content={SITE_NAME} />
      <meta property="og:title" content={title} />
      {desc && <meta property="og:description" content={desc} />}
      {url && <meta property="og:url" content={url} />}
      {ogImage && <meta property="og:image" content={ogImage} />}
      <meta property="og:type" content="website" />
      <meta name="twitter:card" content="summary_large_image" />
      <meta name="twitter:title" content={title} />
      {desc && <meta name="twitter:description" content={desc} />}
      {ogImage && <meta name="twitter:image" content={ogImage} />}
    </Helmet>
  )
}
