import { useId, useState } from 'react'
import type { HomeBlockData, HomeFaqItem } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { HOME_BACKGROUND } from './background'

function Item({ item }: { item: HomeFaqItem }) {
  const [open, setOpen] = useState(false)
  const panelId = useId()
  return (
    <li className="border-b border-divider">
      <h3 className="font-sans text-base font-medium normal-case leading-snug md:text-lg">
        <button
          type="button"
          className="-mx-2 flex min-h-14 w-[calc(100%+1rem)] items-center justify-between gap-4 rounded-lg px-2 py-4 text-left transition-colors hover:bg-tint focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-teal-deep md:py-5"
          aria-expanded={open}
          aria-controls={panelId}
          onClick={() => setOpen((v) => !v)}
        >
          <span className="min-w-0 [overflow-wrap:anywhere]">{item.question}</span>
          <span className={cn('shrink-0 text-2xl leading-none text-teal-deep transition-transform motion-reduce:transition-none', open && 'rotate-45')} aria-hidden>
            +
          </span>
        </button>
      </h3>
      <p id={panelId} hidden={!open} className="whitespace-pre-line pb-5 text-base leading-relaxed text-muted">
        {item.answer}
      </p>
    </li>
  )
}

export default function HomeFaqBlock({ id, data }: { id?: string; data: HomeBlockData['faq'] }) {
  if (data.items.length === 0) return null
  return (
    <section id={id} className={cn('home-anchor py-8 lg:py-12', HOME_BACKGROUND[data.background])}>
      <div className="container-site">
        <div className="mx-auto max-w-[1020px]">
          <h2 className="section-title md:text-center">{data.title}</h2>
          <ul className="mt-3 md:mt-5">
            {data.items.map((item) => (
              <Item key={item.id} item={item} />
            ))}
          </ul>
        </div>
      </div>
    </section>
  )
}
