import { useEffect, useRef, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { providerApi } from '@gaido/api-client/api/discover'
import type { BusinessSubmitResult } from '@gaido/api-client/api/types/businesses'
import { FORMAT_LABELS, type ServiceCategory } from '@gaido/api-client/api/types/discover'
import { cn } from '@gaido/ui-primitives/cn'
import GeoCityPicker from '@gaido/ui-primitives/GeoCityPicker'
import TurnstileWidget, { turnstileEnabled } from '@gaido/ui-primitives/TurnstileWidget'
import {
  BUSINESS_DESCRIPTION_MAX,
  businessFieldErrors,
  firstErrorField,
  submitErrorMessage,
  type BusinessField,
  type BusinessFieldErrors,
  type BusinessFormValues,
} from '../../lib/businessForm'
import { FOCUS_RING } from '../catalog/focusRing'
import PhotoField from './PhotoField'

type Props = {
  /** Беруться один раз: повторне завантаження кабінету не перетирає введене. */
  initial: BusinessFormValues
  categories: ServiceCategory[]
  isNew: boolean
  /** Ті самі контакти показує профіль перевізника в /vezu/. */
  sharedWithCarrier: boolean
  onSaved: (result: BusinessSubmitResult) => void
}

type ContactField = 'phone' | 'telegram' | 'whatsapp' | 'viber' | 'email' | 'website' | 'instagram' | 'facebook'

const CONTACT_INPUTS: Array<{ field: ContactField; label: string; placeholder: string; type?: string; autoComplete?: string }> = [
  { field: 'phone', label: 'Телефон', placeholder: '+49 30 1234567', type: 'tel', autoComplete: 'tel' },
  { field: 'telegram', label: 'Telegram', placeholder: '@nickname або посилання' },
  { field: 'whatsapp', label: 'WhatsApp', placeholder: 'Номер або посилання', type: 'tel' },
  { field: 'viber', label: 'Viber', placeholder: 'Номер або посилання', type: 'tel' },
  { field: 'email', label: 'Email', placeholder: 'name@example.com', type: 'email', autoComplete: 'email' },
  { field: 'website', label: 'Сайт', placeholder: 'https://', autoComplete: 'url' },
  { field: 'instagram', label: 'Instagram', placeholder: '@nickname або посилання' },
  { field: 'facebook', label: 'Facebook', placeholder: 'Назва сторінки або посилання' },
]

function FieldError({ field, errors }: { field: BusinessField; errors: BusinessFieldErrors }) {
  return errors[field] ? (
    <p id={`${field}-error`} className="text-sm text-red-700">{errors[field]}</p>
  ) : null
}

export default function BusinessForm({ initial, categories, isNew, sharedWithCarrier, onSaved }: Props) {
  const formRef = useRef<HTMLFormElement>(null)
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState<BusinessFieldErrors>({})
  const [message, setMessage] = useState('')
  const [focusField, setFocusField] = useState<{ field: BusinessField } | null>(null)
  const [token, setToken] = useState('')
  const [captchaKey, setCaptchaKey] = useState(0)
  const [uploading, setUploading] = useState(false)

  useEffect(() => {
    if (!focusField) return
    const name = focusField.field === 'contacts' ? 'phone' : focusField.field
    const holder = formRef.current?.querySelector<HTMLElement>(`[data-field="${name}"]`)
    if (!holder) return
    const controls = holder.matches('input,select,textarea')
      ? [holder]
      : [...holder.querySelectorAll<HTMLElement>('select:not(:disabled),input:not([type="file"]),textarea,button')]
    // Для «місто» спершу порожній список: країну могли вже обрати.
    const target = controls.find((el) => el instanceof HTMLSelectElement && !el.value) ?? controls[0]
    target?.focus()
    target?.scrollIntoView({ block: 'center' })
  }, [focusField])

  const set = <K extends keyof BusinessFormValues>(key: K, value: BusinessFormValues[K]) => {
    setValues((current) => ({ ...current, [key]: value }))
    setErrors((current) => ({ ...current, [key]: undefined, ...(CONTACT_INPUTS.some((c) => c.field === key) ? { contacts: undefined } : {}) }))
  }

  const mut = useMutation({
    mutationFn: () => providerApi.submitBusiness({ ...values, turnstile_token: token || undefined }),
    onSuccess: (result) => {
      setErrors({})
      setMessage('')
      onSaved(result)
    },
    onError: (error) => {
      const fields = businessFieldErrors(error)
      setErrors(fields)
      setMessage(submitErrorMessage(error))
      const first = firstErrorField(fields)
      if (first) setFocusField({ field: first })
    },
    // Токен одноразовий: після будь-якої відповіді потрібен новий.
    onSettled: () => {
      setToken('')
      setCaptchaKey((k) => k + 1)
    },
  })

  const inputProps = (field: BusinessField) => ({
    'data-field': field,
    'aria-invalid': errors[field] ? true : undefined,
    'aria-describedby': errors[field] ? `${field}-error` : undefined,
    className: cn('input', errors[field] && 'border-red-600'),
  })

  const online = values.formats.includes('online')

  return (
    <form
      ref={formRef}
      noValidate
      aria-label={isNew ? 'Додати бізнес' : 'Дані бізнесу'}
      className="card-flat space-y-6 p-4 md:p-6"
      onSubmit={(e) => {
        e.preventDefault()
        if (mut.isPending || uploading) return
        if (turnstileEnabled && !token) {
          setMessage('Зачекайте, доки завершиться перевірка «я не робот», і натисніть ще раз.')
          return
        }
        setMessage('')
        mut.mutate()
      }}
    >
      <label className="block space-y-1">
        <span className="form-field-label">Назва *</span>
        <input {...inputProps('name')} value={values.name} maxLength={120} required autoComplete="organization" onChange={(e) => set('name', e.target.value)} />
        <FieldError field="name" errors={errors} />
      </label>

      <label className="block space-y-1">
        <span className="form-field-label">Категорія *</span>
        <select {...inputProps('category')} value={values.category} required onChange={(e) => set('category', e.target.value)}>
          <option value="">Оберіть категорію</option>
          {categories.map((c) => (
            <option key={c.slug} value={c.slug}>{c.name}</option>
          ))}
        </select>
        <FieldError field="category" errors={errors} />
      </label>

      <fieldset data-field="formats" className="space-y-2">
        <legend className="form-field-label">Як ви працюєте</legend>
        <div className="flex flex-wrap gap-x-6 gap-y-1">
          {Object.entries(FORMAT_LABELS).map(([format, label]) => (
            <label key={format} className="flex min-h-10 items-center gap-2">
              <input
                type="checkbox"
                className="h-5 w-5 accent-ink"
                checked={values.formats.includes(format)}
                onChange={(e) =>
                  set('formats', e.target.checked ? [...values.formats, format] : values.formats.filter((f) => f !== format))
                }
              />
              {label}
            </label>
          ))}
        </div>
        <FieldError field="formats" errors={errors} />
      </fieldset>

      <div data-field="city_id" role="group" aria-labelledby="city-label" aria-describedby={errors.city_id ? 'city_id-error' : undefined} className="space-y-1">
        <p id="city-label" className="form-field-label">{online ? 'Місто' : 'Місто *'}</p>
        {online && <p className="text-sm text-muted">Для онлайн-послуг місто можна не вказувати.</p>}
        <GeoCityPicker value={values.city_id ?? 0} onChange={(id) => set('city_id', id > 0 ? id : null)} />
        <FieldError field="city_id" errors={errors} />
      </div>

      <label className="block space-y-1">
        <span className="form-field-label">Опис</span>
        <textarea
          {...inputProps('description')}
          rows={6}
          maxLength={BUSINESS_DESCRIPTION_MAX}
          placeholder="Чим ви займаєтесь, для кого, які мови спілкування"
          value={values.description}
          onChange={(e) => set('description', e.target.value)}
        />
        <span className="block text-right text-sm text-muted">{values.description.length} / {BUSINESS_DESCRIPTION_MAX}</span>
        <FieldError field="description" errors={errors} />
      </label>

      <fieldset className="space-y-3" data-field="contacts">
        <legend className="form-field-label">Контакти та соцмережі *</legend>
        <p className="text-sm text-muted">Заповніть хоча б один. Відвідувачі побачать значення лише після натискання.</p>
        {sharedWithCarrier && (
          <p className="rounded-xl bg-brand-50 px-4 py-3 text-sm text-ink">
            Ці контакти спільні з вашим профілем перевізника: зміни або видалення буде видно і в розділі перевезень.
          </p>
        )}
        <div className="grid gap-4 sm:grid-cols-2">
          {CONTACT_INPUTS.map(({ field, label, placeholder, type, autoComplete }) => (
            <label key={field} className="block space-y-1">
              <span className="text-sm font-medium text-ink">{label}</span>
              <input
                {...inputProps(field)}
                type={type ?? 'text'}
                autoComplete={autoComplete ?? 'off'}
                placeholder={placeholder}
                value={values[field]}
                onChange={(e) => set(field, e.target.value)}
              />
              <FieldError field={field} errors={errors} />
            </label>
          ))}
        </div>
        <FieldError field="contacts" errors={errors} />
      </fieldset>

      <PhotoField
        photos={values.photos}
        error={errors.photos}
        onBusyChange={setUploading}
        onChange={(update) => {
          setValues((current) => ({ ...current, photos: update(current.photos) }))
          setErrors((current) => ({ ...current, photos: undefined }))
        }}
      />

      <TurnstileWidget onToken={setToken} resetKey={captchaKey} />

      {message && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{message}</p>
      )}
      <button
        type="submit"
        className={cn('btn-primary min-h-12 px-6 max-sm:w-full', FOCUS_RING)}
        aria-disabled={mut.isPending || uploading}
      >
        {mut.isPending ? 'Збереження…' : uploading ? 'Завантажуємо фото…' : isNew ? 'Додати в каталог' : 'Зберегти зміни'}
      </button>
    </form>
  )
}
