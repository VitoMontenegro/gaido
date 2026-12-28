import { Fragment } from 'react'
import type { HeroSource } from './heroImage'

/** Фон банера: AVIF, WebP і окремі кадри для телефона й компʼютера. Не лінивий, бо це LCP сторінки. */
export default function HeroPicture({ sources, fallback, className }: { sources: readonly HeroSource[]; fallback: string; className: string }) {
  return (
    <picture>
      {sources.map((source) => (
        <Fragment key={source.media}>
          <source type="image/avif" media={source.media} sizes={source.sizes} srcSet={source.avif} />
          <source type="image/webp" media={source.media} sizes={source.sizes} srcSet={source.webp} />
        </Fragment>
      ))}
      <img src={fallback} alt="" className={className} fetchPriority="high" decoding="async" />
    </picture>
  )
}
