import type { CSSProperties } from 'react'
import type { HomeImage } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_PHONE_MEDIA, homeImageSources } from '@gaido/ui-primitives/homeImage'

type Props = {
  image: HomeImage
  className?: string
  /** Фото першого екрана: вантажиться одразу, той самий файл стоїть у preload (LcpFrame). */
  priority?: boolean
}

/** Фото блока головної: окремий кадр для телефона, фокус і AVIF, якщо він є. Без фото не малює нічого. */
export default function HomePicture({ image, className, priority = false }: Props) {
  const sources = homeImageSources(image)
  if (!sources) return null
  const { desktop, phone } = sources
  const focus = {
    '--home-focus': desktop.position,
    '--home-focus-phone': (phone ?? desktop).position,
  } as CSSProperties

  return (
    <picture className="contents">
      {phone?.avif && <source type="image/avif" media={HOME_PHONE_MEDIA} srcSet={phone.avif} />}
      {phone && <source media={HOME_PHONE_MEDIA} srcSet={phone.src} />}
      {desktop.avif && <source type="image/avif" srcSet={desktop.avif} />}
      <img
        src={desktop.src}
        alt={image.alt}
        style={focus}
        className={cn('home-photo h-full w-full object-cover', className)}
        loading={priority ? 'eager' : 'lazy'}
        fetchPriority={priority ? 'high' : 'auto'}
        decoding="async"
      />
    </picture>
  )
}
