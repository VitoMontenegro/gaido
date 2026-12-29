import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { toursApi } from '@gaido/api-client/api/tours'
import { pageTitle } from '@gaido/site-urls/brand'
import TourInquiryThread from '../../components/tours/TourInquiryThread'
import { Seo } from '../../lib/seo'
import { TourInquiryList } from '../organizer/OrganizerPages'

const TOURIST_STATUS_FILTERS = [
  { id: '', label: 'Усі' },
  { id: 'new', label: 'Нові' },
  { id: 'discussing', label: 'В роботі' },
  { id: 'pending', label: 'Очікують' },
  { id: 'booked', label: 'Підтверджені' },
  { id: 'archive', label: 'Архів' },
] as const

/** Заявки мандрівника на тури. */
export function TouristTourInquiriesPage() {
  const [params, setParams] = useSearchParams()
  const status = params.get('status') || ''
  const { data, isLoading } = useQuery({
    queryKey: ['my-tour-inquiries', status],
    queryFn: () => toursApi.myInquiries(status || undefined),
    refetchInterval: 30_000,
  })
  const items = data?.items ?? []
  return (
    <>
      <Seo title={pageTitle('Мої заявки на тури')} path="/account/tour-inquiries" noIndex />
      <div className="space-y-4">
        <h1 className="font-display text-2xl font-bold">Заявки на тури</h1>
        <div className="flex flex-wrap gap-2">
          {TOURIST_STATUS_FILTERS.map((f) => (
            <button
              key={f.id || 'all'}
              type="button"
              className={status === f.id ? 'btn-primary text-sm' : 'btn-secondary text-sm'}
              onClick={() => (f.id ? setParams({ status: f.id }) : setParams({}))}
            >
              {f.label}
            </button>
          ))}
        </div>
        {isLoading && <div className="card text-sm text-stone-500">Завантаження…</div>}
        {!isLoading && items.length === 0 && (
          <p className="card text-sm text-stone-600">
            {status ? 'Заявок із таким статусом немає.' : 'Поки немає заявок. Оберіть дату на сторінці тура й натисніть «Залишити заявку».'}{' '}
            <Link to="/tours" className="text-teal-deep hover:underline">
              До турів →
            </Link>
          </p>
        )}
        <TourInquiryList items={items} viewer="tourist" hrefFor={(i) => `/account/tour-inquiries/${i.id}`} />
        <Link to="/account/inquiries" className="inline-block text-sm text-teal-deep hover:underline">
          Перейти до заявок на екскурсії →
        </Link>
      </div>
    </>
  )
}

export function TouristTourInquiryThreadPage() {
  const id = Number(useParams().id)
  return (
    <>
      <Seo title={pageTitle('Чат з організатором')} path="/account/tour-inquiries" noIndex />
      {id ? <TourInquiryThread inquiryId={id} viewer="tourist" /> : <p>Невірний запит.</p>}
    </>
  )
}
