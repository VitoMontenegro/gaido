import type { HomeBlockData } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'

export default function HomeQuoteBlock({ id, data }: { id?: string; data: HomeBlockData['quote'] }) {
  return (
    <section id={id} className="home-anchor bg-surface py-4 lg:py-6">
      <div className="container-site">
        <blockquote className={cn('card-flat px-5 py-7 text-center lg:px-10 lg:py-9', HOME_BACKGROUND[data.background])}>
          <p className="mx-auto max-w-3xl whitespace-pre-line text-balance text-lg font-semibold leading-snug lg:text-[22px]">{data.text}</p>
        </blockquote>
      </div>
    </section>
  )
}
