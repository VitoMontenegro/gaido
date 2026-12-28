import { addDays } from './tripFormat'

/** Дні тижня: 1 — понеділок … 7 — неділя. */
export const WEEKDAYS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Нд'].map((name, i) => ({ id: i + 1, name }))

export const weekday = (iso: string) => new Date(`${iso}T00:00:00Z`).getUTCDay() || 7

export const weekdayName = (iso: string) => WEEKDAYS[weekday(iso) - 1].name

/** Усі дати періоду включно, що припадають на вибрані дні тижня. */
export function weeklyDates(from: string, to: string, days: number[]) {
  const out: string[] = []
  if (!from || !to) return out
  for (let d = from; d <= to; d = addDays(d, 1)) if (days.includes(weekday(d))) out.push(d)
  return out
}

export const mergeDates = (...lists: string[][]) => [...new Set(lists.flat())].sort()

/** Дата з календаря браузера ↔ YYYY-MM-DD без зсуву через часовий пояс. */
export const toIso = (d: Date) => [d.getFullYear(), String(d.getMonth() + 1).padStart(2, '0'), String(d.getDate()).padStart(2, '0')].join('-')

export function fromIso(iso: string) {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y, m - 1, d)
}
