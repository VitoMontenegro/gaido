import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { portalUrl } from '@gaido/site-urls/site'
import { cn } from './cn'

export type RegisterRoleOption = {
  to: string
  title: string
  description: string
  bullets: string[]
  /** Фахівець: кнопка залита. Мандрівник, пасажир, користувач — контурна. */
  professional?: boolean
}

/**
 * Попередній крок реєстрації: користувач явно обирає роль,
 * а вже потім бачить відповідну форму.
 */
export default function RegisterRoleChoice({ section, options, children }: {
  section: string
  options: RegisterRoleOption[]
  /** Підказка над картками */
  children?: ReactNode
}) {
  // Адреса, з якої людину відправили входити, має пережити вибір ролі.
  const { state } = useLocation()
  const three = options.length > 2
  return (
    <div className={cn('container-site py-10 sm:py-12', !three && 'max-w-4xl')}>
      <nav aria-label="Розділ" className="mb-2 flex items-center gap-3 text-sm font-medium text-teal-deep">
        <a href={portalUrl('/')} className="hover:underline">Gaido UA</a>
        <span aria-hidden="true">/</span>
        <Link to="/" className="hover:underline">{section}</Link>
      </nav>
      <h1 className="section-title mb-2 max-sm:text-[22px]">Реєстрація на Gaido</h1>
      <p className="mb-6 text-base text-muted">Оберіть, як ви будете користуватися сайтом</p>
      {children}
      <div className={cn('grid gap-4', three ? 'lg:grid-cols-3' : 'sm:grid-cols-2')}>
        {options.map((option) => (
          <div key={option.to} className="card clickable flex flex-col gap-3 sm:p-5">
            <h2 className="font-display text-lg font-bold text-ink">{option.title}</h2>
            <p className="text-base text-muted lg:min-h-12">{option.description}</p>
            <ul className="mb-3 list-disc space-y-1.5 pl-5 text-base text-muted">
              {option.bullets.map((bullet) => (
                <li key={bullet}>{bullet}</li>
              ))}
            </ul>
            <Link
              to={option.to}
              state={state}
              className={cn('clickable-link mt-auto min-h-12 w-full', option.professional ? 'btn-primary' : 'btn-secondary')}
            >
              {option.title}
            </Link>
          </div>
        ))}
      </div>
      <RegisterLoginLink state={state} />
    </div>
  )
}

/** «Уже маєте акаунт? Увійти»: state.from — куди повернути після входу. */
export function RegisterLoginLink({ state }: { state?: unknown }) {
  return (
    <p className="mt-6 text-center text-base text-muted">
      Уже маєте акаунт?{' '}
      <Link to="/login" state={state} className="inline-flex min-h-11 items-center font-medium text-teal-deep hover:underline">Увійти</Link>
    </p>
  )
}
