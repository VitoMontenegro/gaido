import { ChevronDownIcon } from '@heroicons/react/24/outline'
import { cn } from '@gaido/ui-primitives/cn'
import { sanitizeHtml } from '../../lib/html'

/** Питання й відповіді приходять із Go (crawl_body.faq), щоб збігатися з розміткою FAQPage. */
export default function CatalogFaq({ items }: { items: Array<{ question: string; answer: string }> }) {
  if (items.length === 0) return null
  return (
    <section aria-labelledby="catalog-faq">
      <h2 id="catalog-faq" className="section-title-sm mb-4">Часті запитання</h2>
      <div className="divide-y divide-divider rounded-[28px] border border-divider bg-surface">
        {items.map((item) => (
          <details key={item.question} className="group">
            <summary
              className={cn(
                'flex cursor-pointer list-none items-center justify-between gap-4 rounded-[28px] px-5 py-4 text-base font-medium text-ink md:px-6 [&::-webkit-details-marker]:hidden',
                'focus-visible:outline-solid focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ink',
              )}
            >
              {item.question}
              <ChevronDownIcon className="h-5 w-5 shrink-0 text-teal transition-transform group-open:rotate-180" aria-hidden />
            </summary>
            <div
              className="px-5 pb-5 text-base text-muted md:px-6 [&_a]:underline"
              dangerouslySetInnerHTML={{ __html: sanitizeHtml(item.answer) }}
            />
          </details>
        ))}
      </div>
    </section>
  )
}
