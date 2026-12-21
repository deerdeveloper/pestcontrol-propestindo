<script setup>
// Peta check-in: titik lokasi pelanggan, radius yang diizinkan, dan posisi teknisi saat check-in.
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { createMap, pin, L } from '../lib/map'

const props = defineProps({
  site: { type: Object, default: null }, // { lat, lng }
  checkin: { type: Object, default: null }, // { lat, lng }
  radius: { type: Number, default: 200 },
  inside: { type: Boolean, default: true },
})
const el = ref(null)
let map = null
onMounted(() => {
  const pts = [props.site, props.checkin].filter(Boolean)
  map = createMap(el.value, pts.length ? { center: [pts[0].lat, pts[0].lng], zoom: 16 } : {})
  const layers = []
  if (props.site) {
    layers.push(L.circle([props.site.lat, props.site.lng], { radius: props.radius, color: '#14632f', weight: 1.5, fillColor: '#1fa64a', fillOpacity: .12 }).addTo(map))
    layers.push(L.marker([props.site.lat, props.site.lng], { icon: pin('green') }).addTo(map).bindTooltip('Titik lokasi pelanggan'))
  }
  if (props.checkin) {
    layers.push(L.marker([props.checkin.lat, props.checkin.lng], { icon: pin(props.inside ? 'gold' : 'red', 'T') }).addTo(map).bindTooltip('Posisi teknisi saat check-in'))
  }
  if (layers.length > 1) setTimeout(() => map.fitBounds(L.featureGroup(layers).getBounds().pad(0.25), { maxZoom: 17 }), 150)
})
onBeforeUnmount(() => map?.remove())
</script>

<template><div ref="el" class="map-box sm" /></template>
