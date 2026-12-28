import { useState } from 'react'
import { uk } from 'date-fns/locale'
import { DayPicker } from 'react-day-picker'
import { fromIso, mergeDates, toIso, WEEKDAYS, weeklyDates } from '../lib/departureDates'
import { addDays, formatDay } from '../lib/tripFormat'

type Props = {
  value: string[]
  /** Уже створені виїзди: позначаються окремо. */
  existing: string[]
  /** Створені дати не можна зняти: тут лише додають нові. */
  addOnly?: boolean
  today: string
  busy?: boolean
  onApply: (dates: string[]) => void
  onClose: () => void
}

const CLASS_NAMES = {
  root: 'relative text-sm',
  months: 'grid gap-6 md:grid-cols-2 [&>*:nth-child(3)]:hidden md:[&>*:nth-child(3)]:block',
  nav: 'absolute inset-x-0 top-0 z-10 flex justify-between pointer-events-none',
  button_previous: 'pointer-events-auto grid h-11 w-11 place-items-center rounded-lg hover:bg-sand-100 aria-disabled:opacity-30',
  button_next: 'pointer-events-auto grid h-11 w-11 place-items-center rounded-lg hover:bg-sand-100 aria-disabled:opacity-30',
  chevron: 'h-5 w-5 fill-current',
  month_caption: 'flex h-11 items-center justify-center font-semibold first-letter:uppercase',
  month_grid: 'w-full table-fixed border-collapse',
  weekday: 'h-9 text-xs font-medium text-muted',
  day: 'p-0.5 text-center',
  day_button: 'min-h-11 w-full rounded-lg hover:bg-teal/15 disabled:cursor-not-allowed disabled:hover:bg-transparent',
  selected: '[&>button]:bg-teal-deep [&>button]:text-white [&>button]:hover:bg-teal-deep',
  disabled: 'text-muted opacity-50',
  today: '[&>button]:font-bold [&>button]:underline',
  outside: 'invisible',
}

/** Календар виїздів. Зміни діють лише після «Застосувати». */
export default function DepartureCalendar({ value, existing, addOnly, today, busy, onApply, onClose }: Props) {
  const [dates, setDates] = useState(value)
  const [repeat, setRepeat] = useState(false)
  const [from, setFrom] = useState(today)
  const [to, setTo] = useState(addDays(today, 30))
  const [days, setDays] = useState<number[]>([])
  const last = addDays(today, 365)
  const created = new Set(existing)
  const added = dates.filter((d) => !created.has(d))
  const matching = weeklyDates(from < today ? today : from, to > last ? last : to, days)
  const small = 'btn-secondary min-h-11'

  return (
    <div role="group" aria-label="Календар виїздів" className="space-y-4 rounded-2xl border border-border bg-white p-3 sm:p-4">
      <DayPicker
        mode="multiple"
        locale={uk}
        weekStartsOn={1}
        numberOfMonths={2}
        defaultMonth={fromIso(added[0] ?? dates[0] ?? today)}
        startMonth={fromIso(today)}
        endMonth={fromIso(last)}
        selected={dates.map(fromIso)}
        onSelect={(next) => setDates(mergeDates((next ?? []).map(toIso)))}
        disabled={[{ before: fromIso(today) }, { after: fromIso(last) }, ...(addOnly ? existing.map(fromIso) : [])]}
        modifiers={{ created: existing.map(fromIso) }}
        modifiersClassNames={{ created: '[&>button]:ring-2 [&>button]:ring-inset [&>button]:ring-teal' }}
        classNames={CLASS_NAMES}
        labels={{
          labelPrevious: () => 'Попередній місяць',
          labelNext: () => 'Наступний місяць',
          labelNav: () => 'Місяці',
          labelDayButton: (date, m) => `${formatDay(toIso(date))}${m.created ? ', виїзд створено' : ''}${m.selected ? ', обрано' : ''}`,
        }}
      />
      {existing.length > 0 && (
        <p className="flex items-center gap-2 text-sm text-muted">
          <span aria-hidden className="h-4 w-4 rounded ring-2 ring-inset ring-teal" /> уже створені виїзди
        </p>
      )}

      <label className="flex min-h-11 items-center gap-2 text-sm font-medium">
        <input type="checkbox" className="h-5 w-5 accent-teal-deep" checked={repeat} onChange={(e) => setRepeat(e.target.checked)} />
        Повторювати щотижня
      </label>
      {repeat && (
        <div className="space-y-3 rounded-xl bg-sand-100 p-3 text-sm">
          <div className="grid gap-3 sm:grid-cols-2">
            <label className="block space-y-1">
              <span>З</span>
              <input className="input" type="date" min={today} max={last} value={from} onChange={(e) => setFrom(e.target.value)} />
            </label>
            <label className="block space-y-1">
              <span>По</span>
              <input className="input" type="date" min={from || today} max={last} value={to} onChange={(e) => setTo(e.target.value)} />
            </label>
          </div>
          <fieldset>
            <legend className="mb-1">Дні тижня</legend>
            <div className="flex flex-wrap gap-2">
              {WEEKDAYS.map((d) => (
                <label key={d.id} className={`flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border bg-white px-3 ${days.includes(d.id) ? 'border-teal-deep' : 'border-border'}`}>
                  <input
                    type="checkbox"
                    className="accent-teal-deep"
                    checked={days.includes(d.id)}
                    onChange={() => setDays((all) => (all.includes(d.id) ? all.filter((x) => x !== d.id) : [...all, d.id]))}
                  />
                  {d.name}
                </label>
              ))}
            </div>
          </fieldset>
          <button type="button" className={small} disabled={!matching.length} onClick={() => setDates((all) => mergeDates(all, matching))}>
            Позначити дати{matching.length > 0 && `: ${matching.length}`}
          </button>
          <p className="text-muted">Позначені дні можна зняти в календарі, а окремі — додати.</p>
        </div>
      )}

      <div className="flex flex-wrap items-center gap-2 border-t border-border pt-3">
        <p role="status" className="mr-auto text-sm font-medium">Обрано дат: {addOnly ? added.length : dates.length}</p>
        <button type="button" className="min-h-11 px-3 text-sm hover:underline" onClick={() => setDates(addOnly ? existing : [])}>Очистити</button>
        <button type="button" className={small} onClick={onClose}>Скасувати</button>
        <button
          type="button"
          className="min-h-11 rounded-xl bg-teal-deep px-5 font-medium text-white transition hover:brightness-90 disabled:opacity-50"
          disabled={busy || (addOnly && !added.length)}
          onClick={() => onApply(addOnly ? added : dates)}
        >
          Застосувати
        </button>
      </div>
    </div>
  )
}
