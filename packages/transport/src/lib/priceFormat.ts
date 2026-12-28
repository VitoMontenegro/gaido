import type { TransportPopularRoute } from '@gaido/api-client/api/types/transport'

const CURRENCY_LABEL: Record<string, string> = { UAH: 'грн', EUR: '€', USD: '$', PLN: 'zł' }

const amountFormat = new Intl.NumberFormat('uk-UA', { maximumFractionDigits: 2 })

/** «від 1 200 грн», для ціни за весь автомобіль — «від 400 € за авто». */
export function formatPriceFrom({ amount, currency, unit }: TransportPopularRoute['prices'][number]) {
  const code = currency.toUpperCase()
  const price = `від\u00a0${amountFormat.format(amount)}\u00a0${CURRENCY_LABEL[code] ?? code}`
  return unit === 'vehicle' ? `${price} за\u00a0авто` : price
}
