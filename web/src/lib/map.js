// Peta Leaflet + OpenStreetMap (gratis, tanpa kunci API). Dipakai untuk memilih titik lokasi
// pelanggan dan menampilkan posisi check-in teknisi.
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

export const DEFAULT_CENTER = [-6.732, 108.552] // Cirebon

export function createMap(el, { center = DEFAULT_CENTER, zoom = 12 } = {}) {
  const map = L.map(el, { center, zoom, scrollWheelZoom: false, attributionControl: true })
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; OpenStreetMap',
  }).addTo(map)
  // Peta di dalam modal/tab baru tampil benar setelah ukurannya diketahui.
  setTimeout(() => map.invalidateSize(), 120)
  return map
}

/** Ikon penanda berbentuk pin (CSS, tanpa file gambar). tone: green | gold | red */
export function pin(tone = 'green', label = '') {
  return L.divIcon({
    className: 'map-pin-wrap',
    html: `<span class="map-pin ${tone}">${label ? `<b>${label}</b>` : ''}</span>`,
    iconSize: [30, 40],
    iconAnchor: [15, 38],
    popupAnchor: [0, -34],
  })
}

/** Membaca koordinat dari teks: "-6.73, 108.55" atau link Google Maps (…/@-6.73,108.55,17z, ?q=…, !3d…!4d…). */
export function parseCoords(text) {
  if (!text) return null
  const t = decodeURIComponent(String(text)).trim()
  const pats = [
    /!3d(-?\d+(?:\.\d+)?)!4d(-?\d+(?:\.\d+)?)/,
    /@(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?)/,
    /[?&](?:q|query|ll|destination)=(-?\d+(?:\.\d+)?),\s*(-?\d+(?:\.\d+)?)/,
    /^(-?\d+(?:\.\d+)?)\s*[,;\s]\s*(-?\d+(?:\.\d+)?)$/,
  ]
  for (const p of pats) {
    const m = t.match(p)
    if (m) {
      const lat = Number(m[1]), lng = Number(m[2])
      if (Math.abs(lat) <= 90 && Math.abs(lng) <= 180) return { lat, lng }
    }
  }
  return null
}

export const gmapsUrl = (lat, lng) => `https://www.google.com/maps/search/?api=1&query=${lat},${lng}`

/** Jarak dua titik (meter), rumus haversine. */
export function distanceM(a, b) {
  const R = 6371000, rad = (d) => (d * Math.PI) / 180
  const dLat = rad(b.lat - a.lat), dLng = rad(b.lng - a.lng)
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(rad(a.lat)) * Math.cos(rad(b.lat)) * Math.sin(dLng / 2) ** 2
  return 2 * R * Math.asin(Math.sqrt(h))
}

export function fmtDistance(m) {
  if (m == null) return '-'
  return m < 1000 ? `${Math.round(m)} m` : `${(m / 1000).toFixed(m < 10000 ? 1 : 0).replace('.', ',')} km`
}

export { L }
