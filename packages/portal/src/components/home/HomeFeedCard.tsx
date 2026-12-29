import { useState, type ReactNode } from 'react'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import { cn } from '@gaido/ui-primitives/cn'
import HomeBlockIcon from './HomeBlockIcon'
import HomeLinkTo from './HomeLinkTo'

export type HomeFeedCardMedia =
  /** image — ключ медіасховища або адреса; без фото чи з битим фото стоїть іконка icon. */
  | { kind: 'photo'; image: string; icon: string }
  | { kind: 'icon'; icon: string; className: string }

type Props = {
  url: string
  title: string
  meta: string
  metaIcon: string
  footer: string
  media: HomeFeedCardMedia
  /** У неповному ряду картка ширша, тому фото лишається ліворуч і на компʼютері. */
  wide: boolean
}

export function PinIcon({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" className={cn('h-4 w-4 shrink-0 text-teal-deep', className)} fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      <path d="M20 10c0 5-8 12-8 12s-8-7-8-12a8 8 0 0 1 16 0zM15 10a3 3 0 1 1-6 0 3 3 0 1 1 6 0" />
    </svg>
  )
}

function Photo({ image, icon }: { image: string; icon: string }) {
  const src = resolveMediaUrl(image)
  const [failed, setFailed] = useState('')
  if (!src || failed === src) {
    return (
      <span className="absolute inset-0 flex items-center justify-center bg-tint">
        <HomeBlockIcon name={icon} className="h-9 w-9 md:h-11 md:w-11" />
      </span>
    )
  }
  return <img src={src} alt="" loading="lazy" decoding="async" className="absolute inset-0 h-full w-full object-cover" onError={() => setFailed(src)} />
}

/** Картка запису: клікабельна вся, посилання одне — на назві. */
export default function HomeFeedCard({ url, title, meta, metaIcon, footer, media, wide }: Props) {
  let visual: ReactNode
  if (media.kind === 'photo') {
    visual = <Photo image={media.image} icon={media.icon} />
  } else {
    visual = (
      <span className={cn('absolute inset-0 flex items-center justify-center', media.className)}>
        <HomeBlockIcon name={media.icon} className="h-10 w-10 text-current md:h-12 md:w-12" />
      </span>
    )
  }

  return (
    <li className={cn('card-flat clickable flex min-w-0 overflow-hidden', !wide && 'md:flex-col')}>
      <div
        className={cn(
          'relative w-24 shrink-0 min-[375px]:w-[7.25rem]',
          wide ? 'md:w-2/5 md:max-w-80' : cn('md:w-full', media.kind === 'photo' ? 'md:aspect-21/10' : 'md:h-29'),
        )}
      >
        {visual}
      </div>
      <div className={cn('flex min-w-0 flex-1 flex-col px-3 pb-3 pt-3 md:px-5 md:pb-4 md:pt-4', wide && 'md:min-h-48')}>
        {meta && (
          <p className="flex items-start gap-1.5 text-xs text-muted md:text-sm">
            {metaIcon === 'pin' ? <PinIcon className="mt-px" /> : <HomeBlockIcon name={metaIcon} className="mt-px h-4 w-4" />}
            <span className="line-clamp-2 min-w-0 [overflow-wrap:anywhere]">{meta}</span>
          </p>
        )}
        <h3 className="mb-3 mt-1.5 font-sans text-base font-semibold normal-case leading-snug md:mt-2 md:text-xl">
          <HomeLinkTo url={url} className="clickable-link">
            <span className="line-clamp-3 [overflow-wrap:anywhere]">{title}</span>
          </HomeLinkTo>
        </h3>
        <div className="mt-auto flex items-center justify-between gap-3 border-t border-divider pt-2.5 md:pt-4">
          <span className="min-w-0 text-[13px] font-medium [overflow-wrap:anywhere] md:text-base">{footer}</span>
          <span className="shrink-0 text-lg leading-none text-teal-deep" aria-hidden>→</span>
        </div>
      </div>
    </li>
  )
}
