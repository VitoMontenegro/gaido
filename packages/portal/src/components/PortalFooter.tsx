import type { HomeFooter, HomeLink } from '@gaido/api-client/api/types/home'
import BrandLogo from './BrandLogo'
import HomeLinkTo from './home/HomeLinkTo'
import { useHomePage } from '../hooks/useHomePage'

const LINK = 'inline-flex min-h-8 items-center rounded-md text-base underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-deep'
const HEADING = 'mb-2 font-sans text-base font-semibold normal-case'

function FooterLink({ link, className = LINK }: { link: HomeLink; className?: string }) {
  return (
    <HomeLinkTo url={link.url} className={`${className} [overflow-wrap:anywhere]`}>
      {link.label}
    </HomeLinkTo>
  )
}

function toTop() {
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  window.scrollTo({ top: 0, behavior: calm ? 'instant' : 'smooth' })
  // Клавіатурна навігація теж має початися згори.
  const main = document.querySelector('main')
  if (!main) return
  main.tabIndex = -1
  main.style.outline = 'none'
  main.focus({ preventScroll: true })
}

/**
 * Підвал із вмісту головної. Поки вміст не прийшов або API не відповів — логотип і копірайт.
 * footer — вміст чернетки для передперегляду в адмінці.
 */
export default function PortalFooter({ footer: draft }: { footer?: HomeFooter } = {}) {
  const { data: home } = useHomePage()
  const footer = draft ?? home?.footer
  const contacts = footer?.contacts
  const hasContacts = Boolean(contacts && (contacts.email || contacts.links.length > 0))

  return (
    <footer className="relative z-10 border-t border-divider bg-surface py-7 lg:py-10">
      <div className="container-site">
        <div className="grid grid-cols-2 gap-x-4 gap-y-7 lg:flex lg:gap-x-10">
          <div className="col-span-2 lg:flex-[1.4]">
            <BrandLogo />
            {footer?.tagline && <p className="mt-2 text-base text-muted">{footer.tagline}</p>}
          </div>
          {footer?.columns.map((column) => (
            <nav key={column.id} aria-label={column.title || 'Посилання'} className="min-w-0 lg:flex-1">
              {column.title && <h2 className={HEADING}>{column.title}</h2>}
              <ul>
                {column.links.map((link) => (
                  <li key={link.id}>
                    <FooterLink link={link} />
                  </li>
                ))}
              </ul>
            </nav>
          ))}
          {contacts && hasContacts && (
            <div className="col-span-2 min-w-0 min-[480px]:col-span-1 lg:flex-1">
              {contacts.title && <h2 className={HEADING}>{contacts.title}</h2>}
              {contacts.email && (
                <a href={`mailto:${contacts.email}`} className={`${LINK} [overflow-wrap:anywhere]`}>
                  {contacts.email}
                </a>
              )}
              <ul className="flex flex-wrap gap-x-5">
                {contacts.links.map((link) => (
                  <li key={link.id}>
                    <FooterLink link={link} />
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
        <div className="mt-7 flex flex-col items-start gap-2 border-t border-divider pt-5 text-sm text-muted md:flex-row md:items-center md:justify-between md:gap-6">
          <p>© {new Date().getFullYear()} {footer?.copyright || 'Gaido UA'}</p>
          {footer && footer.legal.length > 0 && (
            <ul className="flex flex-col md:flex-row md:flex-wrap md:justify-center md:gap-x-6">
              {footer.legal.map((link) => (
                <li key={link.id}>
                  <FooterLink link={link} className="inline-flex min-h-8 items-center rounded-md underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal-deep" />
                </li>
              ))}
            </ul>
          )}
          <button type="button" className="link-more min-h-11 font-semibold" onClick={toTop}>
            {footer?.top_label || 'Нагору'} <span aria-hidden>↑</span>
          </button>
        </div>
      </div>
    </footer>
  )
}
