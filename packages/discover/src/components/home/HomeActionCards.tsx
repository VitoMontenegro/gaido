import { Link } from 'react-router-dom'
import { FORUM_PATH } from '../../lib/classifieds'
import ServiceIcon, { type ServiceIconName } from './ServiceIcon'

const CARDS: { to: string; icon: ServiceIconName; title: string; text: string }[] = [
  { to: '/vakansii', icon: 'jobs', title: 'Вакансії', text: 'Вакансії від українських роботодавців' },
  { to: FORUM_PATH, icon: 'forum', title: 'Форум', text: 'Шукаю, подарую, куплю' },
]

export default function HomeActionCards() {
  return (
    <ul className="grid gap-3 min-[651px]:grid-cols-2 min-[851px]:gap-6">
      {CARDS.map((card) => (
        <li key={card.to}>
          <Link
            to={card.to}
            className="vezu-focus flex h-full items-center gap-3 rounded-[18px] border border-[#192c35]/6 bg-surface p-4 text-ink no-underline shadow-[0_6px_24px_rgba(19,58,73,0.06)] transition hover:border-[#0c9991] min-[851px]:gap-4 min-[851px]:px-6 min-[851px]:py-5"
          >
            <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-[#e3f8f5] text-[#009d95] min-[1051px]:h-14 min-[1051px]:w-14">
              <ServiceIcon name={card.icon} className="min-[1051px]:h-8 min-[1051px]:w-8" />
            </span>
            <span className="min-w-0 flex-1">
              <h2 className="vezu-heading">{card.title}</h2>
              <span className="mt-1 block text-[15px] leading-[1.3] text-[#4d595e] min-[851px]:text-[17px]">{card.text}</span>
            </span>
            <ServiceIcon name="chevron" className="h-5 w-5" />
          </Link>
        </li>
      ))}
    </ul>
  )
}
