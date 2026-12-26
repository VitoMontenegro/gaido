import { useCallback, useState } from 'react'

export type GeoPoint = { lat: number; lng: number }

const STORAGE_KEY = 'gaido_servis_geo'

function loadPoint(): GeoPoint | null {
  try {
    const point = JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? 'null') as GeoPoint | null
    return point && Number.isFinite(point.lat) && Number.isFinite(point.lng) ? point : null
  } catch {
    return null
  }
}

/** ~100 м: для сортування досить, а точне місце користувача нікуди не потрапляє. */
const round = (v: number) => Math.round(v * 1000) / 1000

/**
 * Місце користувача для «Поруч зі мною». Запит іде лише з request(), тобто після кліку.
 * Координати живуть до закриття вкладки й не пишуться в адресу.
 */
export function useGeoPoint() {
  const [point, setPoint] = useState<GeoPoint | null>(loadPoint)
  const [status, setStatus] = useState<'idle' | 'pending' | 'error'>('idle')

  const request = useCallback(
    () =>
      new Promise<boolean>((resolve) => {
        const fail = () => {
          setStatus('error')
          resolve(false)
        }
        if (!navigator.geolocation) return fail()
        setStatus('pending')
        navigator.geolocation.getCurrentPosition(
          ({ coords }) => {
            const next = { lat: round(coords.latitude), lng: round(coords.longitude) }
            try {
              sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next))
            } catch {
              /* приватний режим */
            }
            setPoint(next)
            setStatus('idle')
            resolve(true)
          },
          fail,
          { enableHighAccuracy: false, timeout: 10_000, maximumAge: 300_000 },
        )
      }),
    [],
  )

  return { point, status, request }
}
