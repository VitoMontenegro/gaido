import { Link, useLocation } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'
import { rememberReturn } from '../../lib/returnTo'
import { FOCUS_RING } from '../catalog/focusRing'
import Modal from './Modal'

/** Гостю пропонуємо увійти й після входу повертаємо на ту саму сторінку. */
export default function LoginPrompt({ title, text, onClose }: { title: string; text: string; onClose: () => void }) {
  const { pathname, search } = useLocation()
  const remember = () => rememberReturn(pathname + search)

  return (
    <Modal title={title} onClose={onClose}>
      <p className="text-muted">{text} Після входу повернемо вас сюди.</p>
      <div className="flex flex-wrap gap-3">
        <Link to="/login" className={cn('btn-primary px-5 max-sm:w-full', FOCUS_RING)} onClick={remember}>Увійти</Link>
        <Link to="/register" className={cn('btn-secondary px-5 max-sm:w-full', FOCUS_RING)} onClick={remember}>Зареєструватися</Link>
      </div>
    </Modal>
  )
}
