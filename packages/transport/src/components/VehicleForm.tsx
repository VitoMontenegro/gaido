import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { formatApiError, resolveMediaUrl } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { CarrierVehicle, CarrierVehicleInput } from '@gaido/api-client/api/types/carrier'
import { vehicleTypeNames } from '../lib/carrierLabels'

const MAX_PHOTOS = 10

type Props = { initial?: CarrierVehicle; onSaved: () => void; onCancel: () => void }

export default function VehicleForm({ initial, onSaved, onCancel }: Props) {
  const [brand, setBrand] = useState(initial?.brand ?? '')
  const [model, setModel] = useState(initial?.model ?? '')
  const [year, setYear] = useState(String(initial?.year ?? ''))
  const [seats, setSeats] = useState(String(initial?.seats ?? ''))
  const [type, setType] = useState(initial?.vehicle_type ?? 'minivan')
  const [photos, setPhotos] = useState<string[]>(
    initial?.photos?.length ? initial.photos.map((p) => p.storage_key) : initial?.photo_url ? [initial.photo_url] : [],
  )
  const [cover, setCover] = useState(initial?.photo_url ?? '')
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState('')
  const coverKey = photos.includes(cover) ? cover : photos[0]

  const save = useMutation({
    mutationFn: async () => {
      const body: CarrierVehicleInput = {
        brand,
        model,
        year: Number(year),
        seats: Number(seats),
        vehicle_type: type,
        photos,
        cover: coverKey,
        is_primary: initial?.is_primary,
      }
      if (initial) await carrierApi.updateVehicle(initial.id, body)
      else await carrierApi.createVehicle(body)
    },
    onSuccess: onSaved,
  })

  const upload = async (files: File[]) => {
    setUploading(true)
    setUploadError('')
    try {
      for (const file of files) {
        const { public_key } = await transportApi.uploadPhoto(file)
        setPhotos((prev) => (prev.length < MAX_PHOTOS ? [...prev, public_key] : prev))
      }
    } catch (e) {
      setUploadError(formatApiError(e))
    } finally {
      setUploading(false)
    }
  }

  const move = (index: number, shift: number) =>
    setPhotos((prev) => {
      const next = [...prev]
      ;[next[index], next[index + shift]] = [next[index + shift], next[index]]
      return next
    })

  const button = 'min-h-11 min-w-11 rounded-lg border border-current px-2 text-sm transition-colors hover:bg-tint disabled:opacity-40'

  return (
    <form
      className="card space-y-4 p-5"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <h2 className="font-medium">{initial ? 'Редагування авто' : 'Нове авто'}</h2>
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="space-y-1 text-sm">
          <span>Тип транспорту *</span>
          <select className="input" value={type} onChange={(e) => setType(e.target.value)}>
            {!vehicleTypeNames[type] && <option value={type}>{type}</option>}
            {Object.entries(vehicleTypeNames).map(([value, name]) => (
              <option key={value} value={value}>
                {name}
              </option>
            ))}
          </select>
        </label>
        <label className="space-y-1 text-sm">
          <span>Марка *</span>
          <input className="input" required maxLength={100} value={brand} onChange={(e) => setBrand(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>Модель *</span>
          <input className="input" required maxLength={100} value={model} onChange={(e) => setModel(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>Рік випуску *</span>
          <input className="input" type="number" required min={1950} max={new Date().getFullYear()} value={year} onChange={(e) => setYear(e.target.value)} />
        </label>
        <label className="space-y-1 text-sm">
          <span>Пасажирських місць (без водіїв) *</span>
          <input className="input" type="number" required min={1} max={100} value={seats} onChange={(e) => setSeats(e.target.value)} />
        </label>
      </div>

      <fieldset className="space-y-2">
        <legend className="text-sm font-medium">Фото кузова та салону (до {MAX_PHOTOS})</legend>
        <ul className="grid gap-3 sm:grid-cols-2">
          {photos.map((key, i) => (
            <li key={key} className="card-flat space-y-2 p-2">
              <img src={resolveMediaUrl(key)} alt={`Фото ${i + 1}`} className="h-32 w-full rounded object-cover" />
              <label className="flex min-h-11 items-center gap-2 text-sm">
                <input type="radio" name={`cover-${initial?.id ?? 'new'}`} checked={coverKey === key} onChange={() => setCover(key)} />
                Обкладинка
              </label>
              <div className="flex gap-2">
                <button type="button" className={`${button} text-teal-deep`} disabled={i === 0} onClick={() => move(i, -1)} aria-label={`Фото ${i + 1}: раніше`}>
                  ←
                </button>
                <button type="button" className={`${button} text-teal-deep`} disabled={i === photos.length - 1} onClick={() => move(i, 1)} aria-label={`Фото ${i + 1}: пізніше`}>
                  →
                </button>
                <button type="button" className={`${button} text-red-700`} onClick={() => setPhotos((prev) => prev.filter((k) => k !== key))}>
                  Видалити
                </button>
              </div>
            </li>
          ))}
        </ul>
        {photos.length < MAX_PHOTOS && (
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            multiple
            disabled={uploading}
            aria-label="Додати фото"
            onChange={(e) => {
              const files = Array.from(e.target.files ?? [])
              e.target.value = ''
              void upload(files)
            }}
          />
        )}
        {uploading && <p className="text-sm text-muted">Завантаження фото…</p>}
      </fieldset>

      {(uploadError || save.isError) && (
        <p className="text-sm text-red-600" role="alert">
          {uploadError || formatApiError(save.error)}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <button type="submit" className="btn-accent" disabled={save.isPending || uploading}>
          Зберегти авто
        </button>
        <button type="button" className="btn-secondary" onClick={onCancel}>
          Скасувати
        </button>
      </div>
    </form>
  )
}
