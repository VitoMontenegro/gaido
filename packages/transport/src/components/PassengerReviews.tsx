import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { transportApi } from '@gaido/api-client/api/transport'
import Carousel from '@gaido/ui-primitives/Carousel'
import HomeIcon from './HomeIcon'
import ReviewCard from './ReviewCard'

/** Блок на головній: без опублікованих відгуків (і поки вони не завантажені) його немає зовсім. */
export default function PassengerReviews() {
  const { data } = useQuery({
    queryKey: ['transport-reviews', 'home'],
    queryFn: () => transportApi.reviews({ limit: 6 }),
  })
  if (!data?.items.length) return null

  return (
    <section aria-labelledby="passenger-reviews" className="grid grid-cols-[minmax(0,1fr)] items-center gap-2.5 min-[651px]:grid-cols-[minmax(0,1fr)_auto] min-[651px]:gap-3.5">
      <h2 id="passenger-reviews" className="vezu-heading min-[651px]:row-start-1">Відгуки пасажирів</h2>
      <Carousel
        items={data.items}
        label="Відгуки пасажирів"
        controlsClassName="row-start-3 min-[651px]:col-start-2 min-[651px]:row-start-1"
        listClassName="row-start-2 min-[651px]:col-span-2"
        renderItem={(review, i) => <ReviewCard review={review} index={i} />}
      />
      <Link to="/reviews" className="vezu-btn vezu-btn--outline row-start-4 min-[651px]:col-span-2 min-[651px]:row-start-3 min-[651px]:mt-1.5 min-[651px]:justify-self-center">
        Почитати всі відгуки
        <HomeIcon name="arrow" />
      </Link>
    </section>
  )
}
