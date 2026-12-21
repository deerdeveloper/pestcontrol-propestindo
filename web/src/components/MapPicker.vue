<script setup>
// Memilih titik lokasi: klik/geser penanda di peta, pakai GPS, tempel link Google Maps,
// atau isi latitude/longitude manual.
import { ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { createMap, pin, parseCoords, gmapsUrl, L } from '../lib/map'
import { toast } from '../lib/ui'
import Icon from './Icon.vue'

const props = defineProps({ lat: { type: [Number, String], default: null }, lng: { type: [Number, String], default: null } })
const emit = defineEmits(['update:lat', 'update:lng'])
const el = ref(null)
const paste = ref('')
const locating = ref(false)
let map = null
let marker = null

const round = (n) => Math.round(n * 1e6) / 1e6
function set(lat, lng, { pan = true } = {}) {
  emit('update:lat', round(lat))
  emit('update:lng', round(lng))
  place(lat, lng, pan)
}
function place(lat, lng, pan) {
  if (!map) return
  if (lat == null || lng == null) { marker?.remove(); marker = null; return }
  if (!marker) {
    marker = L.marker([lat, lng], { draggable: true, icon: pin('green') }).addTo(map)
    marker.on('dragend', () => { const p = marker.getLatLng(); set(p.lat, p.lng, { pan: false }) })
  } else marker.setLatLng([lat, lng])
  if (pan) map.setView([lat, lng], Math.max(map.getZoom(), 16))
}
onMounted(() => {
  const lat = Number(props.lat), lng = Number(props.lng)
  const has = props.lat != null && props.lng != null && props.lat !== '' && !Number.isNaN(lat) && !Number.isNaN(lng)
  map = createMap(el.value, has ? { center: [lat, lng], zoom: 17 } : {})
  map.on('click', (e) => set(e.latlng.lat, e.latlng.lng, { pan: false }))
  if (has) place(lat, lng, false)
})
onBeforeUnmount(() => map?.remove())
// Isian manual lat/lng ikut menggeser penanda.
watch(() => [props.lat, props.lng], ([a, b]) => {
  if (a == null || b == null || a === '' || b === '') return
  a = Number(a); b = Number(b)
  if (Number.isNaN(a) || Number.isNaN(b) || Math.abs(a) > 90 || Math.abs(b) > 180) return
  const cur = marker?.getLatLng()
  if (!cur || Math.abs(cur.lat - a) > 1e-7 || Math.abs(cur.lng - b) > 1e-7) place(a, b, true)
})

function usePaste() {
  const c = parseCoords(paste.value)
  if (!c) { toast('Koordinat tidak dikenali. Tempel link Google Maps atau "-6.73, 108.55".', 'error', 5000); return }
  set(c.lat, c.lng)
  paste.value = ''
}
function useGps() {
  if (!navigator.geolocation) { toast('Perangkat ini tidak mendukung GPS', 'error'); return }
  locating.value = true
  navigator.geolocation.getCurrentPosition(
    (p) => { locating.value = false; set(p.coords.latitude, p.coords.longitude); toast(`Lokasi didapat (akurasi ±${Math.round(p.coords.accuracy)} m)`) },
    () => { locating.value = false; toast('Tidak bisa mengambil lokasi. Izinkan akses lokasi di browser.', 'error', 5000) },
    { enableHighAccuracy: true, timeout: 15000 },
  )
}
function clear() { emit('update:lat', null); emit('update:lng', null); place(null, null) }
</script>

<template>
  <div class="map-picker">
    <div ref="el" class="map-box" />
    <p class="map-hint"><Icon name="map-pin" :size="14" />Klik peta atau geser penanda ke titik lokasi.</p>
    <div class="map-tools">
      <div class="paste">
        <input v-model="paste" placeholder="Tempel link Google Maps / koordinat" @keydown.enter.prevent="usePaste" />
        <button type="button" class="btn sm" :disabled="!paste.trim()" @click="usePaste">Pakai</button>
      </div>
      <button type="button" class="btn sm" :disabled="locating" @click="useGps"><Icon name="radar" :size="15" />{{ locating ? 'Mencari…' : 'Lokasi saya' }}</button>
      <a v-if="lat != null && lng != null && lat !== ''" class="btn sm ghost" :href="gmapsUrl(lat, lng)" target="_blank" rel="noopener"><Icon name="globe" :size="15" />Google Maps</a>
      <button v-if="lat != null && lat !== ''" type="button" class="btn sm ghost danger" @click="clear"><Icon name="x" :size="15" />Hapus titik</button>
    </div>
  </div>
</template>
