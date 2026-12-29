import type { HomeBlockData, HomeTile } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'
import HomeBlockIcon from './HomeBlockIcon'
import HomeLinkTo from './HomeLinkTo'
import HomePicture from './HomePicture'

type Props = {
  id?: string
  data: HomeBlockData['tiles']
  /** Попередній блок — банер: верхній ряд заходить на нього. */
  overlap?: boolean
}

const TITLE = 'font-sans font-semibold normal-case leading-[1.15] tracking-tight text-[clamp(12px,3.6vw,15px)] sm:text-lg lg:text-[22px]'

/** Клікабельна вся плитка, але посилання одне — на кнопці. */
function ActiveTile({ tile }: { tile: HomeTile }) {
  return (
    <li className="card-flat clickable flex h-full flex-col overflow-hidden">
      <div className="aspect-308/172 shrink-0 overflow-hidden bg-sand-100">
        <HomePicture image={tile.image} />
      </div>
      <div className="flex flex-1 flex-col px-1.5 pb-2 pt-2 text-center sm:p-4 sm:text-left">
        <h2 className={TITLE}>{tile.title}</h2>
        {tile.text && <p className="mt-2 hidden whitespace-pre-line text-[15px] leading-[1.35] text-ink md:block">{tile.text}</p>}
        <div className="mt-auto pt-2 sm:pt-3.5">
          <HomeLinkTo url={tile.url} className="btn-primary clickable-link w-full px-1 text-center text-[clamp(12px,3.4vw,14px)] leading-tight sm:text-base">
            {tile.button_label}
            <span className="ml-1.5 hidden sm:inline" aria-hidden>→</span>
          </HomeLinkTo>
        </div>
      </div>
    </li>
  )
}

function SoonTile({ tile }: { tile: HomeTile }) {
  return (
    <li className="card-flat flex h-full flex-col items-center gap-1.5 px-1 py-3 text-center sm:flex-row sm:gap-4 sm:p-4 sm:text-left">
      <span className="inline-flex shrink-0 items-center justify-center rounded-2xl bg-tint p-2 lg:p-3">
        <HomeBlockIcon name={tile.icon} className="h-5 w-5 sm:h-6 sm:w-6" />
      </span>
      <div className="flex min-w-0 flex-1 flex-col items-center gap-1.5 sm:items-start">
        <h2 className={TITLE}>{tile.title}</h2>
        {tile.badge && <span className="badge-teal mt-auto">{tile.badge}</span>}
      </div>
    </li>
  )
}

export default function HomeTilesBlock({ id, data, overlap = false }: Props) {
  const tiles = data.items.filter((tile) => tile.state !== 'hidden')
  if (tiles.length === 0) return null
  return (
    <section id={id} aria-label="Напрямки" className={cn('home-anchor flow-root pb-6 lg:pb-10', HOME_BACKGROUND[data.background])}>
      <ul className={cn('mx-auto grid w-full max-w-365 grid-cols-3 gap-1.5 px-2.5 min-[375px]:gap-2 sm:gap-4 sm:px-5 md:px-7.5', overlap ? 'home-tiles--overlap' : 'mt-6 lg:mt-10')}>
        {tiles.map((tile) => (tile.state === 'active' ? <ActiveTile key={tile.id} tile={tile} /> : <SoonTile key={tile.id} tile={tile} />))}
      </ul>
    </section>
  )
}
