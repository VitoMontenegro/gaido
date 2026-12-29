import { useEffect } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { setAccessToken } from '@gaido/api-client/api/http'
import ForgotPasswordForm from '@gaido/ui-primitives/ForgotPasswordForm'
import ResetPasswordForm from '@gaido/ui-primitives/ResetPasswordForm'
import { LoginForm } from '@gaido/ui-primitives/AuthForms'
import RegisterRoleChoice from '@gaido/ui-primitives/RegisterRoleChoice'
import RegisterRolePage, { RegisterGuestOnly } from '@gaido/ui-primitives/RegisterRolePage'
import { pageTitle } from '@gaido/site-urls/brand'
import { transportPostLoginUrl } from '@gaido/site-urls/site'
import { Seo } from '../lib/seo'
import { forgetReturn, pendingReturn, rememberReturn } from '../lib/returnTo'

export default function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from
  const fromPath = typeof from === 'string' && from.startsWith('/') && !from.startsWith('//') ? from : undefined

  useEffect(() => {
    if (fromPath) rememberReturn(fromPath)
  }, [fromPath])

  return (
    <>
      <Seo title={pageTitle('Вхід')} path="/login" noIndex />
      <div className="container-site flex min-h-[60vh] max-w-md flex-col justify-center py-12">
        <h1 className="section-title-sm mb-6">Вхід</h1>
        <LoginForm
          onSuccess={(_token, roles) => {
            // Після скасованого входу через Google сторінка відкривається наново, адреса лишилася в сховищі.
            const target = fromPath ?? (new URLSearchParams(location.search).has('oauth') ? pendingReturn() ?? undefined : undefined)
            forgetReturn()
            navigate(transportPostLoginUrl(target, roles))
          }}
        />
        <p className="mt-3 text-center text-sm">
          <Link to="/forgot-password" className="text-brand-700 hover:underline">Забули пароль?</Link>
        </p>
        <p className="mt-4 text-center text-sm text-muted">
          Немає акаунта? <Link to="/register" state={location.state} className="text-brand-700 hover:underline">Реєстрація</Link>
          {' · '}
          <Link to="/register/driver" className="text-brand-700 hover:underline">Я перевізник</Link>
        </p>
      </div>
    </>
  )
}

const isCarrier = (roles: string[]) => roles.includes('ROLE_CARRIER')

/** Крок 0: вибір ролі перед формою реєстрації. */
export function RegisterChoicePage() {
  return (
    <RegisterGuestOnly cabinet={(roles) => (isCarrier(roles) ? '/account/rides' : '/account/bookings')}>
      <Seo title={pageTitle('Реєстрація')} path="/register" noIndex />
      <RegisterRoleChoice
        section="Везу"
        options={[
          {
            to: '/register/passenger',
            title: 'Я пасажир',
            description: 'Шукаю рейс і домовляюся про поїздку з перевізником.',
            bullets: ['Пошук рейсів', 'Вибір перевізника', 'Уточнення місця посадки'],
          },
          {
            to: '/register/driver',
            title: 'Я перевізник',
            description: 'Пропоную пасажирам поїздки за своїми маршрутами.',
            bullets: ['Профіль перевізника', 'Маршрути та розклад', 'Запити пасажирів'],
            professional: true,
          },
        ]}
      />
    </RegisterGuestOnly>
  )
}

export function RegisterPassengerPage() {
  return (
    <>
      <Seo title={pageTitle('Реєстрація пасажира')} path="/register/passenger" noIndex />
      <RegisterRolePage
        role="traveler"
        label="пасажир"
        title="Реєстрація пасажира"
        text="Створіть акаунт, щоб бачити контакти для бронювання рейсів."
        cabinet={() => '/account/bookings'}
      />
    </>
  )
}

export function RegisterDriverPage() {
  return (
    <>
      <Seo title={pageTitle('Реєстрація перевізника')} path="/register/driver" noIndex />
      <RegisterRolePage
        role="carrier"
        label="перевізник"
        title="Реєстрація перевізника"
        step="Крок 1 з 2: акаунт → профіль перевізника"
        text="Після підтвердження email ви одразу перейдете до заповнення профілю — тоді можна буде додати рейс."
        cabinet={(roles) => (isCarrier(roles) ? '/account/rides' : '/account/carrier')}
        loginFrom="/account/carrier"
      />
    </>
  )
}

export function ForgotPasswordPage() {
  return (
    <>
      <Seo title={pageTitle('Відновлення пароля')} path="/forgot-password" noIndex />
      <div className="container-site max-w-md py-12">
        <h1 className="section-title-sm mb-6">Відновлення пароля</h1>
        <ForgotPasswordForm />
      </div>
    </>
  )
}

export function ResetPasswordPage() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  return (
    <>
      <Seo title={pageTitle('Новий пароль')} path="/reset-password" noIndex />
      <div className="container-site max-w-md py-12">
        <h1 className="section-title-sm mb-6">Новий пароль</h1>
        <ResetPasswordForm
          onSuccess={async (token) => {
            setAccessToken(token)
            await qc.invalidateQueries({ queryKey: ['me'] })
            navigate('/')
          }}
        />
      </div>
    </>
  )
}
