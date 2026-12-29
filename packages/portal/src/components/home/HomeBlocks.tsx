import type { HomeBlock, HomeFeed } from '@gaido/api-client/api/types/home'
import HomeAboutBlock from './HomeAboutBlock'
import HomeAudienceBlock from './HomeAudienceBlock'
import HomeCollectionBlock from './HomeCollectionBlock'
import HomeFaqBlock from './HomeFaqBlock'
import HomeHeroBlock from './HomeHeroBlock'
import HomeJoinBlock from './HomeJoinBlock'
import HomeQuoteBlock from './HomeQuoteBlock'
import HomeReviewsBlock from './HomeReviewsBlock'
import HomeTilesBlock from './HomeTilesBlock'

type Props = {
  blocks: HomeBlock[]
  /** Записи підбірок і відгуки; без них ці блоки ховаються. */
  feed?: HomeFeed
  /** Стрічка ще вантажиться: під неї тримається місце. */
  feedLoading?: boolean
}

/**
 * Блоки головної в порядку масиву. Нічого не завантажує, тому годиться і для сторінки, і для
 * передперегляду в адмінці. id блока стає якорем (#about).
 */
export default function HomeBlocks({ blocks, feed, feedLoading = false }: Props) {
  return blocks.map((block, index) => {
    switch (block.type) {
      case 'hero':
        return <HomeHeroBlock key={block.id} id={block.id} data={block.data} first={index === 0} overlapped={blocks[index + 1]?.type === 'tiles'} />
      case 'tiles':
        return <HomeTilesBlock key={block.id} id={block.id} data={block.data} overlap={blocks[index - 1]?.type === 'hero'} />
      case 'about':
        return <HomeAboutBlock key={block.id} id={block.id} data={block.data} />
      case 'quote':
        return <HomeQuoteBlock key={block.id} id={block.id} data={block.data} />
      case 'audience':
        return <HomeAudienceBlock key={block.id} id={block.id} data={block.data} />
      case 'collection':
        return <HomeCollectionBlock key={block.id} id={block.id} data={block.data} loading={feedLoading} collection={feed?.collections.find((c) => c.id === block.id)} />
      case 'reviews':
        return <HomeReviewsBlock key={block.id} id={block.id} data={block.data} loading={feedLoading} reviews={feed?.reviews?.id === block.id ? feed.reviews : null} />
      case 'join':
        return <HomeJoinBlock key={block.id} id={block.id} data={block.data} />
      case 'faq':
        return <HomeFaqBlock key={block.id} id={block.id} data={block.data} />
    }
  })
}
