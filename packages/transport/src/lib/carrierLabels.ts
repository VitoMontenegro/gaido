import type { CarrierContactChannel, CarrierType } from '@gaido/api-client/api/types/carrier'
import type { TransportListing } from '@gaido/api-client/api/types/transport'

const carrierTypeNames: Record<CarrierType, string> = {
  company: 'Компанія',
  fop: 'ФОП',
  private: 'Приватна особа',
  individual: 'Приватна особа',
}

export function carrierTypeLabel(ride: Pick<TransportListing, 'company_name' | 'carrier_type'>): string {
  if (ride.carrier_type && ride.carrier_type in carrierTypeNames) {
    return carrierTypeNames[ride.carrier_type as CarrierType]
  }
  if (ride.company_name?.trim()) return 'Компанія'
  return ''
}

export function verificationBadge(status?: string): string | null {
  if (status === 'verified') return '✓ верифіковано'
  return null
}

export { carrierTypeNames }

export const vehicleTypeNames: Record<string, string> = {
  bus: 'Автобус',
  minibus: 'Мікроавтобус',
  minivan: 'Мінівен',
  car: 'Легковий автомобіль',
}

export const contactNames: Record<CarrierContactChannel, string> = {
  phone: 'Телефон',
  email: 'Email',
  telegram: 'Telegram',
  whatsapp: 'WhatsApp',
  viber: 'Viber',
}

export function plural(n: number, one: string, few: string, many: string) {
  const tail = n % 10
  const teen = n % 100 >= 11 && n % 100 <= 14
  return `${n} ${!teen && tail === 1 ? one : !teen && tail >= 2 && tail <= 4 ? few : many}`
}

export function formatExperience(years = 0, months = 0): string {
  return [years > 0 && plural(years, 'рік', 'роки', 'років'), months > 0 && plural(months, 'місяць', 'місяці', 'місяців')]
    .filter(Boolean)
    .join(' ')
}
