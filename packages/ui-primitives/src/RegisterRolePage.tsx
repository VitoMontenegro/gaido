import type { ReactNode } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import type { RegisterRole } from '@gaido/api-client/api/auth'
import { getAccessToken } from '@gaido/api-client/api/http'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { RegisterForm } from './AuthForms'
import { RegisterLoginLink } from './RegisterRoleChoice'

/** Сторінки реєстрації — лише для гостей: хто вже увійшов, іде в кабінет обраної ролі. */
export function RegisterGuestOnly({ cabinet, children }: { cabinet: (roles: string[]) => string; children: ReactNode }) {
  const { data: me, isLoading } = useMe()
  if (getAccessToken() && isLoading) {
    return <div className="container-site max-w-md py-12 text-muted">Завантаження…</div>
  }
  if (me) return <Navigate to={cabinet(me.roles)} replace />
  return <>{children}</>
}

/** Форма реєстрації обраної ролі. */
export default function RegisterRolePage({
  role,
  label,
  title,
  step,
  text,
  cabinet,
  loginFrom,
  children,
}: {
  role: RegisterRole
  label: string
  title: string
  /** «Крок 1 з 2: …» для ролей, які далі заповнюють профіль. */
  step?: string
  text: string
  cabinet: (roles: string[]) => string
  /** Кабінет, який відкрити, якщо людина натомість увійде. Без нього діє адреса повернення. */
  loginFrom?: string
  children?: ReactNode
}) {
  const { state } = useLocation()
  return (
    <RegisterGuestOnly cabinet={cabinet}>
      <div className="container-site max-w-md py-12">
        <div className="mb-4 flex items-center justify-between gap-3 rounded-xl border border-frame bg-surface px-4 py-1 text-sm">
          <span>
            Реєстрація як: <span className="font-semibold text-ink">{label}</span>
          </span>
          <Link to="/register" state={state} className="inline-flex min-h-11 items-center text-teal-deep hover:underline">Змінити</Link>
        </div>
        <h1 className="section-title-sm mb-2">{title}</h1>
        {step && <p className="mb-1 text-sm font-medium text-ink">{step}</p>}
        <p className="mb-6 text-sm text-muted">{text}</p>
        {children}
        <RegisterForm role={role} />
        <RegisterLoginLink state={loginFrom ? { from: loginFrom } : state} />
      </div>
    </RegisterGuestOnly>
  )
}
