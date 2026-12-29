import { ClientShell } from '../../src/components/ClientShell'
import { CrawlBody } from '../../src/components/CrawlBody'
import { JsonLd } from '../../src/components/JsonLd'
import { LcpPreload } from '../../src/components/LcpFrame'
import { SeoHead } from '../../src/components/SeoHead'
import { fetchHomeHero } from '../../src/lib/homeHero'
import { fetchPageMeta, pathnameFromSlug } from '../../src/lib/pageMeta'

type Props = { params: Promise<{ slug?: string[] }> }

export const revalidate = 60

const PRIVATE_PATH = /(?:^|\/)(login|register|forgot-password|reset-password|account|admin|moderator|downloads|favorites)(?:\/|$)/

function isPrivatePath(pathname: string) {
  return PRIVATE_PATH.test(pathname)
}

export default async function CatchAllPage({ params }: Props) {
  const { slug } = await params
  const pathname = pathnameFromSlug(slug)
  const [meta, homeHero] = await Promise.all([fetchPageMeta(pathname), pathname === '/' ? fetchHomeHero() : null])
  const noIndex = meta.found === false || Boolean(meta.no_index) || isPrivatePath(pathname)
  const collapsibleFaq = pathname === '/vezu'

  return (
    <>
      <SeoHead meta={meta} noIndex={noIndex} />
      <LcpPreload pathname={pathname} homeHero={homeHero} />
      {noIndex ? null : <JsonLd blocks={meta.json_ld} />}
      <div id="root">
        <ClientShell
          pathname={pathname}
          fallback={<CrawlBody body={meta.crawl_body} noIndex={noIndex} collapsibleFaq={collapsibleFaq} visible />}
        >
          <CrawlBody body={meta.crawl_body} noIndex={noIndex} collapsibleFaq={collapsibleFaq} />
        </ClientShell>
      </div>
    </>
  )
}
