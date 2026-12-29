import type { HomeBlockData } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import HomePicture from './HomePicture'

type Props = {
  id?: string
  data: HomeBlockData['hero']
  /** Перший блок сторінки: на компʼютері фото лежить під прозорою шапкою. */
  first?: boolean
  /** Наступний блок — плитки, вони заходять на банер. */
  overlapped?: boolean
}

export default function HomeHeroBlock({ id, data, first = true, overlapped = false }: Props) {
  return (
    <section id={id} className={cn('portal-hero', first && 'portal-hero--first', overlapped && 'portal-hero--overlapped')}>
      <div className="portal-hero__media">
        <HomePicture image={data.image} priority />
      </div>
      <div className="portal-hero__shade" aria-hidden />
      <div className="container-site">
        <div className="portal-hero__copy">
          {data.eyebrow && <p className="text-sm font-medium text-white/90 lg:text-[17px]">{data.eyebrow}</p>}
          <h1 className="portal-hero__title">{data.title}</h1>
          {data.text && <p className="mt-3 whitespace-pre-line text-base leading-[1.45] lg:text-[17px]">{data.text}</p>}
        </div>
      </div>
    </section>
  )
}
