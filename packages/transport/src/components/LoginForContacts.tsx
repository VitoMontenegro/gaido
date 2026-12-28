import { Link, useLocation } from 'react-router-dom'

/** Гість не бачить контактів перевізника; після входу повертається на ту саму сторінку. */
export default function LoginForContacts({ className }: { className?: string }) {
  const { pathname, search, hash } = useLocation()
  return (
    <Link to="/login" state={{ from: `${pathname}${search}${hash}` }} className={`inline-block min-h-11 py-2.5 ${className ?? ''}`}>
      Увійти, щоб побачити контакти
    </Link>
  )
}
