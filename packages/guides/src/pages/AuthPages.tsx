import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { setAccessToken } from '@gaido/api-client/api/http'
import ForgotPasswordForm from '@gaido/ui-primitives/ForgotPasswordForm'
import ResetPasswordForm from '@gaido/ui-primitives/ResetPasswordForm'
import { LoginForm } from '@gaido/ui-primitives/AuthForms'
import RegisterRoleChoice from '@gaido/ui-primitives/RegisterRoleChoice'
import RegisterRolePage, { RegisterGuestOnly } from '@gaido/ui-primitives/RegisterRolePage'
import { ACCOUNT_ENTRY_PATH } from '@gaido/site-urls/site'
import { pageTitle } from '@gaido/site-urls/brand'
import { Seo } from '../lib/seo'

export default function LoginPage() {
  const navigate = useNavigate()
  const { state } = useLocation()
  const from = (state as { from?: unknown } | null)?.from
  return (
    <>
      <Seo title={pageTitle('Вхід')} path="/login" noIndex />
      <div className="container-site flex min-h-[60vh] max-w-md flex-col justify-center py-12">
        <h1 className="section-title-sm mb-6">Вхід</h1>
        <LoginForm onSuccess={() => navigate(typeof from === 'string' && from.startsWith('/') && !from.startsWith('//') ? from : ACCOUNT_ENTRY_PATH)} />
        <p className="mt-3 text-center text-sm">
          <Link to="/forgot-password" className="text-brand-700 hover:underline">Забули пароль?</Link>
        </p>
        <p className="mt-4 text-center text-sm text-muted">
          Немає акаунта?{' '}
          <Link to="/register" state={state} className="text-brand-700 hover:underline">Зареєструватися</Link>
        </p>
      </div>
    </>
  )
}

const isGuide = (roles: string[]) => roles.includes('ROLE_GUIDE')

/** Крок 0: явний вибір ролі перед формою реєстрації. */
export function RegisterChoicePage() {
  return (
    <RegisterGuestOnly cabinet={(roles) => (isGuide(roles) ? '/account/guide' : '/account')}>
      <Seo title={pageTitle('Реєстрація')} path="/register" noIndex />
      <RegisterRoleChoice
        section="Світ"
        options={[
          {
            to: '/register/traveler',
            title: 'Я мандрівник',
            description: 'Шукаю екскурсії та гідів, зберігаю обране й пишу відгуки.',
            bullets: ['Обране на всіх пристроях', 'Заявки гідам', 'Мої відгуки'],
          },
          {
            to: '/register/guide',
            title: 'Я гід',
            description: 'Проводжу екскурсії та спілкуюся з мандрівниками.',
            bullets: ['Профіль у каталозі гідів', 'Екскурсії, календар і заявки', 'Документи та ліцензії'],
            professional: true,
          },
          {
            to: '/register/organizer',
            title: 'Я організатор турів',
            description: 'Створюю тури й набираю групи для подорожей.',
            bullets: ['Профіль організатора', 'Програми та дати турів', 'Заявки учасників'],
            professional: true,
          },
        ]}
      />
    </RegisterGuestOnly>
  )
}

export function RegisterTouristPage() {
  return (
    <>
      <Seo title={pageTitle('Реєстрація мандрівника')} path="/register/traveler" noIndex />
      <RegisterRolePage
        role="traveler"
        label="мандрівник"
        title="Реєстрація мандрівника"
        text="Створіть акаунт, щоб синхронізувати обране на всіх пристроях і залишати відгуки."
        cabinet={(roles) => (isGuide(roles) ? '/account/guide' : '/account')}
      />
    </>
  )
}

export function RegisterGuidePage() {
  return (
    <>
      <Seo title={pageTitle('Реєстрація гіда')} path="/register/guide" noIndex />
      <RegisterRolePage
        role="guide"
        label="гід"
        title="Реєстрація гіда"
        step="Крок 1 з 2: акаунт → профіль гіда"
        text="Після підтвердження email акаунт отримає роль гіда, і ви одразу перейдете до заповнення профілю."
        cabinet={(roles) => (isGuide(roles) ? '/account/guide' : '/account/guide/profile')}
        loginFrom="/account/guide"
      />
    </>
  )
}

/** Компанія чи приватна особа, не гід. Акаунт спільний для всього сайту. */
export function RegisterOrganizerPage() {
  return (
    <>
      <Seo title={pageTitle('Реєстрація організатора турів')} path="/register/organizer" noIndex />
      <RegisterRolePage
        role="organizer"
        label="організатор турів"
        title="Реєстрація організатора турів"
        step="Крок 1 з 2: акаунт → профіль організатора"
        text="Для компаній і приватних організаторів. Після підтвердження email ви одразу перейдете до заповнення профілю, а потім зможете додати перший тур. Якщо ви вже маєте акаунт на Gaido, увійдіть: окрема реєстрація не потрібна."
        cabinet={() => '/account/tours'}
        loginFrom="/account/tours"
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
