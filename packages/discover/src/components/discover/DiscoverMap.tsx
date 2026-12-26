import { useNavigate } from 'react-router-dom'
import type { BusinessMapPoint } from '@gaido/api-client/api/types/businesses'
import { servicesUrl } from '@gaido/site-urls/site'
import LeafletMap from '../map/LeafletMap'

const FIT = { singleZoom: 13, maxZoom: 14, padding: [56, 56] as [number, number] }

function line(text: string, className = '') {
  const el = document.createElement('div')
  el.textContent = text
  el.className = className
  return el
}

function place(p: BusinessMapPoint) {
  return [p.city_name, p.label !== p.city_name && p.label].filter(Boolean).join(' · ')
}

/** Карта бізнесів на весь доступний простір. Однакові координати групуються. */
export default function DiscoverMap({ points }: { points: BusinessMapPoint[] }) {
  const navigate = useNavigate()

  const popup = (p: BusinessMapPoint) => {
    const path = `/provider/${encodeURIComponent(p.slug)}`
    const root = document.createElement('div')
    root.className = 'space-y-1 text-sm'
    const link = document.createElement('a')
    link.href = servicesUrl(path)
    link.textContent = 'Детальніше'
    link.setAttribute('aria-label', `Детальніше: ${p.name}`)
    link.className = 'inline-block pt-1 font-medium underline'
    link.style.color = 'var(--color-ink)'
    link.addEventListener('click', (e) => {
      if (e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return
      e.preventDefault()
      navigate(path)
    })
    root.append(line(p.name, 'text-base font-medium'), line(p.category.name, 'text-muted'), line(place(p)))
    if (p.precision !== 'exact') {
      root.append(line(p.precision === 'city' ? 'Точну адресу не вказано' : 'Розташування приблизне', 'text-muted'))
    }
    root.append(link)
    return root
  }

  return (
    <LeafletMap
      points={points}
      fitOptions={FIT}
      cluster
      fill
      showAttribution={false}
      getTooltip={(p) => p.name}
      renderPopup={popup}
    />
  )
}
