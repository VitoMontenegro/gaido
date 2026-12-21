import { useState, type ReactNode } from 'react'
import type { TourExtraSection, TourProgramDay } from '@gaido/api-client/api/tours'

export function FieldError({ message, id }: { message?: string; id?: string }) {
  if (!message) return null
  return (
    <p id={id} className="mt-1 text-sm text-red-600">
      {message}
    </p>
  )
}

export function Field({
  label,
  hint,
  error,
  required,
  children,
  asDiv,
}: {
  label: string
  hint?: string
  error?: string
  required?: boolean
  children: ReactNode
  asDiv?: boolean
}) {
  const Tag = asDiv ? 'div' : 'label'
  return (
    <Tag className={`block space-y-1 text-sm ${error ? '[&_.input]:border-red-500' : ''}`}>
      <span className="font-medium">
        {label}
        {required && <span className="text-red-600"> *</span>}
      </span>
      {children}
      {hint && !error && <span className="block text-xs text-stone-500">{hint}</span>}
      <FieldError message={error} />
    </Tag>
  )
}

/** Список рядків: «входить у вартість», «що взяти» тощо. */
export function ListField({
  label,
  value,
  onChange,
  placeholder,
  hint,
}: {
  label: string
  value: string[]
  onChange: (v: string[]) => void
  placeholder?: string
  hint?: string
}) {
  const [draft, setDraft] = useState('')
  const add = () => {
    const items = draft
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean)
    if (!items.length) return
    onChange([...value, ...items])
    setDraft('')
  }
  return (
    <div className="space-y-2 text-sm">
      <p className="font-medium">{label}</p>
      {hint && <p className="text-xs text-stone-500">{hint}</p>}
      {value.length > 0 && (
        <ul className="space-y-1.5">
          {value.map((item, i) => (
            <li key={i} className="flex items-center gap-2">
              <input
                className="input flex-1"
                value={item}
                onChange={(e) => onChange(value.map((v, j) => (j === i ? e.target.value : v)))}
                aria-label={`${label}: пункт ${i + 1}`}
              />
              <button type="button" className="h-11 w-11 shrink-0 rounded-xl border border-border text-stone-500 hover:bg-sand-50" aria-label="Видалити пункт" onClick={() => onChange(value.filter((_, j) => j !== i))}>
                ✕
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className="flex gap-2">
        <input
          className="input flex-1"
          value={draft}
          placeholder={placeholder}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              add()
            }
          }}
        />
        <button type="button" className="btn-secondary shrink-0 text-sm" onClick={add} disabled={!draft.trim()}>
          Додати
        </button>
      </div>
    </div>
  )
}

/**
 * Програма по днях: рівно стільки днів, скільки триває тур, у кожного — поле опису (обовʼязкове для погодження).
 * Зміна тривалості додає або прибирає дні автоматично.
 */
export function ProgramField({
  value,
  onChange,
  durationDays,
  error,
}: {
  value: TourProgramDay[]
  onChange: (v: TourProgramDay[]) => void
  durationDays: number
  error?: string
}) {
  const n = Math.max(0, Math.min(60, durationDays || 0))
  const byDay = new Map(value.map((d) => [d.day, d]))
  const days: TourProgramDay[] = Array.from({ length: n }, (_, i) => byDay.get(i + 1) ?? { day: i + 1, title: '', description: '' })
  const extra = value.filter((d) => d.day > n && (d.title || d.description))
  const set = (day: number, patch: Partial<TourProgramDay>) => onChange(days.map((d) => (d.day === day ? { ...d, ...patch } : d)))
  return (
    <div className="space-y-3 text-sm">
      <p className="font-medium">
        Програма по днях<span className="text-red-600"> *</span>
      </p>
      {n < 2 && <p className="text-xs text-stone-500">Вкажіть тривалість тура — тут зʼявляться поля для кожного дня.</p>}
      {days.map((d) => (
        <div key={d.day} className="space-y-2 rounded-xl border border-border p-3">
          <div className="flex items-center gap-2">
            <span className="shrink-0 font-medium">День {d.day}</span>
            <input className="input flex-1" placeholder="Заголовок дня (необовʼязково)" value={d.title} onChange={(e) => set(d.day, { title: e.target.value })} />
          </div>
          <textarea
            className={`input min-h-20 ${error && !d.description.trim() ? 'border-red-500' : ''}`}
            placeholder="Що відбувається цього дня: переїзди, маршрут, екскурсії, ночівля"
            value={d.description}
            onChange={(e) => set(d.day, { description: e.target.value })}
            aria-label={`Опис дня ${d.day}`}
            aria-invalid={!!error && !d.description.trim()}
            aria-required="true"
          />
        </div>
      ))}
      {extra.length > 0 && (
        <p className="text-xs text-amber-800">
          Тривалість зменшено: описи днів {extra.map((d) => d.day).join(', ')} буде видалено під час збереження.
        </p>
      )}
      <FieldError message={error} />
    </div>
  )
}

/** Довільні додаткові розділи картки («можливість додавати поля»). */
export function ExtraSectionsField({ value, onChange }: { value: TourExtraSection[]; onChange: (v: TourExtraSection[]) => void }) {
  const set = (i: number, patch: Partial<TourExtraSection>) => onChange(value.map((x, j) => (j === i ? { ...x, ...patch } : x)))
  return (
    <div className="space-y-3 text-sm">
      <p className="font-medium">Додаткові розділи</p>
      <p className="text-xs text-stone-500">Наприклад: «Страхування», «Візи», «Умови скасування», «Часті запитання».</p>
      {value.map((x, i) => (
        <div key={i} className="space-y-2 rounded-xl border border-border p-3">
          <div className="flex gap-2">
            <input className="input flex-1" placeholder="Назва розділу" value={x.title} onChange={(e) => set(i, { title: e.target.value })} />
            <button type="button" className="h-11 w-11 shrink-0 rounded-xl border border-border text-stone-500 hover:bg-sand-50" aria-label="Видалити розділ" onClick={() => onChange(value.filter((_, j) => j !== i))}>
              ✕
            </button>
          </div>
          <textarea className="input min-h-20" placeholder="Текст" value={x.body} onChange={(e) => set(i, { body: e.target.value })} />
        </div>
      ))}
      <button type="button" className="btn-secondary text-sm" onClick={() => onChange([...value, { title: '', body: '' }])}>
        + Додати розділ
      </button>
    </div>
  )
}
