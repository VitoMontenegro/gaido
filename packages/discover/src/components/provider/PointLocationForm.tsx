import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { catalogApi } from '@gaido/api-client/api/catalog'
import { discoverApi, providerApi } from '@gaido/api-client/api/discover'
import type { AddressVisibility } from '@gaido/api-client/api/types/discover'
import GeoCityPicker from '@gaido/ui-primitives/GeoCityPicker'
import LeafletMap from '../map/LeafletMap'

type Pin = { lat: number; lng: number }

export const VISIBILITY_LABELS: Record<AddressVisibility, string> = {
  exact: 'Точна адреса',
  district: 'Лише район',
  approximate: 'Приблизна точка',
  hidden: 'Адреса прихована',
}

const VISIBILITY_HINTS: Record<AddressVisibility, string> = {
  exact: 'Усі бачать адресу й точне місце на мапі.',
  district: 'Адресу не показуємо, точку зсуваємо лише трохи — приблизно на 200 м.',
  approximate: 'Адресу не показуємо, точка на мапі неточна: зсув невеликий, близько 200 м.',
  hidden: 'Єдиний спосіб повністю приховати адресу: на мапі буде лише центр міста.',
}

export default function PointLocationForm({ onSaved }: { onSaved: () => void }) {
  const [cityId, setCityId] = useState(0)
  const [address, setAddress] = useState('')
  const [pin, setPin] = useState<Pin | null>(null)
  const [hint, setHint] = useState('')
  const [chosenVisibility, setChosenVisibility] = useState<AddressVisibility | null>(null)
  // Поки автор не обрав сам: без адреси точне місце не показуємо.
  const visibility = chosenVisibility ?? (address.trim() ? 'exact' : 'district')

  const { data: city } = useQuery({
    queryKey: ['city-by-id', cityId],
    queryFn: () => catalogApi.cityById(cityId),
    enabled: cityId > 0,
  })

  const lookup = useMutation({
    mutationFn: () => {
      const q = city?.name ? `${address.trim()}, ${city.name}` : address.trim()
      return discoverApi.searchAddress(q, city?.country_slug)
    },
    onSuccess: (res) => {
      setPin({ lat: res.lat, lng: res.lng })
      if (res.address) setAddress(res.address)
      setHint('')
    },
    onError: () => setHint('Адресу не знайдено. Поставте точку кліком на карті.'),
  })

  const save = useMutation({
    mutationFn: () => {
      if (!pin) throw new Error('Поставте точку на карті')
      const label = address.trim() || city?.name || 'Точка'
      return providerApi.upsertPoint({
        label,
        address_text: address.trim(),
        district: city?.name ?? '',
        city_id: city?.id,
        latitude: pin.lat,
        longitude: pin.lng,
        address_visibility: visibility,
      })
    },
    onSuccess: () => {
      setAddress('')
      setPin(null)
      setHint('')
      setChosenVisibility(null)
      onSaved()
    },
  })

  const center = pin ?? (city && city.latitude && city.longitude ? { lat: city.latitude, lng: city.longitude } : null)

  const placePin = async (lat: number, lng: number) => {
    setPin({ lat, lng })
    try {
      const res = await discoverApi.reverseAddress(lat, lng)
      if (res.address) setAddress(res.address)
      if (cityId <= 0 && res.city_id) setCityId(res.city_id)
      setHint('')
    } catch {
      setHint('Координати збережено, адресу визначити не вдалося.')
    }
  }

  return (
    <form
      className="card-flat space-y-3 p-4 md:p-6"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <h3 className="text-base">Додати точку</h3>
      <div className="space-y-1">
        <p className="text-sm font-medium">Країна та місто</p>
        <GeoCityPicker
          value={cityId}
          required
          onChange={(id) => {
            setCityId(id)
            setPin(null)
          }}
        />
      </div>
      <label className="block space-y-1 text-sm">
        <span>Адреса</span>
        <div className="flex flex-wrap gap-2">
          <input
            className="input min-w-0 flex-1"
            placeholder="Вулиця, будинок"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
          />
          <button
            type="button"
            className="btn-secondary shrink-0"
            disabled={lookup.isPending || !address.trim()}
            onClick={() => lookup.mutate()}
          >
            {lookup.isPending ? '…' : 'Знайти'}
          </button>
        </div>
      </label>
      <LeafletMap
        compact
        points={pin ? [pin] : []}
        center={center}
        fitOptions={{ singleZoom: pin ? 16 : 12, maxZoom: 18 }}
        onMapClick={placePin}
      />
      <fieldset className="space-y-1">
        <legend className="text-sm font-medium">Що бачать відвідувачі</legend>
        {(Object.keys(VISIBILITY_LABELS) as AddressVisibility[]).map((value) => (
          <label key={value} className="flex min-h-10 items-start gap-3 py-1">
            <input
              type="radio"
              name="address_visibility"
              className="mt-0.5 h-5 w-5 shrink-0 accent-ink"
              checked={visibility === value}
              onChange={() => setChosenVisibility(value)}
            />
            <span className="text-sm">
              <span className="block font-medium text-ink">{VISIBILITY_LABELS[value]}</span>
              <span className="block text-muted">{VISIBILITY_HINTS[value]}</span>
            </span>
          </label>
        ))}
      </fieldset>
      {(hint || save.isError) && (
        <p className="text-sm text-red-700">
          {hint || (save.error instanceof Error ? save.error.message : 'Не вдалося зберегти')}
        </p>
      )}
      <button type="submit" className="btn-primary" disabled={save.isPending || !pin || !city}>
        {save.isPending ? 'Збереження…' : 'Зберегти точку'}
      </button>
    </form>
  )
}
