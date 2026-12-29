import type { HomeBlockData } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'
import HomeLinkTo from './HomeLinkTo'

export default function HomeJoinBlock({ id, data }: { id?: string; data: HomeBlockData['join'] }) {
  if (data.items.length === 0) return null
  return (
    <section id={id} className="home-anchor bg-surface py-6 lg:py-12">
      <div className="container-site">
        <div className={cn('card-flat px-5 py-6 lg:px-10 lg:py-10', HOME_BACKGROUND[data.background])}>
          <h2 className="section-title text-[clamp(20px,6.4vw,28px)]">{data.title}</h2>
          {data.text && <p className="mt-2 whitespace-pre-line text-base leading-normal">{data.text}</p>}
          <ul className="mt-5 grid gap-3 sm:grid-cols-2 sm:[&>li:last-child:nth-child(odd)]:col-span-2 lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none lg:gap-4 lg:[&>li:last-child]:col-span-1!">
            {data.items.map((item) => (
              <li key={item.id} className="flex min-w-0">
                <HomeLinkTo url={item.url} className="btn-secondary min-h-12 w-full justify-between gap-3 px-3.5 py-2 text-left font-semibold">
                  <span className="min-w-0 [overflow-wrap:anywhere]">{item.label}</span>
                  <span aria-hidden>→</span>
                </HomeLinkTo>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </section>
  )
}
