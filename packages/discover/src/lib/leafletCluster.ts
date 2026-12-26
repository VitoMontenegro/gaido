import L from 'leaflet'
import 'leaflet.markercluster'
import 'leaflet.markercluster/dist/MarkerCluster.css'

function clusterIcon(cluster: L.MarkerCluster): L.DivIcon {
  const count = cluster.getChildCount()
  const [size, dim] = count < 10 ? ['sm', 36] : count < 30 ? ['md', 44] : ['lg', 52]
  return L.divIcon({
    html: `<span>${count}</span>`,
    className: `leaflet-div-icon gaido-cluster gaido-cluster--${size}`,
    iconSize: [dim, dim] as [number, number],
    iconAnchor: [dim / 2, dim / 2] as [number, number],
  })
}

/**
 * Групування маркерів каталогу. На відміну від карти гідів, не вимикається на жодному
 * масштабі: бізнеси без точної адреси стоять в одній точці (центр міста),
 * і розкрити їх можна лише «віялом» із групи.
 */
export function createMarkerClusterGroup(): L.MarkerClusterGroup {
  return L.markerClusterGroup({
    showCoverageOnHover: false,
    zoomToBoundsOnClick: true,
    spiderfyOnMaxZoom: true,
    maxClusterRadius: (zoom) => (zoom <= 5 ? 56 : zoom <= 11 ? 40 : 28),
    iconCreateFunction: clusterIcon,
  })
}
