export const NOTIFICATION_LABELS: Record<string, string> = {
  EXCURSION_APPROVED: 'Екскурсію схвалено',
  EXCURSION_REJECTED: 'Екскурсію відхилено',
  SUBSCRIPTION_ACTIVATED: 'Підписку активовано',
  SUBSCRIPTION_EXPIRED: 'Підписка закінчилась',
  NEW_REVIEW: 'Новий відгук',
  INQUIRY_NEW: 'Нова заявка від туриста',
  INQUIRY_MESSAGE: 'Нове повідомлення в заявці',
  INQUIRY_HELP: 'Запит допомоги в чаті',
  INQUIRY_UPDATE: 'Оновлення заявки',
  REVIEW_COMMENT: 'Відповідь на відгук',
  REVIEW_DISPUTE: 'Оскарження відгуку',
  TOUR_INQUIRY_NEW: 'Нова заявка на тур',
  TOUR_INQUIRY_MESSAGE: 'Нове повідомлення в заявці на тур',
  TOUR_INQUIRY_UPDATE: 'Оновлення заявки на тур',
  TOUR_REVIEW_REQUESTED: 'Тур очікує погодження',
  TOUR_APPROVED: 'Тур погоджено',
  TOUR_REJECTED: 'Тур відхилено',
  TOUR_UNPUBLISHED: 'Тур знято з публікації',
  JOB_EXPIRING: 'Термін вакансії спливає',
  CLASSIFIED_PUBLISHED: 'Оголошення опубліковано',
  CLASSIFIED_REJECTED: 'Оголошення відхилено',
  CLASSIFIED_UNPUBLISHED: 'Оголошення знято з публікації',
  CLASSIFIED_EXPIRING: 'Термін оголошення спливає',
}

export type InquiryNotifPayload = {
  inquiry_id?: number
  tour_inquiry_id?: number
  tour_id?: number
  guide_id?: number
  status?: string
  review_id?: number
  guide_name?: string
  excursion_title?: string
  text_preview?: string
  rating?: number
}

export function parseNotificationPayload(raw: string): InquiryNotifPayload | null {
  try {
    return JSON.parse(raw) as InquiryNotifPayload
  } catch {
    return null
  }
}

export function notificationHref(type: string, payload: string, isGuide: boolean, isAdmin: boolean) {
  const data = parseNotificationPayload(payload)
  if (data?.tour_inquiry_id) {
    // Організатору — у кабінет турів, мандрівнику — у його заявки.
    if (type === 'TOUR_INQUIRY_NEW') return `/account/tours/inquiries/${data.tour_inquiry_id}`
    return `/account/tour-inquiries/${data.tour_inquiry_id}`
  }
  // Кабінет бізнесу живе в розділі /servis.
  if (type === 'JOB_EXPIRING') return '/account/provider#vakansii'
  // Оголошення форуму теж живуть у /servis.
  if (type.startsWith('CLASSIFIED_')) return '/account/ogoloshennia'
  if (type === 'TOUR_REVIEW_REQUESTED') return '/admin?tab=tours'
  if (type.startsWith('TOUR_') && data?.tour_id) return `/account/tours/${data.tour_id}/edit`
  if (data?.inquiry_id) {
    if (isAdmin && type === 'INQUIRY_HELP') return '/admin?tab=inquiries'
    if (isGuide) return `/account/guide/inquiries/${data.inquiry_id}`
    return `/account/inquiries/${data.inquiry_id}`
  }
  if (type === 'NEW_REVIEW' || type === 'REVIEW_COMMENT') return isGuide ? '/account/guide' : '/account'
  if (type.startsWith('EXCURSION_') || type.startsWith('SUBSCRIPTION_')) return '/account/guide'
  return null
}
