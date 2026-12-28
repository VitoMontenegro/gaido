import { Link } from 'react-router-dom'
import type { ServiceReview } from '@gaido/api-client/api/types/discover'
import Carousel from '@gaido/ui-primitives/Carousel'
import ServiceReviewCard from '../reviews/ServiceReviewCard'
import ServiceIcon from './ServiceIcon'

/** Блок на головній: без опублікованих відгуків його немає зовсім. */
export default function CommunityReviews({ items }: { items: ServiceReview[] }) {
  if (items.length === 0) return null

  return (
    <section aria-labelledby="home-reviews" className="grid grid-cols-[minmax(0,1fr)] gap-3">
      <div className="flex flex-wrap items-center justify-between gap-x-4">
        <h2 id="home-reviews" className="vezu-heading">Відгуки спільноти</h2>
        <Link
          to="/vidhuky"
          className="vezu-focus inline-flex min-h-11 items-center gap-2 rounded font-medium text-teal-deep no-underline hover:underline"
        >
          Усі відгуки
          <ServiceIcon name="arrow" className="h-4.5 w-4.5" />
        </Link>
      </div>
      <Carousel
        items={items}
        label="Відгуки спільноти"
        controlsClassName="row-start-3"
        listClassName="row-start-2"
        renderItem={(review, i) => <ServiceReviewCard review={review} index={i} />}
      />
    </section>
  )
}
