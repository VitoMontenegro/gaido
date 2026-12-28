import type { CarrierDocumentType } from './api/types/carrier'

export const carrierDocumentNames: Record<CarrierDocumentType, string> = {
  passport: 'Паспорт',
  vehicle_registration: 'Свідоцтво про реєстрацію автомобіля (техпаспорт)',
  fop_registration: 'Свідоцтво про державну реєстрацію ФОП',
  company_registration: 'Свідоцтво про державну реєстрацію ТОВ',
  transport_license: 'Ліцензія на перевезення',
}

const formats: Record<string, string> = { 'application/pdf': 'PDF', 'image/jpeg': 'JPG', 'image/png': 'PNG', 'image/webp': 'WebP' }

export function formatCarrierDocument(doc: { mime_type?: string; size_bytes?: number; uploaded_at?: string }): string {
  const bytes = doc.size_bytes ?? 0
  return [
    formats[doc.mime_type ?? ''],
    bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} КБ` : `${(bytes / 1024 / 1024).toFixed(1).replace('.', ',')} МБ`,
    doc.uploaded_at && new Date(doc.uploaded_at).toLocaleDateString('uk-UA'),
  ].filter(Boolean).join(' · ')
}
