import type { AnchorHTMLAttributes } from 'react'
import { Link } from 'react-router-dom'
import { siteModeFromPath } from '@gaido/site-urls/site'

type Props = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & { url: string }

/**
 * Посилання з даних головної. Сторінки порталу відкриває роутер, а /svit, /vezu, /servis —
 * окремі застосунки, тому туди веде звичайний перехід.
 */
export default function HomeLinkTo({ url, ...rest }: Props) {
  if (url.startsWith('#')) return <Link to={`/${url}`} {...rest} />
  if (url.startsWith('/') && siteModeFromPath(url.split(/[?#]/)[0]) === 'portal') return <Link to={url} {...rest} />
  if (/^https?:/.test(url)) return <a href={url} target="_blank" rel="noopener noreferrer" {...rest} />
  return <a href={url} {...rest} />
}
