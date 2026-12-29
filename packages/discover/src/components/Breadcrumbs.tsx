import { Link } from 'react-router-dom'
import { absoluteUrl } from '@gaido/site-urls/site'
import { useJsonLd } from '@gaido/ui-primitives/useJsonLd'

export type BreadcrumbItem = {
  label: string
  to?: string
}

type Props = {
  items: BreadcrumbItem[]
  /** false — розмітку BreadcrumbList уже дає сторінка (з /seo/page-meta). */
  schema?: boolean
}

function buildSchema(items: BreadcrumbItem[]) {
  if (typeof window === 'undefined') return null

  const trail: BreadcrumbItem[] = [{ label: 'Головна', to: '/' }, ...items]

  return {
    '@context': 'https://schema.org',
    '@type': 'BreadcrumbList',
    itemListElement: trail.map((item, index) => {
      const isLast = index === trail.length - 1
      // item.to — шлях усередині розділу: absoluteUrl додає /servis.
      const href = isLast && !item.to ? window.location.href : absoluteUrl(item.to ?? '/')
      return {
        '@type': 'ListItem',
        position: index + 1,
        name: item.label,
        item: href,
      }
    }),
  }
}

export default function Breadcrumbs({ items, schema: withSchema = true }: Props) {
  const schema = withSchema && items.length > 0 ? buildSchema(items) : null
  useJsonLd(schema ? [schema] : [])
  if (items.length === 0) return null

  const trail: BreadcrumbItem[] = [{ label: 'Головна', to: '/' }, ...items]

  return (
    <>
      <div className="border-b border-divider">
        <nav className="container-site py-1 text-sm text-stone-500" aria-label="Навігаційний ланцюжок">
          <ol className="flex flex-wrap items-center">
            {trail.map((item, index) => (
              <li key={`${item.to ?? 'current'}-${item.label}`} className="flex min-h-11 items-center">
                {index > 0 && <span className="mx-2 text-stone-400" aria-hidden="true">/</span>}
                {item.to ? (
                  <Link to={item.to} className="inline-flex min-h-11 min-w-11 items-center justify-center rounded hover:text-brand-700">
                    {item.label}
                  </Link>
                ) : (
                  <span className="text-stone-800" aria-current="page">
                    {item.label}
                  </span>
                )}
              </li>
            ))}
          </ol>
        </nav>
      </div>
    </>
  )
}
