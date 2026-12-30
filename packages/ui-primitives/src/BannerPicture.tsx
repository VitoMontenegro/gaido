import { useQuery } from '@tanstack/react-query'
import { homeApi } from '@gaido/api-client/api/home'
import { queryKeys } from '@gaido/api-client/api/queryKeys'
import type { BannerPage, HomeImage } from '@gaido/api-client/api/types/home'
import { BANNER_PHONE_MEDIA, homeImageSources } from './homeImage'
import type { CSSProperties } from 'react'

export function BannerPicture({ image }: { image: HomeImage }) {
  const sources = homeImageSources(image)
  if (!sources) return null
  const { desktop, phone } = sources
  const style = {
    '--banner-focus': desktop.position,
    '--banner-phone-focus': (phone ?? desktop).position,
  } as CSSProperties
  return (
    <div className="banner-media" style={style}>
      <picture>
        {phone?.avif && <source media={BANNER_PHONE_MEDIA} type="image/avif" srcSet={phone.avif} />}
        {phone && <source media={BANNER_PHONE_MEDIA} srcSet={phone.src} />}
        {desktop.avif && <source type="image/avif" srcSet={desktop.avif} />}
        <img alt={image.alt} src={desktop.src} fetchPriority="high" loading="eager" decoding="async" />
      </picture>
      <div className="banner-nav-shade" aria-hidden="true" />
    </div>
  )
}

export function SectionBanner({ page, fallback }: { page: Exclude<BannerPage, 'home'>; fallback: HomeImage }) {
  // Лише вбудований передперегляд з того самого домену отримує фото з чернетки.
  const preview = typeof window !== 'undefined' && window.frameElement?.getAttribute('data-banner-preview')
  const published = useQuery({
    queryKey: queryKeys.banner(page),
    queryFn: () => homeApi.banner(page),
    enabled: !preview,
    retry: false,
  })
  if (preview) return <BannerPicture image={JSON.parse(preview)} />
  if (published.isPending) return <div className="banner-media" />
  return <BannerPicture image={published.data ?? fallback} />
}
