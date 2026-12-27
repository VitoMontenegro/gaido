import { Link } from 'react-router-dom'
import { pageTitle } from '@gaido/site-urls/brand'
import { cn } from '@gaido/ui-primitives/cn'
import { FOCUS_RING } from '../components/catalog/focusRing'
import { FORUM_PATH } from '../lib/classifieds'
import { Seo } from '../lib/seo'

type Props = { title?: string; text?: string }

export default function ForumNotFoundPage({
  title = 'Сторінку не знайдено',
  text = 'Можливо, посилання застаріло або в адресі є помилка.',
}: Props) {
  return (
    <>
      <Seo title={pageTitle(title)} noIndex />
      <div className="container-site py-16 text-center md:py-24">
        <h1 className="section-title">{title}</h1>
        <p className="mx-auto mt-3 max-w-md text-muted">{text}</p>
        <Link to={FORUM_PATH} className={cn('btn-primary mt-8 px-5', FOCUS_RING)}>Усі оголошення</Link>
      </div>
    </>
  )
}
