import type { HomeBlockData, HomeFeedCollection, HomeRouteCard } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { formatDays, formatPriceFrom } from '../../lib/homeFeed'
import HomeFeedCard from './HomeFeedCard'
import HomeLinkTo from './HomeLinkTo'
import HomeSection, { HomeCardsSkeleton, homeRowColumns } from './HomeSection'

type Props = {
  id?: string
  data: HomeBlockData['collection']
  /** undefined — записів для блока немає (або стрічка не відповіла): блок ховається цілком. */
  collection?: HomeFeedCollection
  loading?: boolean
}

const join = (...parts: string[]) => parts.filter(Boolean).join(' • ')

function routeMedia(type: HomeRouteCard['vehicle_type']) {
  const small = type === 'minibus' || type === 'minivan' || type === 'car'
  return {
    kind: 'icon' as const,
    icon: small ? 'car' : 'bus',
    className: small ? 'bg-amber-100 text-amber-700' : 'bg-linear-to-br from-mint to-sky-100 text-teal-deep',
  }
}

function cards({ source, items }: HomeFeedCollection, label: string, wide: boolean) {
  switch (source) {
    case 'excursions':
      return items.map((item) => (
        <HomeFeedCard key={item.id} wide={wide} url={item.url} title={item.title} meta={item.place} metaIcon="pin"
          footer={formatPriceFrom(item.price) ?? label} media={{ kind: 'photo', image: item.image_url, icon: 'compass' }} />
      ))
    case 'tours':
      return items.map((item) => (
        <HomeFeedCard key={item.id} wide={wide} url={item.url} title={item.title} meta={join(item.place, formatDays(item.duration_days))} metaIcon="pin"
          footer={formatPriceFrom(item.price) ?? label} media={{ kind: 'photo', image: item.image_url, icon: 'compass' }} />
      ))
    case 'routes':
      return items.map((item) => (
        <HomeFeedCard key={item.id} wide={wide} url={item.url} title={item.title} meta={item.carrier} metaIcon="bus"
          footer={item.vehicle_label || 'Транспорт уточнюйте'} media={routeMedia(item.vehicle_type)} />
      ))
    case 'specialists':
      return items.map((item) => (
        <HomeFeedCard key={item.id} wide={wide} url={item.url} title={join(item.name, item.specialization)} meta={item.place} metaIcon="pin"
          footer={label} media={{ kind: 'photo', image: item.image_url, icon: 'briefcase' }} />
      ))
  }
}

export default function HomeCollectionBlock({ id, data, collection, loading = false }: Props) {
  if (!loading && !collection?.items.length) return null
  const count = collection?.items.length ?? Math.min(data.limit, 3)
  return (
    <HomeSection
      id={id}
      title={data.title}
      background={data.background}
      busy={loading}
      action={
        data.all_url && data.all_label ? (
          // Однакові «Усі» екранний читач розрізняє за назвою блока.
          <HomeLinkTo url={data.all_url} className="link-more min-h-11 shrink-0" aria-label={`${data.all_label}: ${data.title}`}>
            {data.all_label} <span aria-hidden>→</span>
          </HomeLinkTo>
        ) : null
      }
    >
      {collection ? (
        <ul className={cn('grid gap-3 md:gap-6', homeRowColumns(count))}>{cards(collection, data.card_label, count < 3)}</ul>
      ) : (
        <HomeCardsSkeleton count={count} className={data.source === 'routes' ? 'h-32 md:h-60' : 'h-34 md:h-86'} />
      )}
    </HomeSection>
  )
}
