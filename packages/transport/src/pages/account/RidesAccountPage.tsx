import { Link, Navigate, Route, Routes, useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { formatApiError, resolveMediaUrl } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { MyTransportListing } from '@gaido/api-client/api/types/transport'
import { pageTitle } from '@gaido/site-urls/brand'
import RideEditor from '../../components/ride-editor/RideEditor'
import { contactNames } from '../../lib/carrierLabels'
import { rideStatus } from '../../lib/rideStatus'
import { Seo } from '../../lib/seo'
import { formatDay } from '../../lib/tripFormat'
import TransportNotices from '../../components/TransportNotices'
import RideDatesPage from './RideDatesPage'

const useRides = () => useQuery({ queryKey: ['my-transport-rides'], queryFn: () => transportApi.myRides() })
const useAccount = () => useQuery({ queryKey: ['carrier-account'], queryFn: () => carrierApi.account() })

function RideRow({ ride }: { ride: MyTransportListing }) {
  const stops = [...ride.stops].sort((a, b) => a.sort_order - b.sort_order)
  const status = rideStatus(ride)
  return (
    <li className="card flex flex-wrap gap-4 p-4">
      {ride.vehicle_photo_url && <img src={resolveMediaUrl(ride.vehicle_photo_url)} alt="" className="h-24 w-36 rounded-lg object-cover" />}
      <div className="min-w-0 flex-1 space-y-1 text-sm [overflow-wrap:anywhere]">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-base font-semibold text-ink">
            {stops.length > 1 ? `${stops[0].city_name} → ${stops[stops.length - 1].city_name}` : stops[0]?.city_name ?? 'Маршрут не вказано'}
          </h2>
          <span className={`rounded-full px-3 py-0.5 text-xs font-medium ${status.className}`}>{status.name}</span>
        </div>
        <p className="text-muted">{ride.vehicle_brand || 'Авто не обрано'}</p>
        {ride.status !== 'cancelled' && (
          <p>
            {ride.upcoming_dates.length ? `Найближчий виїзд: ${formatDay(ride.upcoming_dates[0])}` : 'Немає майбутніх виїздів'}
            {ride.upcoming_dates.length > 1 && ` · заплановано виїздів: ${ride.upcoming_dates.length}`}
          </p>
        )}
        {ride.status === 'needs_changes' && ride.reject_reason && <p className="text-red-700">Причина: {ride.reject_reason}</p>}
        <div className="flex flex-wrap gap-x-4">
          <Link to={`/account/rides/${ride.id}/edit`} className="flex min-h-11 items-center text-brand-700 hover:underline">Редагувати</Link>
          {ride.status !== 'cancelled' && (
            <Link to={`/account/rides/${ride.id}/dates`} className="flex min-h-11 items-center text-brand-700 hover:underline">Керувати датами</Link>
          )}
          {ride.status === 'published' && (
            <Link to={`/rides/${ride.id}`} className="flex min-h-11 items-center text-brand-700 hover:underline">Сторінка рейсу</Link>
          )}
        </div>
      </div>
    </li>
  )
}

function RidesListPage() {
  const { data, isLoading, isError, error } = useRides()
  return (
    <div className="space-y-6">
      <Seo title={pageTitle('Мої рейси')} path="/account/rides" noIndex />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="section-title-sm">Мої рейси</h1>
        <Link to="/account/rides/new" className="btn-accent min-h-11">Додати рейс</Link>
      </div>
      <TransportNotices kind="rides" />
      {isLoading && <p className="text-muted">Завантаження…</p>}
      {isError && <p role="alert" className="text-sm text-red-700">{formatApiError(error)}</p>}
      {data && (data.items.length ? (
        <ul className="space-y-3">{data.items.map((ride) => <RideRow key={ride.id} ride={ride} />)}</ul>
      ) : (
        <div className="card p-5 text-muted">
          У вас ще немає рейсів.{' '}
          <Link to="/account/rides/new" className="text-brand-700 hover:underline">Додати перший рейс</Link>
        </div>
      ))}
    </div>
  )
}

function RideNewPage() {
  const { data, isLoading, isError, error } = useAccount()
  if (isLoading) return <p className="text-muted">Завантаження…</p>
  if (isError) return <p role="alert" className="text-sm text-red-700">{formatApiError(error)}</p>
  if (!data?.profile) return <Navigate to="/account/carrier" replace state={{ next: '/account/rides/new' }} />
  return (
    <div className="space-y-4">
      <Seo title={pageTitle('Новий рейс')} path="/account/rides/new" noIndex />
      {Boolean(data.missing?.length) && (
        <p className="card p-4 text-sm">
          Чернетку можна зберегти вже зараз, а перед надсиланням на модерацію додайте у{' '}
          <Link to="/account/carrier" state={{ next: '/account/rides/new' }} className="text-brand-700 underline">профіль</Link>:{' '}
          {data.missing!.map((k) => contactNames[k]).join(', ')}.
        </p>
      )}
      <RideEditor account={data} />
    </div>
  )
}

function RidePage({ page }: { page: 'edit' | 'dates' }) {
  const rideId = Number(useParams().id)
  const rides = useRides()
  const account = useAccount()
  const error = rides.error ?? account.error
  if (error) return <p role="alert" className="text-sm text-red-700">{formatApiError(error)}</p>
  if (!rides.data || !account.data) return <p className="text-muted">Завантаження…</p>
  const ride = rides.data.items.find((r) => r.id === rideId)
  if (!ride) return <p className="text-muted">Рейс не знайдено</p>
  if (page === 'dates') return <RideDatesPage ride={ride} account={account.data} />
  return (
    <>
      <Seo title={pageTitle('Редагування рейсу')} path={`/account/rides/${rideId}/edit`} noIndex />
      <RideEditor key={`${ride.id}-${ride.revision}-${ride.status}`} initial={ride} account={account.data} />
    </>
  )
}

export default function RidesAccountPage() {
  return (
    <Routes>
      <Route index element={<RidesListPage />} />
      <Route path="new" element={<RideNewPage />} />
      <Route path=":id/edit" element={<RidePage page="edit" />} />
      <Route path=":id/dates" element={<RidePage page="dates" />} />
      <Route path=":id/dates/:departureId" element={<RidePage page="dates" />} />
    </Routes>
  )
}
