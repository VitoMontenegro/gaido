import type { HomeBlockData } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'
import HomeBlockIcon from './HomeBlockIcon'

export default function HomeAudienceBlock({ id, data }: { id?: string; data: HomeBlockData['audience'] }) {
  return (
    <section id={id} className={cn('home-anchor py-8 lg:py-12', HOME_BACKGROUND[data.background])}>
      <div className="container-site">
        <h2 className="section-title">{data.title}</h2>
        <ul className="mt-5 grid gap-3 sm:grid-cols-2 sm:gap-4 xl:grid-cols-4">
          {data.items.map((item) => (
            <li key={item.id} className="card">
              <HomeBlockIcon name={item.icon} className="h-7 w-7" />
              <h3 className="mt-3 font-sans text-lg font-semibold normal-case leading-tight">{item.title}</h3>
              <p className="mt-2 whitespace-pre-line text-base leading-snug">{item.text}</p>
            </li>
          ))}
        </ul>
        {data.note && (
          <p className="mt-6 whitespace-pre-line text-base leading-normal">
            {data.note_title && <strong className="font-semibold">{data.note_title} </strong>}
            {data.note}
          </p>
        )}
      </div>
    </section>
  )
}
