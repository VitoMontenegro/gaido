import { Link } from 'react-router-dom'
import { useHasRole } from '@gaido/api-client/hooks/useAuth'
import { pageTitle } from '@gaido/site-urls/brand'
import HomeActionTiles from '../components/HomeActionTiles'
import HomeHero from '../components/HomeHero'
import HomeIcon from '../components/HomeIcon'
import PassengerReviews from '../components/PassengerReviews'
import PopularDirections from '../components/PopularDirections'
import { Seo } from '../lib/seo'
import { HOME_FAQ } from '../lib/popularRoutes'
import { buildFaqPageJsonLd, buildWebSiteJsonLd } from '../lib/seoTemplates'

function CarrierBanner() {
  const isCarrier = useHasRole('ROLE_CARRIER')

  return (
    <section className="rounded-[20px] bg-[#0e393f] p-5.5 text-white min-[851px]:flex min-[851px]:items-center min-[851px]:gap-4 min-[851px]:px-8.5 min-[851px]:py-7.5">
      <span className="hidden h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-white/7 text-[#72dfd7] min-[851px]:flex">
        <HomeIcon name="route" className="h-8 w-8" />
      </span>
      <div className="min-w-0">
        <h2 className="text-[17px] leading-tight text-white min-[961px]:text-[21px]">Ви перевізник?</h2>
        <p className="mt-3 text-[15px] leading-[1.55] text-[#e0f3f2] min-[851px]:mt-1 min-[851px]:text-base">
          Додайте свій рейс, щоб пасажири могли знайти вас на Gaido UA.
        </p>
      </div>
      <Link
        to={isCarrier ? '/account/rides' : '/register/driver'}
        className="vezu-btn vezu-btn--light mt-4.5 w-full min-[851px]:ml-auto min-[851px]:mt-0 min-[851px]:w-auto"
      >
        <HomeIcon name={isCarrier ? 'van' : 'plus'} />
        {isCarrier ? 'Мої рейси' : 'Стати перевізником'}
      </Link>
    </section>
  )
}

function Faq() {
  return (
    <section aria-labelledby="home-faq">
      <h2 id="home-faq" className="vezu-heading">Часті питання</h2>
      <div className="mt-3.5 rounded-[19px] bg-surface px-4 py-0.5 shadow-[0_4px_18px_rgba(19,58,73,0.04)] min-[651px]:px-6.5">
        {HOME_FAQ.map((item) => (
          <details key={item.question} className="group border-t border-[#e7eeee] first:border-t-0">
            <summary className="vezu-focus flex focus-visible:outline-offset-0 min-h-11.5 cursor-pointer list-none items-center justify-between gap-3 rounded-md py-2 text-[15px] font-medium leading-[1.4] text-ink min-[651px]:text-base [&::-webkit-details-marker]:hidden">
              {item.question}
              <HomeIcon name="chevron" className="h-4.5 w-4.5 rotate-90 text-teal-deep transition-transform group-open:-rotate-90 motion-reduce:transition-none" />
            </summary>
            <p className="max-w-[88ch] pb-3 text-[15px] leading-normal text-[#4d595e]">{item.answer}</p>
          </details>
        ))}
      </div>
    </section>
  )
}

export default function HomePage() {
  return (
    <>
      <Seo
        title={pageTitle('Міжнародні перевезення')}
        description="Міжнародні перевезення для українців: знайдіть перевізника на Gaido UA або придбайте квиток на автобус на сайті партнера TicketsClub."
        path="/"
        jsonLd={[buildWebSiteJsonLd(), buildFaqPageJsonLd(HOME_FAQ)]}
      />
      <HomeHero />

      <div className="container-site relative z-10 -mt-[4vw] space-y-8 min-[851px]:-mt-[3vw] min-[961px]:space-y-12">
        <HomeActionTiles />
        <PopularDirections />
        <PassengerReviews />
        <CarrierBanner />
        <Faq />
      </div>
    </>
  )
}
