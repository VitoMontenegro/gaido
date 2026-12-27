import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { ownJobsApi } from '@gaido/api-client/api/jobs'
import type { ServiceCategory } from '@gaido/api-client/api/types/discover'
import { WORK_FORMAT_LABELS, type JobWorkFormat, type OwnJob } from '@gaido/api-client/api/types/jobs'
import { cn } from '@gaido/ui-primitives/cn'
import GeoCityPicker from '@gaido/ui-primitives/GeoCityPicker'
import {
  firstJobErrorField,
  jobDate,
  jobErrorMessage,
  jobFieldErrors,
  jobSubmitBody,
  JOB_LANGUAGE_MAX,
  JOB_LINE_MAX,
  JOB_TEXT_MAX,
  JOB_TITLE_MAX,
  JOB_URL_MAX,
  type JobField,
  type JobFieldErrors,
  type JobFormValues,
} from '../../lib/jobs'
import { FOCUS_RING } from '../catalog/focusRing'

type Props = {
  /** Беруться один раз: повторне завантаження не перетирає введене. */
  initial: JobFormValues
  /** Вакансія, яку редагують; без неї — нова. */
  job?: OwnJob
  categories: ServiceCategory[]
  onSaved: (job: OwnJob) => void
  onCancel: () => void
}

const TERMS = [7, 14, 30]

type TextField = 'requirements' | 'conditions' | 'schedule_text' | 'salary_text' | 'language' | 'contact_text' | 'contact_url'

function FieldError({ field, errors }: { field: JobField; errors: JobFieldErrors }) {
  return errors[field] ? (
    <p id={`job-${field}-error`} className="text-sm text-red-700">{errors[field]}</p>
  ) : null
}

export default function JobForm({ initial, job, categories, onSaved, onCancel }: Props) {
  const formRef = useRef<HTMLFormElement>(null)
  const titleRef = useRef<HTMLInputElement>(null)
  const [values, setValues] = useState(initial)
  const [errors, setErrors] = useState<JobFieldErrors>({})
  const [message, setMessage] = useState('')
  const [focusField, setFocusField] = useState<{ field: JobField } | null>(null)

  useEffect(() => {
    titleRef.current?.focus({ preventScroll: true })
    formRef.current?.scrollIntoView({ block: 'start' })
  }, [])

  useEffect(() => {
    if (!focusField) return
    const holder = formRef.current?.querySelector<HTMLElement>(`[data-field="${focusField.field}"]`)
    if (!holder) return
    const controls = holder.matches('input,select,textarea')
      ? [holder]
      : [...holder.querySelectorAll<HTMLElement>('select:not(:disabled),input,textarea,button')]
    // Для «місто» спершу порожній список: країну могли вже обрати.
    const target = controls.find((el) => el instanceof HTMLSelectElement && !el.value) ?? controls[0]
    target?.focus()
    target?.scrollIntoView({ block: 'center' })
  }, [focusField])

  const remote = values.work_format === 'remote'
  const countries = useQuery({ queryKey: ['countries'], queryFn: () => catalogApi.countries(), enabled: remote })

  const set = <K extends keyof JobFormValues>(key: K, value: JobFormValues[K]) => {
    setValues((current) => ({ ...current, [key]: value }))
    setErrors((current) => ({ ...current, [key]: undefined, ...(key === 'work_format' ? { city_id: undefined } : {}) }))
  }

  const mut = useMutation({
    mutationFn: () => (job ? ownJobsApi.update(job.id, jobSubmitBody(values)) : ownJobsApi.create(jobSubmitBody(values))),
    onSuccess: onSaved,
    onError: (error) => {
      const fields = jobFieldErrors(error)
      setErrors(fields)
      setMessage(jobErrorMessage(error))
      const first = firstJobErrorField(fields)
      if (first) setFocusField({ field: first })
    },
  })

  const inputProps = (field: JobField) => ({
    'data-field': field,
    'aria-invalid': errors[field] ? true : undefined,
    'aria-describedby': errors[field] ? `job-${field}-error` : undefined,
    className: cn('input', errors[field] && 'border-red-600'),
  })

  const textInput = (field: TextField, label: string, maxLength: number, placeholder = '') => (
    <label className="block space-y-1">
      <span className="form-field-label">{label}</span>
      <input {...inputProps(field)} value={values[field]} maxLength={maxLength} placeholder={placeholder} autoComplete="off" onChange={(e) => set(field, e.target.value)} />
      <FieldError field={field} errors={errors} />
    </label>
  )

  const textArea = (field: 'requirements' | 'conditions', label: string, placeholder: string) => (
    <label className="block space-y-1">
      <span className="form-field-label">{label}</span>
      <textarea {...inputProps(field)} rows={4} maxLength={JOB_TEXT_MAX} placeholder={placeholder} value={values[field]} onChange={(e) => set(field, e.target.value)} />
      <FieldError field={field} errors={errors} />
    </label>
  )

  const active = !job || job.status === 'published'

  return (
    <form
      ref={formRef}
      noValidate
      aria-label={job ? 'Редагування вакансії' : 'Нова вакансія'}
      className="card-flat scroll-mt-24 space-y-5 p-4 md:p-6"
      onSubmit={(e) => {
        e.preventDefault()
        if (mut.isPending) return
        setMessage('')
        mut.mutate()
      }}
    >
      <h3 className="text-base">{job ? 'Редагування вакансії' : 'Нова вакансія'}</h3>

      <label className="block space-y-1">
        <span className="form-field-label">Посада *</span>
        <input {...inputProps('title')} ref={titleRef} value={values.title} maxLength={JOB_TITLE_MAX} required autoComplete="off" onChange={(e) => set('title', e.target.value)} />
        <FieldError field="title" errors={errors} />
      </label>

      <div className="grid gap-4 sm:grid-cols-2">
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
          <span className="form-field-label">Формат роботи</span>
          <select {...inputProps('work_format')} value={values.work_format} onChange={(e) => set('work_format', e.target.value as JobWorkFormat)}>
            {Object.entries(WORK_FORMAT_LABELS).map(([value, label]) => (
              <option key={value} value={value}>{label}</option>
            ))}
          </select>
          <FieldError field="work_format" errors={errors} />
        </label>
      </div>

      <div data-field="city_id" role="group" aria-labelledby="job-city-label" aria-describedby={errors.city_id ? 'job-city_id-error' : undefined} className="space-y-1">
        <p id="job-city-label" className="form-field-label">{remote ? 'Місто' : 'Місто *'}</p>
        {remote && <p className="text-sm text-muted">Для віддаленої роботи місто можна не вказувати.</p>}
        <GeoCityPicker value={values.city_id ?? 0} onChange={(id) => set('city_id', id > 0 ? id : null)} />
        <FieldError field="city_id" errors={errors} />
      </div>

      {remote && (
        <label className="block space-y-1 sm:max-w-sm">
          <span className="form-field-label">Країна кандидатів</span>
          <select
            {...inputProps('country_id')}
            aria-describedby={errors.country_id ? 'job-country_id-hint job-country_id-error' : 'job-country_id-hint'}
            value={values.country_id ?? ''}
            onChange={(e) => set('country_id', e.target.value ? Number(e.target.value) : null)}
          >
            <option value="">Будь-яка країна</option>
            {/* Поки список вантажиться, збережений вибір не підміняється. */}
            {!countries.data && values.country_id && <option value={values.country_id}>{job?.country_name}</option>}
            {(countries.data?.items ?? []).map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
          <span id="job-country_id-hint" className="block text-sm text-muted">
            Вкажіть, якщо берете людей лише з однієї країни. Без міста й країни вакансія не зʼявиться в Google Jobs.
          </span>
          <FieldError field="country_id" errors={errors} />
        </label>
      )}

      <label className="block space-y-1">
        <span className="form-field-label">Опис *</span>
        <textarea {...inputProps('description')} rows={6} required maxLength={JOB_TEXT_MAX} placeholder="Чим займатиметься людина" value={values.description} onChange={(e) => set('description', e.target.value)} />
        <span className="block text-right text-sm text-muted">{values.description.length} / {JOB_TEXT_MAX}</span>
        <FieldError field="description" errors={errors} />
      </label>

      {textArea('requirements', 'Вимоги', 'Досвід, навички, документи')}
      {textArea('conditions', 'Умови', 'Оформлення, навчання, житло')}

      <div className="grid gap-4 sm:grid-cols-2">
        {textInput('schedule_text', 'Графік', JOB_LINE_MAX, 'Наприклад, Пн–Пт, 9:00–17:00')}
        {textInput('salary_text', 'Оплата (за бажанням)', JOB_LINE_MAX, 'Наприклад, 15 € за годину')}
        {textInput('language', 'Мова спілкування', JOB_LANGUAGE_MAX, 'Наприклад, українська та німецька')}
      </div>

      <fieldset className="space-y-3">
        <legend className="form-field-label">Контакт для відгуків</legend>
        <p className="text-sm text-muted">Якщо залишити порожнім, покажемо контакти бізнесу. Відвідувачі побачать значення лише після натискання.</p>
        <div className="grid gap-4 sm:grid-cols-2">
          {textInput('contact_text', 'Телефон, email або Telegram', JOB_LINE_MAX, '@nickname')}
          {textInput('contact_url', 'Посилання', JOB_URL_MAX, 'https://')}
        </div>
      </fieldset>

      {active ? (
        <label className="block space-y-1 sm:max-w-sm">
          <span className="form-field-label">Термін публікації</span>
          <select {...inputProps('term_days')} value={values.term_days ?? ''} onChange={(e) => set('term_days', e.target.value ? Number(e.target.value) : null)}>
            {job && <option value="">Залишити до {jobDate(job.expires_at)}</option>}
            {TERMS.map((days) => (
              <option key={days} value={days}>{job ? `${days} днів від сьогодні` : `${days} днів`}</option>
            ))}
          </select>
          <FieldError field="term_days" errors={errors} />
        </label>
      ) : (
        <p className="text-sm text-muted">Вакансія не опублікована. Щоб повернути її в список, збережіть зміни й натисніть «Опублікувати знову».</p>
      )}

      {message && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700" role="alert">{message}</p>
      )}
      <div className="flex flex-wrap gap-3">
        <button type="submit" className={cn('btn-primary min-h-12 px-6 max-sm:w-full', FOCUS_RING)} aria-disabled={mut.isPending}>
          {mut.isPending ? 'Збереження…' : job ? 'Зберегти вакансію' : 'Опублікувати вакансію'}
        </button>
        <button type="button" className={cn('btn-secondary min-h-12 px-6 max-sm:w-full', FOCUS_RING)} onClick={onCancel}>
          Скасувати
        </button>
      </div>
    </form>
  )
}
