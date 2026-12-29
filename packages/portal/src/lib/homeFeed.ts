import type { HomeFeedPrice } from '@gaido/api-client/api/types/home'

/** «від 200 €»; null — ціни немає. */
export function formatPriceFrom(price: HomeFeedPrice): string | null {
  if (!price) return null
  const options: Intl.NumberFormatOptions = { maximumFractionDigits: 2, minimumFractionDigits: 0 }
  let amount: string
  try {
    amount = new Intl.NumberFormat('uk-UA', { ...options, style: 'currency', currency: price.currency, currencyDisplay: 'narrowSymbol' }).format(price.amount)
  } catch {
    amount = `${new Intl.NumberFormat('uk-UA', options).format(price.amount)} ${price.currency}`.trim()
  }
  return `від ${amount}`
}

/** «1 день», «3 дні», «5 днів»; порожньо, якщо тривалість невідома. */
export function formatDays(days: number): string {
  if (!(days > 0)) return ''
  const form = new Intl.PluralRules('uk-UA').select(days)
  return `${days} ${form === 'one' ? 'день' : form === 'few' ? 'дні' : 'днів'}`
}
