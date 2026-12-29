import { type ReactNode } from 'react'
import HeroPicture from '@gaido/ui-primitives/HeroPicture'
import { HOME_HERO_FALLBACK, HOME_HERO_SOURCES } from '../lib/homeHeroImage'
import { sanitizeHtml } from '../lib/html'

type Props = {
  heading: string
  eyebrow?: string
  subtitle: string
  stats?: ReactNode
}

export default function HomeHero({ heading, eyebrow, subtitle, stats }: Props) {
  return (
    <section className="home-hero-v2 relative isolate overflow-hidden">
      <HeroPicture sources={HOME_HERO_SOURCES} fallback={HOME_HERO_FALLBACK} className="home-hero-v2__photo" />
      <div className="home-hero-v2__shade" aria-hidden />
      <div
        className="absolute inset-x-0 top-0 h-28 bg-linear-to-b from-ink/45 to-transparent"
        aria-hidden
      />

      <div className="home-hero-v2__copy container-site relative z-10 flex flex-col justify-center pb-10 md:pb-12">
        {eyebrow ? (
          <p className="mb-2 text-sm font-medium text-white md:text-base">{eyebrow}</p>
        ) : null}
        <h1 className="max-w-3xl font-display text-[clamp(24px,7.8vw,28px)] font-medium uppercase leading-[1.15] text-white sm:text-4xl">
          {heading}
        </h1>
        {subtitle.trim() ? (
          <p
            className="mt-3 max-w-2xl text-base leading-relaxed text-white md:text-lg"
            dangerouslySetInnerHTML={{ __html: sanitizeHtml(subtitle) }}
          />
        ) : null}

        {stats ? <div className="home-hero-v2__stats">{stats}</div> : null}
      </div>
    </section>
  )
}
