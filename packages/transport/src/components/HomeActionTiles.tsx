import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import HomeIcon from './HomeIcon'

const TICKETS_URL = 'https://ticketsclub.com.ua/?ref=svit_gaido'

function Tile({ icon, title, text, brief, children }: { icon: 'van' | 'ticket'; title: string; text: string; brief: string; children: ReactNode }) {
  return (
    <article className="grid grid-cols-[44px_minmax(0,1fr)] gap-x-3 gap-y-1 rounded-[18px] border border-[#192c35]/6 bg-surface p-4 shadow-[0_6px_24px_rgba(19,58,73,0.06)] min-[851px]:grid-cols-[auto_minmax(0,1fr)] min-[851px]:grid-rows-[auto_1fr_auto] min-[851px]:gap-x-4 min-[851px]:gap-y-0 min-[851px]:rounded-3xl min-[851px]:p-6 min-[1051px]:p-8">
      <span className="row-span-2 flex h-11 w-11 items-center justify-center self-center rounded-2xl bg-[#e3f8f5] text-[#009d95] min-[851px]:row-span-1 min-[1051px]:h-14 min-[1051px]:w-14">
        <HomeIcon name={icon} className="h-6.5 w-6.5 min-[1051px]:h-8 min-[1051px]:w-8" />
      </span>
      <h2 className="self-end text-[clamp(12px,4vw,20px)] leading-[1.13] tracking-[-0.035em] min-[851px]:self-center min-[851px]:text-[clamp(16px,1.57vw,26px)]">
        {title}
      </h2>
      <p className="text-[15px] leading-[1.3] text-[#4d595e] min-[851px]:hidden">{brief}</p>
      <p className="col-span-2 mb-6.5 mt-4.5 hidden max-w-[52ch] text-[17px] leading-[1.55] text-[#4d595e] min-[851px]:block">{text}</p>
      <div className="col-span-2 mt-2.5 min-[851px]:mt-0">{children}</div>
    </article>
  )
}

export default function HomeActionTiles() {
  return (
    <div className="grid gap-3 min-[851px]:grid-cols-2 min-[851px]:gap-6">
      <Tile
        icon="van"
        title="Перевізники"
        text="Перевізники самі додають рейси на Gaido UA. Знайдіть поїздку за маршрутом і домовтеся з перевізником напряму."
        brief="Маршрути і контакти"
      >
        <Link to="/search" className="vezu-btn vezu-btn--primary w-full">
          <HomeIcon name="search" />
          Знайти перевізника
        </Link>
      </Tile>
      <Tile
        icon="ticket"
        title="Автобусні квитки"
        text="Порівняйте розклад і ціни на автобусні рейси. Квитки можна придбати на сайті партнера TicketsClub."
        brief="Придбати квитки"
      >
        <a href={TICKETS_URL} target="_blank" rel="sponsored noopener" className="vezu-btn vezu-btn--outline w-full">
          Перейти на TicketsClub
          <span className="sr-only"> (відкриється в новій вкладці)</span>
          <HomeIcon name="external" />
        </a>
      </Tile>
    </div>
  )
}
