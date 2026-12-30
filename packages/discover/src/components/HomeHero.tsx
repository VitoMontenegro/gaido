import type { ReactNode } from 'react'
import { SectionBanner } from '@gaido/ui-primitives/BannerPicture'
import { HOME_HERO_FALLBACK } from '../lib/homeHeroImage'

/** Пошук сервісів у банері з окремими кадрами для телефона й компʼютера. */
export default function HomeHero({ title, subtitle, children }: { title: ReactNode; subtitle: string; children?: ReactNode }) {
  return (
    <section className="servis-hero">
      <SectionBanner page="servis" fallback={HOME_HERO_FALLBACK} />
      <div className="container-site servis-hero__content">
        <p className="text-sm font-medium min-[851px]:text-base">GAIDO UA · СЕРВІСИ</p>
        <h1 className="servis-hero__title">{title}</h1>
        <p className="servis-hero__subtitle">{subtitle}</p>
        <div className="servis-hero__search">{children}</div>
      </div>
    </section>
  )
}
