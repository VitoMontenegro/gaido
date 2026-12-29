import { useEffect, useRef, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { ownClassifiedsApi } from '@gaido/api-client/api/classifieds'
import { CLASSIFIED_RUBRIC_LABELS, type ClassifiedCategory, type OwnClassified } from '@gaido/api-client/api/types/classifieds'
import { cn } from '@gaido/ui-primitives/cn'
import GeoCityPicker from '@gaido/ui-primitives/GeoCityPicker'
import TurnstileWidget, { turnstileEnabled } from '@gaido/ui-primitives/TurnstileWidget'
import {
  CLASSIFIED_CURRENCIES,
  CLASSIFIED_LINE_MAX,
  CLASSIFIED_MAX_PHOTOS,
  CLASSIFIED_TEXT_MAX,
  CLASSIFIED_TITLE_MAX,
  CLASSIFIED_URL_MAX,
  classifiedErrorMessage,
  classifiedFieldErrors,
  classifiedSubmitBody,
  firstClassifiedErrorField,
  FORUM_RULES_PATH,
  MY_CLASSIFIEDS_PATH,
  RUBRICS,
  type ClassifiedField,
  type ClassifiedFieldErrors,
  type ClassifiedFormValues,
} from '../../lib/classifieds'
import { FOCUS_RING } from '../catalog/focusRing'
import PhotoField from '../provider/PhotoField'

type Props = {
  /** Беруться один раз: повторне завантаження не перетирає введене. */
  initial: ClassifiedFormValues
  /** Оголошення, яке редагують; без нього — нове. */
  item?: OwnClassified
  categories: ClassifiedCategory[]
  onSaved: (item: OwnClassified) => void
}

function FieldError({ field, errors }: { field: ClassifiedField; errors: ClassifiedFieldErrors }) {
  return errors[field] ? (
    <p id={`classified-${field}-error`} className="text-sm text-red-700">{errors[field]}</p>
  ) : null
}

export default function ClassifiedForm({ initial, item, categories, onSaved }: Props) {
  const formRef = useRef<HTMLFormElement>(null)
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState<ClassifiedFieldErrors>({})
  const [message, setMessage] = useState('')
  const [focusField, setFocusField] = useState<{ field: ClassifiedField } | null>(null)
  const [token, setToken] = useState('')
  const [captchaKey, setCaptchaKey] = useState(0)
  const [uploading, setUploading] = useState(false)

  useEffect(() => {
    if (!focusField) return
    const holder = formRef.current?.querySelector<HTMLElement>(`[data-field="${focusField.field}"]`)
    if (!holder) return
    const controls = holder.matches('input,select,textarea')
      ? [holder]
      : [...holder.querySelectorAll<HTMLElement>('select:not(:disabled),input:not([type="file"]),textarea,button')]
    // Для «місто» спершу порожній список: країну могли вже обрати.
    const target = controls.find((el) => el instanceof HTMLSelectElement && !el.value) ?? controls[0]
    target?.focus()
    target?.scrollIntoView({ block: 'center' })
  }, [focusField])

  const set = <K extends keyof ClassifiedFormValues>(key: K, value: ClassifiedFormValues[K]) => {
    setValues((current) => ({ ...current, [key]: value }))
    setErrors((current) => ({
      ...current,
      [key]: undefined,
      ...(key === 'contact_url' ? { contact_text: undefined } : {}),
      ...(key === 'rubric' ? { price: undefined, currency: undefined } : {}),
    }))
  }

  const mut = useMutation({
    mutationFn: () => {
      const body = classifiedSubmitBody(values)
      return item ? ownClassifiedsApi.update(item.id, body) : ownClassifiedsApi.create({ ...body, turnstile_token: token || undefined })
    },
    onSuccess: onSaved,
    onError: (error) => {
      const fields = classifiedFieldErrors(error)
      setErrors(fields)
      setMessage(classifiedErrorMessage(error))
      const first = firstClassifiedErrorField(fields)
      if (first) setFocusField({ field: first })
      // Токен одноразовий: після будь-якої помилки потрібен новий.
      setToken('')
      setCaptchaKey((k) => k + 1)
    },
  })

  const inputProps = (field: ClassifiedField) => ({
    'data-field': field,
    'aria-invalid': errors[field] ? true : undefined,
    'aria-describedby': errors[field] ? `classified-${field}-error` : undefined,
    className: cn('input', errors[field] && 'border-red-600'),
  })

  const sell = values.rubric === 'sell'

  return (
    <form
      ref={formRef}
      noValidate
      aria-label={item ? 'Редагування оголошення' : 'Нове оголошення'}
      className="card-flat space-y-6 p-4 md:p-6"
      onSubmit={(e) => {
        e.preventDefault()
        if (mut.isPending || mut.isSuccess || uploading) return
        if (!item && turnstileEnabled && !token) {
          setMessage('Зачекайте, доки завершиться перевірка «я не робот», і натисніть ще раз.')
          return
        }
        setMessage('')
        mut.mutate()
      }}
    >
      <fieldset data-field="rubric" className="space-y-2" aria-describedby={errors.rubric ? 'classified-rubric-error' : undefined}>
        <legend className="form-field-label">Рубрика *</legend>
        <div className="flex flex-wrap gap-x-6 gap-y-1">
          {RUBRICS.map((rubric) => (
            <label key={rubric} className="flex min-h-11 items-center gap-2">
              <input type="radio" name="rubric" className="h-5 w-5 accent-ink" checked={values.rubric === rubric} onChange={() => set('rubric', rubric)} />
              {CLASSIFIED_RUBRIC_LABELS[rubric]}
            </label>
          ))}
        </div>
        <FieldError field="rubric" errors={errors} />
      </fieldset>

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

      <label className="block space-y-1">
        <span className="form-field-label">Заголовок *</span>
        <input {...inputProps('title')} value={values.title} maxLength={CLASSIFIED_TITLE_MAX} required autoComplete="off" placeholder="Наприклад, дитячий візок" onChange={(e) => set('title', e.target.value)} />
        <FieldError field="title" errors={errors} />
      </label>

      <label className="block space-y-1">
        <span className="form-field-label">Опис *</span>
        <textarea {...inputProps('description')} rows={6} required maxLength={CLASSIFIED_TEXT_MAX} placeholder="Стан, розмір, коли й де можна забрати" value={values.description} onChange={(e) => set('description', e.target.value)} />
        <span className="block text-right text-sm text-muted">{values.description.length} / {CLASSIFIED_TEXT_MAX}</span>
        <FieldError field="description" errors={errors} />
      </label>

      {sell && (
        <div className="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-3 sm:max-w-sm">
          <label className="block space-y-1">
            <span className="form-field-label">Ціна *</span>
            <input {...inputProps('price')} value={values.price} inputMode="decimal" autoComplete="off" required onChange={(e) => set('price', e.target.value)} />
            <FieldError field="price" errors={errors} />
          </label>
          <label className="block space-y-1">
            <span className="form-field-label">Валюта</span>
            <select {...inputProps('currency')} value={values.currency} onChange={(e) => set('currency', e.target.value)}>
              {CLASSIFIED_CURRENCIES.map((code) => (
                <option key={code} value={code}>{code}</option>
              ))}
            </select>
            <FieldError field="currency" errors={errors} />
          </label>
        </div>
      )}

      <div data-field="city_id" role="group" aria-labelledby="classified-city-label" aria-describedby={errors.city_id ? 'classified-city_id-error' : undefined} className="space-y-1">
        <p id="classified-city-label" className="form-field-label">Місто *</p>
        <GeoCityPicker value={values.city_id ?? 0} onChange={(id) => set('city_id', id > 0 ? id : null)} />
        <FieldError field="city_id" errors={errors} />
      </div>

      <fieldset className="space-y-3">
        <legend className="form-field-label">Контакт *</legend>
        <p className="text-sm text-muted">Заповніть хоча б одне поле. Відвідувачі побачать значення лише після натискання.</p>
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="block space-y-1">
            <span className="text-sm font-medium text-ink">Телефон, email або Telegram</span>
            <input {...inputProps('contact_text')} value={values.contact_text} maxLength={CLASSIFIED_LINE_MAX} placeholder="@nickname" autoComplete="off" onChange={(e) => set('contact_text', e.target.value)} />
            <FieldError field="contact_text" errors={errors} />
          </label>
          <label className="block space-y-1">
            <span className="text-sm font-medium text-ink">Посилання</span>
            <input {...inputProps('contact_url')} value={values.contact_url} maxLength={CLASSIFIED_URL_MAX} placeholder="https://" autoComplete="off" inputMode="url" onChange={(e) => set('contact_url', e.target.value)} />
            <FieldError field="contact_url" errors={errors} />
          </label>
        </div>
      </fieldset>

      <PhotoField
        photos={values.photos}
        error={errors.photos}
        max={CLASSIFIED_MAX_PHOTOS}
        upload={ownClassifiedsApi.uploadPhoto}
        hint={`До ${CLASSIFIED_MAX_PHOTOS} фото. Перше буде головним. Зміни зʼявляться після збереження.`}
        onBusyChange={setUploading}
        onChange={(update) => {
          setValues((current) => ({ ...current, photos: update(current.photos) }))
          setErrors((current) => ({ ...current, photos: undefined }))
        }}
      />

      {!item && <TurnstileWidget onToken={setToken} resetKey={captchaKey} />}

      <p className="text-sm text-muted">
        Перед публікацією оголошення перевіряє модератор. Ознайомтеся з{' '}
        {/* Нова вкладка, щоб не загубити введене. */}
        <Link to={FORUM_RULES_PATH} target="_blank" className={cn('link-accent rounded text-sm', FOCUS_RING)}>
          правилами та забороненими темами
        </Link>
        .
      </p>

      {message && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{message}</p>
      )}
      <div className="flex flex-wrap gap-3">
        <button type="submit" className={cn('btn-primary min-h-12 px-6 max-sm:w-full', FOCUS_RING)} aria-disabled={mut.isPending || uploading}>
          {mut.isPending ? 'Надсилаємо…' : uploading ? 'Завантажуємо фото…' : item ? 'Зберегти й надіслати на модерацію' : 'Надіслати на модерацію'}
        </button>
        <Link to={MY_CLASSIFIEDS_PATH} className={cn('btn-secondary min-h-12 px-6 max-sm:w-full', FOCUS_RING)}>Скасувати</Link>
      </div>
    </form>
  )
}
