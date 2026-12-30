import { type ReactNode } from 'react'
import { SectionBanner } from '@gaido/ui-primitives/BannerPicture'
import { HOME_HERO_FALLBACK } from '../lib/homeHeroImage'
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
      <SectionBanner page="svit" fallback={HOME_HERO_FALLBACK} />
      <div className="home-hero-v2__copy container-site relative z-10 flex flex-col justify-center">
        {eyebrow ? (
          <p className="mb-2 text-sm font-medium text-white md:text-base">{eyebrow}</p>
        ) : null}
        <h1 className="font-display font-medium uppercase leading-[1.15] text-white">
          {heading}
        </h1>
        {subtitle.trim() ? (
          <p
            className="mt-3 text-base leading-relaxed text-white xl:text-lg"
            dangerouslySetInnerHTML={{ __html: sanitizeHtml(subtitle) }}
          />
        ) : null}

        {stats ? <div className="home-hero-v2__stats">{stats}</div> : null}
      </div>
    </section>
  )
}
