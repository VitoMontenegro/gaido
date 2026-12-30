import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { homeAdminApi } from '@gaido/api-client/api/home'
import { queryKeys } from '@gaido/api-client/api/queryKeys'
import type { BannerPage, HomeDraft } from '@gaido/api-client/api/types/home'
import { blockName } from '../../lib/homeEditor'
import HomeBlocks from '../home/HomeBlocks'
import PortalFooter from '../PortalFooter'
import PortalHeader from '../PortalHeader'
import PreviewFrame from './PreviewFrame'

const SCREENS = {
  phone: { label: 'Телефон', width: 390, height: 844 },
  desktop: { label: 'Компʼютер', width: 1440, height: 900 },
}

/** Збережена чернетка очима відвідувача: ті самі компоненти, що й на сайті. */
export default function HomePreview({ page, draft }: { page: BannerPage; draft: HomeDraft }) {
  const [screen, setScreen] = useState<keyof typeof SCREENS>('phone')
  const { data: feed, isPending, isError } = useQuery({
    queryKey: queryKeys.adminHomeFeed(draft.revision),
    queryFn: homeAdminApi.feed,
    staleTime: 30_000,
    enabled: page === 'home',
  })
  const first = draft.preview.blocks[0]
  const banner = page !== 'home' && first?.type === 'hero' ? { page, image: first.data.image } : undefined
  const { label, width, height } = SCREENS[screen]
  const empty = feed?.collections.filter((c) => !c.failed && c.items.length === 0).map((c) => blockName(c.id)) ?? []
  const failed = feed?.collections.filter((c) => c.failed).map((c) => blockName(c.id)) ?? []
  if (feed?.reviews && feed.reviews.items.length === 0) (feed.reviews.failed ? failed : empty).push(blockName(feed.reviews.id))

  return (
    <section className="space-y-4" aria-label="Передперегляд">
      <div className="flex flex-wrap gap-2" role="group" aria-label="Екран">
        {(Object.keys(SCREENS) as (keyof typeof SCREENS)[]).map((key) => (
          <button key={key} type="button" className={key === screen ? 'btn-primary' : 'btn-secondary'} aria-pressed={key === screen} onClick={() => setScreen(key)}>
            {SCREENS[key].label}
          </button>
        ))}
      </div>
      {isError && <p className="text-sm text-red-700">Не вдалося завантажити записи каталогів, тому підбірок і відгуків тут немає.</p>}
      {failed.length > 0 && <p className="text-sm text-red-700">Джерело не відповіло: {failed.join(', ')}.</p>}
      {empty.length > 0 && <p className="text-sm text-muted">Немає записів, тому не показуються: {empty.join(', ')}.</p>}
      <PreviewFrame banner={banner} key={screen} width={width} height={height} title={`Передперегляд: ${label.toLowerCase()}`}>
        <PortalHeader preview={draft.preview} />
        <main>
          <HomeBlocks blocks={draft.preview.blocks} feed={feed} feedLoading={isPending} />
        </main>
        <PortalFooter footer={draft.preview.footer} />
      </PreviewFrame>
    </section>
  )
}
