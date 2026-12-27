import { useQuery } from '@tanstack/react-query'
import { seoApi } from '@gaido/api-client/api/seo'
import { servicesUrl } from '@gaido/site-urls/site'

/** Заголовок, опис, H1 і розмітка сторінки розділу — ті самі, що в серверному HTML. */
export function usePageMeta(path: string, enabled = true) {
  const url = servicesUrl(path)
  return useQuery({
    queryKey: ['seo-page-meta', url],
    queryFn: () => seoApi.pageMeta(url, window.location.hostname),
    enabled,
    refetchOnMount: 'always',
  })
}
