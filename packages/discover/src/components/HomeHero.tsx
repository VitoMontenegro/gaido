import type { ReactNode } from 'react'
import HeroPicture from '@gaido/ui-primitives/HeroPicture'
import { HOME_HERO_FALLBACK, HOME_HERO_SOURCES } from '../lib/homeHeroImage'

/** Банер головної під прозорою шапкою, як у інших розділах: білий текст на затемненому кадрі. */
export default function HomeHero({ title, subtitle, children }: { title: ReactNode; subtitle: string; children?: ReactNode }) {
  return (
    <section className="servis-hero">
      <HeroPicture sources={HOME_HERO_SOURCES} fallback={HOME_HERO_FALLBACK} className="servis-hero__img" />
      <div className="servis-hero__shade" aria-hidden />
      <div className="container-site servis-hero__content">
        <p className="text-sm font-medium min-[851px]:text-base">Гайдамо до своїх!</p>
        <h1 className="servis-hero__title">{title}</h1>
        <p className="mt-3 max-w-[34em] text-[15px] leading-[1.55] min-[851px]:max-w-[45vw] min-[851px]:text-base min-[1380px]:max-w-[38em] min-[1380px]:text-lg">{subtitle}</p>
        <div className="servis-hero__search">{children}</div>
      </div>
    </section>
  )
}
