import { useId, useState } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { catalogApi, type FooterContent } from '@gaido/api-client/api/client'
import { cn } from '@gaido/ui-primitives/cn'
import FooterSocial from '@gaido/ui-primitives/FooterSocial'
import BrandLogo from './BrandLogo'
import ServiceIcon from './home/ServiceIcon'
import { SITE_NAME, SITE_TAGLINE } from '@gaido/site-urls/brand'
import { guidesUrl, portalUrl, transportUrl } from '@gaido/site-urls/site'

// Підтримка видима завжди, навіть якщо в налаштуваннях поля порожні (як у /vezu/).
const SUPPORT_EMAIL = 'helpgaido@gmail.com'
const SUPPORT_TELEGRAM = 'gaido_ua_bot'

const supportLink = 'vezu-focus inline-flex min-h-11 items-center rounded-md text-sm text-teal-deep hover:underline'
const columnLink = 'vezu-focus flex min-h-11 items-center rounded-md text-sm text-[#39464a] hover:underline'
const bottomLink = 'vezu-focus inline-flex min-h-11 min-w-11 items-center rounded-md hover:underline'
const columnTitle = 'font-display text-[13px] font-medium uppercase leading-tight text-ink min-[1181px]:text-sm'

export default function DiscoverFooter() {
  const { data } = useQuery({
    queryKey: ['site'],
    queryFn: () => catalogApi.site(),
    staleTime: 60_000,
  })
  const footer = data?.footer_services
  const telegram = footer?.telegram?.replace(/^@/, '') || SUPPORT_TELEGRAM
  const email = footer?.email || SUPPORT_EMAIL

  return (
    <footer className="pb-5 pt-8">
      <div className="container-site">
        <div className="grid gap-x-7 gap-y-4 rounded-[26px] border border-frame bg-surface px-4.5 pb-3 pt-5 min-[651px]:grid-cols-2 min-[651px]:px-7.5 min-[651px]:pt-6 min-[961px]:grid-cols-[1.45fr_1fr_1fr_1fr]">
          <div className="min-w-0">
            <BrandLogo showTagline lazy className="vezu-focus rounded-md" />
            {/* Типовий опис повторює гасло під логотипом. */}
            {footer?.description && footer.description !== SITE_TAGLINE && (
              <p className="mt-2.5 max-w-xs text-sm leading-snug text-muted">{footer.description}</p>
            )}
            <p className="mt-4 text-sm font-medium text-ink">Технічна підтримка Gaido UA</p>
            <div className="flex flex-wrap gap-x-4">
              <a href={`mailto:${email}`} className={supportLink}>{email}</a>
              <a href={`https://t.me/${telegram}`} target="_blank" rel="noopener noreferrer" className={supportLink}>
                Telegram
              </a>
            </div>
            {footer?.phone && (
              <a href={`tel:${footer.phone.replace(/\s/g, '')}`} className={supportLink}>{footer.phone}</a>
            )}
          </div>

          {(footer?.columns ?? []).map((column) => (
            <FooterColumn key={column.title} column={column} />
          ))}

          <div className="col-span-full flex flex-wrap items-center gap-x-5 gap-y-1 border-t border-divider pt-3 text-sm text-muted">
            <a href={portalUrl('/')} className={bottomLink}>Головна</a>
            <a href={guidesUrl('/')} className={bottomLink}>Екскурсії</a>
            <a href={transportUrl('/')} className={bottomLink}>Перевезення</a>
            <FooterSocial className="[&_a]:h-11 [&_a]:w-11" />
            <p className="w-full text-xs text-muted min-[651px]:ml-auto min-[651px]:w-auto">
              © {new Date().getFullYear()} {footer?.copyright || SITE_NAME}
            </p>
          </div>
        </div>
      </div>
    </footer>
  )
}

/** До 650 px група згортається, на ширших екранах посилання видно завжди. */
function FooterColumn({ column }: { column: FooterContent['columns'][number] }) {
  const [open, setOpen] = useState(false)
  const listId = useId()

  return (
    <div className="min-w-0 border-t border-divider min-[651px]:border-0">
      <h2>
        <button
          type="button"
          aria-expanded={open}
          aria-controls={listId}
          onClick={() => setOpen((v) => !v)}
          className={cn(columnTitle, 'vezu-focus flex min-h-11 w-full items-center justify-between gap-3 rounded-md text-left min-[651px]:hidden')}
        >
          {column.title}
          <ServiceIcon name="chevron" className={cn('h-4.5 w-4.5 text-teal-deep', open ? '-rotate-90' : 'rotate-90')} />
        </button>
        <span className={cn(columnTitle, 'hidden min-h-11 items-center min-[651px]:flex')}>{column.title}</span>
      </h2>
      <ul id={listId} className={cn('min-[651px]:block', !open && 'hidden')}>
        {column.links.map((link) => (
          <li key={link.label}>
            {link.url.startsWith('http') ? (
              <a href={link.url} target="_blank" rel="noopener noreferrer" className={columnLink}>{link.label}</a>
            ) : (
              <Link to={link.url} className={columnLink}>{link.label}</Link>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}
