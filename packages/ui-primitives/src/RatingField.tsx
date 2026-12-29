const RATINGS = [1, 2, 3, 4, 5]

/** Оцінка від 1 до 5: радіокнопки, кероване значення; 0 — ще не обрано. */
export default function RatingField({ name, value, onChange }: { name: string; value: number; onChange: (value: number) => void }) {
  return (
    <fieldset>
      <legend className="mb-1 font-medium text-ink">Оцінка</legend>
      <div className="flex flex-wrap gap-2">
        {RATINGS.map((n) => (
          <label
            key={n}
            className="flex min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-xl border border-border px-3 has-[:checked]:border-teal-deep has-[:checked]:bg-teal-deep has-[:checked]:text-white has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2"
          >
            <input
              type="radio"
              className="sr-only"
              name={name}
              value={n}
              checked={value === n}
              onChange={() => onChange(n)}
              aria-label={`${n} з 5`}
              required
            />
            <span aria-hidden="true">{n} ★</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
