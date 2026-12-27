import { Link } from 'react-router-dom'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import Breadcrumbs from '../components/Breadcrumbs'
import { FOCUS_RING } from '../components/catalog/focusRing'
import { usePageMeta } from '../hooks/usePageMeta'
import { FORUM_PATH, FORUM_RULES_PATH, NEW_CLASSIFIED_PATH } from '../lib/classifieds'
import { parseJsonLd, Seo } from '../lib/seo'

/** Текст правил — у Go (seo_forum.go): той самий, що в серверному HTML. */
export default function ForumRulesPage() {
  const query = usePageMeta(FORUM_RULES_PATH)
  const meta = query.data
  const body = meta?.crawl_body
  // Розділ без назви — службові посилання для пошуковиків.
  const sections = (body?.sections ?? []).filter((section) => section.title)

  return (
    <>
      {meta ? (
        <Seo
          title={meta.title}
          description={meta.description}
          path={meta.canonical || FORUM_RULES_PATH}
          image={meta.og_image}
          noIndex={meta.no_index}
          jsonLd={parseJsonLd(meta.json_ld)}
        />
      ) : (
        query.isError && <Seo title={pageTitle('Правила форуму')} path={FORUM_RULES_PATH} />
      )}
      <Breadcrumbs schema={false} items={[{ label: 'Форум', to: FORUM_PATH }, { label: 'Правила' }]} />
      <div className="container-site max-w-4xl space-y-8 py-10 md:py-14">
        {body ? (
          <>
            <header>
              <h1 className="section-title">{body.h1}</h1>
              {body.paragraphs?.map((text) => (
                <p key={text} className="mt-3 text-muted">{text}</p>
              ))}
            </header>
            {sections.map((section) => (
              <section key={section.title}>
                <h2 className="section-title-sm mb-3">{section.title}</h2>
                <ul className="list-disc space-y-2 pl-5 text-ink">
                  {section.paragraphs?.map((item) => (
                    <li key={item}>{item}</li>
                  ))}
                </ul>
              </section>
            ))}
          </>
        ) : query.isError ? (
          <div className="space-y-4" role="alert">
            <h1 className="section-title">Правила форуму</h1>
            <p className="text-muted">Не вдалося завантажити правила. Перевірте зʼєднання з інтернетом і спробуйте ще раз.</p>
            <button type="button" className={cn('btn-primary px-5', FOCUS_RING)} onClick={() => void query.refetch()}>
              Спробувати ще раз
            </button>
          </div>
        ) : (
          <div className="h-96 animate-pulse rounded-[28px] bg-sand-100" role="status" aria-label="Завантаження" />
        )}
        <div className="flex flex-wrap gap-3">
          <Link to={NEW_CLASSIFIED_PATH} className={cn('btn-primary px-5', FOCUS_RING)}>Додати оголошення</Link>
          <Link to={FORUM_PATH} className={cn('btn-secondary px-5', FOCUS_RING)}>До оголошень</Link>
        </div>
      </div>
    </>
  )
}
