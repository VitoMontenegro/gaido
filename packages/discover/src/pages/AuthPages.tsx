import { Helmet } from 'react-helmet-async'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { setAccessToken } from '@gaido/api-client/api/http'
import ForgotPasswordForm from '@gaido/ui-primitives/ForgotPasswordForm'
import ResetPasswordForm from '@gaido/ui-primitives/ResetPasswordForm'
import { LoginForm, RegisterForm } from '@gaido/ui-primitives/AuthForms'
import { pageTitle } from '@gaido/site-urls/brand'
import { servicesPostLoginUrl } from '@gaido/site-urls/site'
import { BUSINESS_FORM_PATH, pendingReturn, REVIEW_PARAM } from '../lib/returnTo'
import { MY_CLASSIFIEDS_PATH } from '../lib/classifieds'

function returnHint(path: string | null): string {
  if (!path) return ''
  if (path === BUSINESS_FORM_PATH) {
    return 'Увійдіть або зареєструйтесь, щоб додати бізнес у каталог. Після цього повернемо вас до форми.'
  }
  if (path.startsWith('/provider/') && path.includes(`${REVIEW_PARAM}=`)) {
    return 'Увійдіть або зареєструйтесь, щоб залишити відгук. Після цього повернемо вас до форми.'
  }
  if (path.startsWith(MY_CLASSIFIEDS_PATH)) {
    return 'Увійдіть або зареєструйтесь, щоб керувати оголошеннями. Після цього повернемо вас на потрібну сторінку.'
  }
  return 'Після входу повернемо вас на сторінку, з якої ви прийшли.'
}

function ReturnHint() {
  const hint = returnHint(pendingReturn())
  return hint ? <p className="mb-4 rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink">{hint}</p> : null
}

export default function LoginPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from
  return (
    <>
      <Helmet><title>{pageTitle('Вхід')}</title></Helmet>
      <div className="container-site flex min-h-[60vh] max-w-md flex-col justify-center py-12">
        <h1 className="section-title-sm mb-6">Вхід</h1>
        <ReturnHint />
        <LoginForm
          onSuccess={(_token, roles) => {
            const fromPath = typeof from === 'string' && from.startsWith('/') && !from.startsWith('//') ? from : undefined
            navigate(pendingReturn() ?? servicesPostLoginUrl(fromPath, roles))
          }}
        />
        <p className="mt-1 text-center text-sm">
          <Link to="/forgot-password" className="inline-flex min-h-11 items-center text-teal-deep hover:underline">Забули пароль?</Link>
        </p>
        <p className="text-center text-sm text-muted">
          Немає акаунта?{' '}
          <Link to="/register" className="inline-flex min-h-11 items-center text-teal-deep hover:underline">Реєстрація</Link>
        </p>
      </div>
    </>
  )
}

export function RegisterTouristPage() {
  return (
    <>
      <Helmet><title>{pageTitle('Реєстрація')}</title></Helmet>
      <div className="container-site max-w-md py-12">
        <h1 className="section-title-sm mb-2">Реєстрація</h1>
        <p className="mb-6 text-sm text-muted">Створіть акаунт, щоб зберігати обране та залишати відгуки.</p>
        <ReturnHint />
        <RegisterForm />
      </div>
    </>
  )
}

export function RegisterGuidePage() {
  return <RegisterTouristPage />
}

export function RegisterPage() {
  return <RegisterTouristPage />
}

export function ForgotPasswordPage() {
  return (
    <>
      <Helmet><title>{pageTitle('Відновлення пароля')}</title></Helmet>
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
      <Helmet><title>{pageTitle('Новий пароль')}</title></Helmet>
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
