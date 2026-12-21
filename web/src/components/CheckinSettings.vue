<script setup>
// Pengaturan radius check-in: jarak maksimal posisi teknisi dari titik lokasi pelanggan.
import { ref, onMounted } from 'vue'
import { api } from '../lib/api'
import { toast } from '../lib/ui'
import { useAuth } from '../stores/auth'
import Icon from './Icon.vue'
import UiNumber from './UiNumber.vue'

const auth = useAuth()
const radius = ref(200)
const busy = ref(false)
const error = ref('')
onMounted(async () => {
  try { radius.value = (await api('/settings/checkin')).radius_m } catch (e) { error.value = e.message }
})
async function save() {
  busy.value = true; error.value = ''
  try { radius.value = (await api('/settings/checkin', { method: 'PUT', body: { radius_m: Number(radius.value) } })).radius_m; toast('Radius check-in disimpan') } catch (e) { error.value = e.message } finally { busy.value = false }
}
</script>

<template>
  <div class="card">
    <div class="card-head"><span class="ic"><Icon name="map-pin" /></span><h3>Radius check-in</h3></div>
    <div class="card-body stack">
      <p class="muted">Saat teknisi menekan <b>Mulai kunjungan</b>, aplikasinya mencatat posisi GPS. Di detail kunjungan, posisi itu dibandingkan dengan titik lokasi pelanggan. Check-in yang lebih jauh dari radius ini ditandai merah di daftar dan detail kunjungan.</p>
      <p v-if="error" class="notice red"><Icon name="alert" />{{ error }}</p>
      <div class="field" style="max-width: 260px"><span>Radius (meter)</span><UiNumber v-model="radius" :min="10" :max="50000" :step="50" :disabled="!auth.isAdmin" /></div>
      <small class="muted">Saran: 100–300 m untuk kota. Akurasi GPS ponsel di dalam gedung bisa meleset 20–50 m.</small>
      <div v-if="auth.isAdmin"><button class="btn primary" :disabled="busy" @click="save"><Icon name="check" />Simpan radius</button></div>
    </div>
  </div>
</template>
