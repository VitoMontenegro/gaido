import { Fragment } from 'react'
import { HOME_HERO_FALLBACK, HOME_HERO_SOURCES } from '../lib/homeHeroImage'

export default function HomeHero() {
  return (
    <section className="vezu-hero relative isolate overflow-hidden text-white">
      <picture>
        {HOME_HERO_SOURCES.map((source) => (
          <Fragment key={source.media}>
            <source type="image/avif" media={source.media} sizes={source.sizes} srcSet={source.avif} />
            <source type="image/webp" media={source.media} sizes={source.sizes} srcSet={source.webp} />
          </Fragment>
        ))}
        <img src={HOME_HERO_FALLBACK} alt="" className="vezu-hero__img" fetchPriority="high" decoding="async" />
      </picture>
      <div className="vezu-hero__shade" aria-hidden />

      <div className="container-site relative pt-24 min-[768px]:pt-29 min-[851px]:pt-[clamp(7.5rem,11.3vw,14rem)]">
        <p className="text-sm font-medium min-[851px]:text-[17px]">Гайдамо в дорогу!</p>
        <h1 className="mt-2.5 text-[clamp(20px,5.65vw,34px)] leading-[1.13] tracking-[-0.035em] text-white min-[851px]:mt-3.5 min-[851px]:text-[clamp(28px,2.65vw,49px)]">
          Міжнародні{' '}
          <br />
          перевезення
        </h1>
        <p className="mt-3 max-w-[420px] text-[15px] leading-[1.55] min-[851px]:mt-5 min-[851px]:max-w-[min(37vw,25em)] min-[851px]:text-[clamp(16px,1.3vw,23px)]">
          Знайдіть перевізника на Gaido UA або придбайте квиток на автобус на сайті партнера.
        </p>
      </div>
    </section>
  )
}
