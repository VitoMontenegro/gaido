import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { formatApiError, resolveMediaUrl } from '@gaido/api-client/api/http'
import type { CarrierVehicle } from '@gaido/api-client/api/types/carrier'
import { pageTitle } from '@gaido/site-urls/brand'
import VehicleForm from '../../components/VehicleForm'
import { plural, vehicleTypeNames } from '../../lib/carrierLabels'
import { Seo } from '../../lib/seo'

function ArchiveVehicle({ vehicle, others, onDone, onCancel }: { vehicle: CarrierVehicle; others: CarrierVehicle[]; onDone: () => void; onCancel: () => void }) {
  const [replacement, setReplacement] = useState(0)
  const dates = [...new Set(vehicle.future_dates)]
  const archive = useMutation({ mutationFn: () => carrierApi.archiveVehicle(vehicle.id, replacement), onSuccess: onDone })

  return (
    <div className="space-y-3 rounded-lg bg-sand-100 p-3 text-sm">
      {dates.length > 0 ? (
        <>
          <p>Авто призначене на майбутні виїзди: {dates.map((d) => new Date(`${d}T00:00:00`).toLocaleDateString('uk-UA')).join(', ')}.</p>
          {others.length > 0 ? (
            <label className="block space-y-1">
              <span>Замінити на</span>
              <select className="input" value={replacement} onChange={(e) => setReplacement(Number(e.target.value))}>
                <option value={0}>Оберіть авто</option>
                {others.map((v) => (
                  <option key={v.id} value={v.id}>
                    {v.brand} {v.model} · {plural(v.seats, 'місце', 'місця', 'місць')}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <p>Спочатку додайте інше авто для заміни.</p>
          )}
        </>
      ) : (
        <p>Перенести авто в архів? Минулі рейси не зміняться.</p>
      )}
      {archive.isError && (
        <p className="text-red-600" role="alert">
          {formatApiError(archive.error)}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn-accent" disabled={archive.isPending || (dates.length > 0 && !replacement)} onClick={() => archive.mutate()}>
          В архів
        </button>
        <button type="button" className="btn-secondary" onClick={onCancel}>
          Скасувати
        </button>
      </div>
    </div>
  )
}

export default function VehiclesAccountPage() {
  const qc = useQueryClient()
  const { data, isLoading, isError, error } = useQuery({ queryKey: ['carrier-account'], queryFn: () => carrierApi.account() })
  const [editing, setEditing] = useState<number | 'new' | null>(null)
  const [archiving, setArchiving] = useState<number | null>(null)

  const done = () => {
    setEditing(null)
    setArchiving(null)
    void qc.invalidateQueries({ queryKey: ['carrier-account'] })
  }

  if (isLoading) return <p className="text-muted">Завантаження…</p>
  if (isError) return <p className="text-sm text-red-600">{formatApiError(error)}</p>

  const vehicles = data?.vehicles ?? []

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <Seo title={pageTitle('Мої авто')} path="/account/vehicles" noIndex />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="section-title-sm">Мої авто</h1>
        {data?.profile && editing !== 'new' && (
          <button type="button" className="btn-accent min-h-11" onClick={() => setEditing('new')}>
            Додати авто
          </button>
        )}
      </div>
      {!data?.profile && (
        <p className="card p-5 text-muted">
          Спочатку збережіть{' '}
          <Link to="/account/carrier" className="text-brand-700 hover:underline">
            профіль перевізника
          </Link>
          .
        </p>
      )}
      {editing === 'new' && <VehicleForm onSaved={done} onCancel={() => setEditing(null)} />}
      {data?.profile && !vehicles.length && editing !== 'new' && <p className="card p-5 text-muted">У вас ще немає авто.</p>}
      <ul className="space-y-3">
        {vehicles.map((v) =>
          editing === v.id ? (
            <li key={v.id}>
              <VehicleForm initial={v} onSaved={done} onCancel={() => setEditing(null)} />
            </li>
          ) : (
            <li key={v.id} className="card space-y-3 p-4">
              <div className="flex flex-wrap gap-4">
                {v.photo_url && <img src={resolveMediaUrl(v.photo_url)} alt="" className="h-24 w-36 rounded-lg object-cover" />}
                <div className="min-w-0 flex-1 basis-40 text-sm">
                  <p className="font-medium">
                    {v.brand} {v.model}
                    {v.year ? ` · ${v.year}` : ''}
                  </p>
                  <p className="text-muted">
                    {vehicleTypeNames[v.vehicle_type] ?? v.vehicle_type} · {plural(v.seats, 'пасажирське місце', 'пасажирські місця', 'пасажирських місць')}
                  </p>
                  <div className="flex gap-4">
                    <button type="button" className="min-h-11 text-brand-700 hover:underline" onClick={() => setEditing(v.id)}>
                      Редагувати
                    </button>
                    <button type="button" className="min-h-11 text-red-700 hover:underline" onClick={() => setArchiving(v.id)}>
                      В архів
                    </button>
                  </div>
                </div>
              </div>
              {archiving === v.id && (
                <ArchiveVehicle vehicle={v} others={vehicles.filter((o) => o.id !== v.id)} onDone={done} onCancel={() => setArchiving(null)} />
              )}
            </li>
          ),
        )}
      </ul>
    </div>
  )
}
