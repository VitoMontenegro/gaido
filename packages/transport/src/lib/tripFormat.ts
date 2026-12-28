import type { TransportPrice, TransportTripStop, TransportTripType } from '@gaido/api-client/api/types/transport'

const CURRENCY_LABEL: Record<string, string> = { UAH: 'грн', EUR: '€', USD: '$', PLN: 'zł' }

export const currencyLabel = (code: string) => CURRENCY_LABEL[code.toUpperCase()] ?? code.toUpperCase()

const amountFormat = (amount: number) =>
  new Intl.NumberFormat('uk-UA', { minimumFractionDigits: Number.isInteger(amount) ? 0 : 2, maximumFractionDigits: 2 }).format(amount)

export const PRICE_ON_REQUEST = 'Уточнити ціну у перевізника'

export const formatFare = ({ amount, currency }: TransportPrice) => `${amountFormat(amount)}\u00a0${currencyLabel(currency)}`

export const fareUnitNames = { seat: 'за пасажира', vehicle: 'за авто' } as const

export const tripTypeNames: Record<TransportTripType, string> = { regular: 'Регулярний рейс', occasional: 'Попутник' }

/** YYYY-MM-DD → 16.01.2027. */
export const formatDay = (iso: string) => iso.slice(0, 10).split('-').reverse().join('.')

/** YYYY-MM-DDTHH:MM → 07:00. */
export const formatTime = (local: string) => local.slice(11, 16)

export const addDays = (iso: string, days: number) => {
  const d = new Date(`${iso}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

export const kyivToday = () => new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Kyiv' }).format(new Date())

export function formatDuration(minutes: number) {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return [h > 0 && `${h}\u00a0год`, m > 0 && `${m}\u00a0хв`].filter(Boolean).join(' ') || '0\u00a0хв'
}

/** Мить у UTC (мс) для місцевого часу YYYY-MM-DDTHH:MM. */
export function localToUtc(local: string, timeZone: string) {
  const wall = Date.parse(`${local}:00Z`)
  const offset = (at: number) => {
    const p = Object.fromEntries(
      new Intl.DateTimeFormat('en-US', {
        timeZone, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
      })
        .formatToParts(at)
        .map((x) => [x.type, x.value]),
    )
    return Date.parse(`${p.year}-${p.month}-${p.day}T${p.hour}:${p.minute}:00Z`) - at
  }
  // Друга спроба потрібна біля переходу на літній чи зимовий час.
  const first = wall - offset(wall)
  return wall - offset(first)
}

/** Момент посадки: на зупинці без стоянки вказано лише один час. */
export const boardLocal = (s: TransportTripStop) => s.depart_local || s.arrive_local
export const alightLocal = (s: TransportTripStop) => s.arrive_local || s.depart_local
