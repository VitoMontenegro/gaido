/** Повідомлення про помилку під полем; id збігається з назвою поля у відповіді сервера. */
export function FieldError({ errors, field }: { errors: Record<string, string>; field: string }) {
  if (!errors[field]) return null
  return <p id={errorId(field)} className="text-sm text-red-700">{errors[field]}</p>
}

export const errorId = (field: string) => `ride-error-${field.replace(/[^\w-]/g, '-')}`

export const invalid = (errors: Record<string, string>, field: string) =>
  errors[field] ? { 'aria-invalid': true, 'aria-describedby': errorId(field) } : {}

export function Choice<T extends string | boolean>({ legend, name, value, options, onChange, errors, field }: {
  legend: string
  name: string
  value: T | null
  options: { value: T; label: string }[]
  onChange: (value: T) => void
  errors: Record<string, string>
  field: string
}) {
  return (
    <fieldset className="space-y-2">
      <legend className="mb-2 text-sm font-medium">{legend} *</legend>
      <div className="flex flex-wrap gap-2">
        {options.map((o) => (
          <label
            key={o.label}
            className={`flex min-h-11 cursor-pointer items-center gap-2 rounded-xl border px-4 text-sm ${value === o.value ? 'border-teal-deep bg-teal/10' : 'border-border'}`}
          >
            <input type="radio" name={name} className="accent-teal-deep" checked={value === o.value} onChange={() => onChange(o.value)} {...invalid(errors, field)} />
            {o.label}
          </label>
        ))}
      </div>
      <FieldError errors={errors} field={field} />
    </fieldset>
  )
}
