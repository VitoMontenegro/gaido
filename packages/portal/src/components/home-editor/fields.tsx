import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { catalogApi } from '@gaido/api-client/api/catalog'
import type { HomeBackground, HomeSection } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import HomeBlockIcon, { HOME_ICON_PATHS } from '../home/HomeBlockIcon'
import { linkProblem, SECTION_NAMES } from '../../lib/homeEditor'
import { useField } from './context'

const LABEL = 'block text-sm font-medium text-ink'

type Common = { field: string; label: string; hint?: string }

/** Підпис, підказка й помилка навколо поля. */
function Field({ id, label, hint, error, children }: { id: string; label: string; hint?: string; error: string; children: ReactNode }) {
  return (
    <div className="space-y-1">
      <label htmlFor={id} className={LABEL}>{label}</label>
      {children}
      {error && <p id={`${id}-error`} className="text-sm text-red-700">{error}</p>}
      {hint && <p id={`${id}-hint`} className="text-sm text-muted">{hint}</p>}
    </div>
  )
}

const describe = (id: string, hint: string | undefined, error: string) => ({
  id,
  'aria-invalid': error ? true : undefined,
  'aria-describedby': [error && `${id}-error`, hint && `${id}-hint`].filter(Boolean).join(' ') || undefined,
})

type TextProps = Common & {
  value: string
  onChange: (value: string) => void
  multiline?: boolean
  rows?: number
  placeholder?: string
  maxLength?: number
  type?: 'text' | 'email'
}

export function TextField({ field, label, hint, value, onChange, multiline, rows = 3, placeholder, maxLength, type = 'text' }: TextProps) {
  const { id, error, touch } = useField(field)
  const change = (next: string) => {
    touch()
    onChange(next)
  }
  const common = { ...describe(id, hint, error), value, placeholder, className: 'input' }
  return (
    <Field id={id} label={label} hint={hint} error={error}>
      {multiline ? (
        <textarea {...common} rows={rows} maxLength={maxLength ?? 2000} onChange={(e) => change(e.target.value)} />
      ) : (
        <input {...common} type={type} maxLength={maxLength ?? 200} onChange={(e) => change(e.target.value)} />
      )}
    </Field>
  )
}

export function UrlField({ field, label, hint, value, onChange }: Common & { value: string; onChange: (value: string) => void }) {
  const { id, error, touch } = useField(field)
  const shown = error || linkProblem(value)
  return (
    <Field id={id} label={label} hint={hint} error={shown}>
      <input
        {...describe(id, hint, shown)}
        className="input"
        inputMode="url"
        maxLength={500}
        placeholder="/svit/… або https://…"
        value={value}
        onChange={(e) => {
          touch()
          onChange(e.target.value)
        }}
      />
    </Field>
  )
}

type SelectProps<T extends string> = Common & { value: T; options: { value: T; label: string }[]; onChange: (value: T) => void }

export function SelectField<T extends string>({ field, label, hint, value, options, onChange }: SelectProps<T>) {
  const { id, error, touch } = useField(field)
  return (
    <Field id={id} label={label} hint={hint} error={error}>
      <select
        {...describe(id, hint, error)}
        className="input"
        value={value}
        onChange={(e) => {
          touch()
          onChange(e.target.value as T)
        }}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>{o.label}</option>
        ))}
      </select>
    </Field>
  )
}

const BACKGROUNDS: { value: HomeBackground; label: string }[] = [
  { value: 'white', label: 'Білий' },
  { value: 'mint', label: 'Мʼятний' },
  { value: 'page', label: 'Світло-сірий' },
]

export function BackgroundField({ value, onChange, panel }: { value: HomeBackground; onChange: (value: HomeBackground) => void; panel?: boolean }) {
  return <SelectField field="background" label={panel ? 'Фон панелі' : 'Фон блока'} value={value} options={BACKGROUNDS} onChange={onChange} />
}

const SECTIONS = (Object.keys(SECTION_NAMES) as HomeSection[]).map((value) => ({ value, label: SECTION_NAMES[value] }))

export function SectionField({ value, onChange, hint = 'Коли плитка цього розділу не активна, елемент зникає з головної.' }: { value: HomeSection; onChange: (value: HomeSection) => void; hint?: string }) {
  return <SelectField field="section" label="Повʼязаний розділ" hint={hint} value={value} options={SECTIONS} onChange={onChange} />
}

export function LimitField({ value, onChange, label }: { value: number; onChange: (value: number) => void; label: string }) {
  return (
    <SelectField
      field="limit"
      label={label}
      value={String(value)}
      options={Array.from({ length: 12 }, (_, i) => ({ value: String(i + 1), label: String(i + 1) }))}
      onChange={(v) => onChange(Number(v))}
    />
  )
}

export function CountryField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  const { data, isError } = useQuery({ queryKey: ['countries'], queryFn: () => catalogApi.countries() })
  const options = [...(data?.items ?? [])].sort((a, b) => a.name.localeCompare(b.name, 'uk')).map((c) => ({ value: c.slug, label: c.name }))
  // Збережена країна лишається у списку, навіть якщо каталог її не віддав: інакше поле мовчки показало б «Усі».
  if (value && !options.some((o) => o.value === value)) options.unshift({ value, label: data ? `${value} (немає в каталозі)` : value })
  return (
    <SelectField
      field="country"
      label="Країна"
      hint={isError ? 'Не вдалося завантажити список країн. Оновіть сторінку.' : 'Адреса «Усі» від країни не залежить: за потреби змініть її нижче.'}
      value={value}
      options={[{ value: '', label: 'Усі країни' }, ...options]}
      onChange={onChange}
    />
  )
}

const ICON_NAMES: Record<string, string> = {
  compass: 'Компас', bus: 'Автобус', briefcase: 'Портфель', building: 'Готель', plane: 'Літак',
  shield: 'Щит', home: 'Дім', car: 'Автомобіль', users: 'Люди',
}

export function IconField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  const { id, error, touch } = useField('icon')
  return (
    <fieldset>
      <legend className={LABEL}>Іконка</legend>
      <div className="mt-1 flex flex-wrap gap-2">
        {Object.keys(HOME_ICON_PATHS).map((name, i) => (
          <label
            key={name}
            title={ICON_NAMES[name] ?? name}
            className={cn(
              'inline-flex h-11 w-11 cursor-pointer items-center justify-center rounded-xl border bg-surface transition-colors hover:bg-tint has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-teal-deep',
              value === name ? 'border-teal-deep bg-tint' : 'border-border',
            )}
          >
            <input
              type="radio"
              id={i === 0 ? id : undefined}
              name={id}
              className="sr-only"
              aria-label={ICON_NAMES[name] ?? name}
              checked={value === name}
              onChange={() => {
                touch()
                onChange(name)
              }}
            />
            <HomeBlockIcon name={name} />
          </label>
        ))}
      </div>
      {error && <p className="mt-1 text-sm text-red-700">{error}</p>}
    </fieldset>
  )
}
