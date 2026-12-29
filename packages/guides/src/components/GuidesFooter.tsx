import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/client'
import FooterSocial from '@gaido/ui-primitives/FooterSocial'
import BrandLogo from './BrandLogo'
import { SITE_NAME } from '@gaido/site-urls/brand'
import { portalUrl, servicesUrl, transportUrl } from '@gaido/site-urls/site'
import { useTelegramBotURL } from '../hooks/useTelegramBotURL'

export default function GuidesFooter() {
  const { data } = useQuery({
    queryKey: ['site'],
    queryFn: () => catalogApi.site(),
    staleTime: 60_000,
  })

  const footer = data?.footer
  const telegramBotURL = useTelegramBotURL()
  const telegramHref =
    telegramBotURL ||
    (footer?.telegram ? `https://t.me/${footer.telegram.replace(/^@/, '')}` : '')

  return (
    <footer className="pb-5 pt-8">
      <div className="container-site">
        <div className="rounded-[28px] border border-frame bg-surface p-7 md:p-9">
          <div className="flex flex-wrap items-start gap-8 md:gap-16">
            <div className="w-full shrink-0 md:w-[312px]">
              <BrandLogo className="mb-5" showTagline />

              {footer?.phone && (
                <>
                  <p className="badge-teal mb-2">Пн–Нд 09:00 – 18:00</p>
                  <a
                    href={`tel:${footer.phone.replace(/\s/g, '')}`}
                    className="link-accent mb-3 block font-display text-lg uppercase"
                  >
                    {footer.phone}
                  </a>
                </>
              )}

              {footer?.email && (
                <a href={`mailto:${footer.email}`} className="mb-3 block text-base text-ink-soft underline transition hover:text-muted">
                  {footer.email}
                </a>
              )}

              {telegramHref && (
                <a
                  href={telegramHref}
                  target="_blank"
                  rel="noreferrer"
                  className="mb-3 block text-base text-ink-soft underline transition hover:text-muted"
                >
                  Telegram
                </a>
              )}

              {footer?.description && (
                <p className="mt-2 max-w-sm whitespace-pre-line text-sm leading-relaxed text-muted">{footer.description}</p>
              )}
            </div>

            {(() => {
              const baseCols = footer?.columns ?? []
              const hasOrganizers = baseCols.some((c) => c.title.toLowerCase().includes('організатор'))
              const organizerCol = {
                title: 'Організаторам турів',
                links: [
                  { label: 'Стати організатором туру', url: '/register/organizer' },
                  { label: 'Кабінет організатора', url: '/account/tours' },
                  { label: 'Правила користування платформою', url: '/legal/site-rules' },
                  { label: 'Політика конфіденційності', url: '/legal/privacy' },
                ],
              }
              const cols = hasOrganizers ? baseCols : [...baseCols, organizerCol]
              if (cols.length === 0) return null
              return (
                <div className="grid min-w-0 flex-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
                  {cols.map((col) => (
                    <div key={col.title} className="min-w-0">
                      <p className="mb-3 font-display text-lg font-medium uppercase text-ink">{col.title}</p>
                      <ul className="flex flex-col gap-y-2">
                        {col.links.map((link) => (
                          <li key={link.label}>
                            {link.url.startsWith('http') ? (
                              <a
                                href={link.url}
                                className="text-base text-[#4b4b4b] transition hover:underline"
                                target="_blank"
                                rel="noreferrer"
                              >
                                {link.label}
                              </a>
                            ) : (
                              <Link to={link.url} className="text-base text-[#4b4b4b] transition hover:underline">
                                {link.label}
                              </Link>
                            )}
                          </li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              )
            })()}
          </div>

          <div className="mt-8 flex flex-wrap items-center gap-4 border-t border-divider pt-6 text-sm text-muted">
            <a href={portalUrl('/')} className="hover:underline">Головна</a>
            <a href={transportUrl('/')} className="hover:underline">Перевезення</a>
            <a href={servicesUrl('/')} className="hover:underline">Сервіси</a>
            <a href={portalUrl('/#about')} className="hover:underline">Про проєкт</a>
            <FooterSocial />
            <p className="ml-auto text-xs text-muted-light">© {new Date().getFullYear()} {footer?.copyright ?? SITE_NAME}</p>
          </div>
        </div>
      </div>
    </footer>
  )
}
