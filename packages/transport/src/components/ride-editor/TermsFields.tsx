import { Link } from 'react-router-dom'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import type { CarrierVehicle } from '@gaido/api-client/api/types/carrier'
import { plural } from '../../lib/carrierLabels'
import type { RideForm } from '../../lib/rideEditor'
import { Choice, FieldError, invalid } from './fields'

type Props = {
  form: RideForm
  vehicles: CarrierVehicle[]
  errors: Record<string, string>
  update: (change: (form: RideForm) => RideForm) => void
}

/** Авто, водії, тип поїздки, посилки й додаткова інформація — для рейсу та окремого виїзду. */
export default function TermsFields({ form, vehicles, errors, update }: Props) {
  const vehicle = vehicles.find((v) => v.id === form.vehicleId)
  const set = (patch: Partial<RideForm>) => update((f) => ({ ...f, ...patch }))

  return (
    <>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        {vehicle?.photo_url && <img src={resolveMediaUrl(vehicle.photo_url)} alt="" className="h-24 w-36 shrink-0 rounded-xl object-cover" />}
        <label className="block min-w-0 flex-1 space-y-1 text-sm">
          <span className="font-medium">Автомобіль *</span>
          <select
            className="input"
            value={vehicle?.id ?? ''}
            onChange={(e) => set({ vehicleId: Number(e.target.value) || null })}
            {...invalid(errors, 'vehicle_id')}
          >
            <option value="">Оберіть авто</option>
            {vehicles.map((v) => (
              <option key={v.id} value={v.id}>
                {[`${v.brand} ${v.model}`.trim(), v.year, plural(v.seats, 'місце', 'місця', 'місць')].filter(Boolean).join(' • ')}
              </option>
            ))}
          </select>
          <FieldError errors={errors} field="vehicle_id" />
        </label>
        <label className="block space-y-1 text-sm sm:w-32">
          <span className="font-medium">Водіїв *</span>
          <select
            className="input"
            value={form.drivers ?? ''}
            onChange={(e) => set({ drivers: Number(e.target.value) || null })}
            {...invalid(errors, 'drivers_count')}
          >
            <option value="">—</option>
            {Array.from({ length: 10 }, (_, i) => (
              <option key={i} value={i + 1}>{i + 1}</option>
            ))}
          </select>
          <FieldError errors={errors} field="drivers_count" />
        </label>
      </div>
      {!vehicles.length && (
        <p className="text-sm text-muted">
          У вас ще немає авто. Збережіть чернетку і{' '}
          <Link to="/account/vehicles" className="text-brand-700 underline">додайте авто</Link>.
        </p>
      )}

      <div className="grid gap-5 sm:grid-cols-2">
        <Choice
          legend="Тип поїздки"
          name="trip-type"
          value={form.tripType}
          options={[{ value: 'regular' as const, label: 'Регулярний рейс' }, { value: 'occasional' as const, label: 'Попутник' }]}
          onChange={(tripType) => set({ tripType })}
          errors={errors}
          field="trip_type"
        />
        <Choice
          legend="Беру посилки"
          name="parcels"
          value={form.parcels}
          options={[{ value: true, label: 'Так' }, { value: false, label: 'Ні' }]}
          onChange={(parcels) => set({ parcels })}
          errors={errors}
          field="takes_parcels"
        />
      </div>
      <label className="block space-y-1 text-sm">
        <span className="font-medium">Додаткова інформація</span>
        <textarea
          className="input min-h-28"
          maxLength={5000}
          placeholder="Умови перевезення посилок, обмеження ваги, правила багажу, орієнтир для посадки"
          value={form.extraInfo}
          aria-describedby="extra-info-note"
          onChange={(e) => set({ extraInfo: e.target.value })}
        />
        <span id="extra-info-note" className="block text-muted">
          Цей текст бачать усі. Телефон та інші контакти вказуйте лише у профілі: там їх бачать тільки після входу.
        </span>
      </label>
    </>
  )
}
