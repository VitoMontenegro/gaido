import type { HomeBlockData } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { homeImageSources } from '@gaido/ui-primitives/homeImage'
import { HOME_BACKGROUND } from './background'
import HomePicture from './HomePicture'

export default function HomeAboutBlock({ id, data }: { id?: string; data: HomeBlockData['about'] }) {
  const hasPhoto = homeImageSources(data.image) !== null
  return (
    <section id={id} className={cn('home-anchor py-8 lg:py-12', HOME_BACKGROUND[data.background])}>
      <div className={cn('container-site grid gap-x-9 gap-y-5', hasPhoto && 'lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:grid-rows-[auto_1fr]')}>
        <div className={cn(hasPhoto && 'lg:col-start-2')}>
          {data.eyebrow && <p className="text-sm font-semibold uppercase text-teal-deep">{data.eyebrow}</p>}
          <h2 className="mt-1.5 text-2xl font-bold leading-[1.15] lg:text-[34px]">{data.title}</h2>
        </div>
        {hasPhoto && (
          <div className="preview aspect-5/4 self-start lg:col-start-1 lg:row-span-2 lg:row-start-1">
            <HomePicture image={data.image} />
          </div>
        )}
        <div className={cn('space-y-3.5 whitespace-pre-line text-base leading-normal', hasPhoto && 'lg:col-start-2')}>
          {data.lead && <p className="text-lg font-semibold leading-snug">{data.lead}</p>}
          {data.paragraphs.map((text, i) => (
            <p key={i}>{text}</p>
          ))}
          {data.mission && (
            <p>
              {data.mission_title && <><strong className="font-semibold">{data.mission_title}</strong> — </>}
              {data.mission}
            </p>
          )}
        </div>
      </div>
    </section>
  )
}
