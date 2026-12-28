import { Link } from 'react-router-dom'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../components/catalog/focusRing'
import { CATALOG_PATH } from '../lib/catalogUrl'
import { Seo } from '../lib/seo'

export default function NotFoundPage() {
  return (
    <>
      <Seo title={pageTitle('Сторінку не знайдено')} noIndex />
      <div className="container-site py-16 text-center md:py-24">
        <h1 className="section-title">Сторінку не знайдено</h1>
        <p className="mx-auto mt-3 max-w-md text-muted">
          Можливо, посилання застаріло або в адресі є помилка. Перегляньте каталог — там усі категорії та міста.
        </p>
        <Link to={CATALOG_PATH} className={cn('btn-primary mt-8 px-5', FOCUS_RING)}>
          До каталогу
        </Link>
      </div>
    </>
  )
}
