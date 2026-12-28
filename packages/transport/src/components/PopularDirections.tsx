import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { transportApi } from '@gaido/api-client/api/transport'
import type { TransportPopularRoute } from '@gaido/api-client/api/types/transport'
import { formatPriceFrom } from '../lib/priceFormat'
import HomeIcon from './HomeIcon'

const CARD =
  'vezu-focus flex min-h-16 items-center gap-3.5 rounded-[18px] border px-4.5 py-3.5 text-base font-medium shadow-[0_3px_16px_rgba(21,61,71,0.06)] transition min-[651px]:gap-4 min-[1131px]:p-5.5 min-[1131px]:text-lg'

function DirectionCard({ route }: { route: TransportPopularRoute }) {
  const { from, to, prices } = route
  return (
    <Link to={`/routes/${from.slug}/${to.slug}`} className={`${CARD} border-[#173942]/7 bg-surface text-ink hover:border-teal-deep`}>
      {from.country_code && (
        <img
          src={`/flags/${from.country_code.toLowerCase()}.svg`}
          alt=""
          width={36}
          height={27}
          className="h-[27px] w-9 shrink-0 rounded-[5px] object-cover shadow-[0_0_0_1px_rgba(0,0,0,0.08)]"
          loading="lazy"
        />
      )}
      <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">
        <span className="block leading-snug">
          {from.name} <span className="mx-1 text-teal-deep" aria-hidden>→</span>
          <span className="sr-only"> до </span> {to.name}
        </span>
        <span className="mt-1 block text-[15px] leading-snug text-[#00726d] min-[651px]:text-base">
          {prices.length > 0
            ? prices.map((price) => (
                <span key={`${price.currency}-${price.unit}`} className="mr-3 inline-block last:mr-0">
                  {formatPriceFrom(price)}
                </span>
              ))
            : 'Уточнити ціну'}
        </span>
      </span>
      <HomeIcon name="chevron" className="h-4.5 w-4.5 text-[#667677]" />
    </Link>
  )
}

export default function PopularDirections() {
  const { data, isPending } = useQuery({
    queryKey: ['transport-popular-routes'],
    queryFn: () => transportApi.popularRoutes(),
  })

  return (
    <section aria-labelledby="popular-directions">
      <h2 id="popular-directions" className="vezu-heading">Популярні напрямки</h2>
      <div className="mt-4 grid gap-2.5 min-[651px]:grid-cols-2 min-[651px]:gap-4 min-[961px]:mt-5 min-[961px]:grid-cols-3">
        {isPending &&
          Array.from({ length: 5 }, (_, i) => (
            <div key={i} className={`${CARD} border-transparent bg-surface/70 motion-safe:animate-pulse min-[1131px]:min-h-[92px]`} aria-hidden />
          ))}
        {data?.items.map((route) => (
          <DirectionCard key={`${route.from.slug}-${route.to.slug}`} route={route} />
        ))}
        <Link to="/cities" className={`${CARD} border-[#173942]/7 bg-[#e1f7f4] text-[#006b67] hover:border-teal-deep`}>
          <HomeIcon name="route" className="h-6 w-6" />
          <span className="flex-1">Усі напрямки</span>
          <HomeIcon name="arrow" className="h-6 w-6" />
        </Link>
      </div>
    </section>
  )
}
