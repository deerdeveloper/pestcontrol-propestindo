<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../lib/api'
import { visitStatus, fmtDate, todayISO } from '../lib/labels'
import { visitTypeName, visitTypeOptions, loadVisitTypes } from '../lib/visitTypes'
import { toast } from '../lib/ui'
import Icon from '../components/Icon.vue'
import Modal from '../components/Modal.vue'
import StatusBadge from '../components/StatusBadge.vue'
import EmptyState from '../components/EmptyState.vue'
import UiSelect from '../components/UiSelect.vue'
import UiDate from '../components/UiDate.vue'

const route = useRoute()
const router = useRouter()
const visits = ref([])
const sites = ref([])
const customers = ref([])
const technicians = ref([])
const filter = reactive({ from: '', to: '', status: route.query.status || '', technician_id: '', region_id: '' })
const regions = ref([])
const q = ref('')
const form = ref(null)
const error = ref('')
const busy = ref(false)
const loading = ref(true)
const radius = ref(200)
api('/settings/checkin').then((r) => { if (r?.radius_m) radius.value = r.radius_m }).catch(() => {})
// Tanda check-in yang perlu dicek: di luar radius atau tanpa GPS.
function ciFlag(v) {
  if (!v.checked_in) return ''
  if (!v.checkin_has_gps) return 'Check-in tanpa GPS'
  if (v.checkin_distance_m != null && v.checkin_distance_m > radius.value) return `Check-in ${v.checkin_distance_m >= 1000 ? (v.checkin_distance_m / 1000).toFixed(1) + ' km' : v.checkin_distance_m + ' m'} dari lokasi`
  return ''
}

async function load() {
  const p = new URLSearchParams(Object.entries(filter).filter(([, v]) => v))
  visits.value = await api('/visits?' + p)
  loading.value = false
}
onMounted(async () => {
  // Status "menunggu review" ditampilkan semua tanggal; selain itu mulai awal bulan ini.
  if (!filter.status) filter.from = todayISO().slice(0, 8) + '01'
  ;[sites.value, customers.value, technicians.value] = await Promise.all([
    api('/master/sites'), api('/master/customers'), api('/users?role=technician'), loadVisitTypes(),
  ])
  regions.value = await api('/master/regions').catch(() => [])
  await load()
  if (route.query.new) { startNew(); router.replace({ query: {} }) }
})
const custName = (s) => customers.value.find((c) => c.id === s.customer_id)?.name || ''
const siteOptions = computed(() => sites.value.filter((s) => s.active !== false)
  .map((s) => ({ value: s.id, label: `${custName(s)} — ${s.name}`, sub: [regions.value.find((r) => r.id === s.region_id)?.name, s.address].filter(Boolean).join(' · ') }))
  .sort((a, b) => a.label.localeCompare(b.label)))
const techOptions = computed(() => technicians.value.filter((t) => t.active)
  .map((t) => ({ value: t.id, label: t.name, sub: t.technician_code || null })))
const shown = computed(() => {
  const s = q.value.trim().toLowerCase()
  if (!s) return visits.value
  return visits.value.filter((v) => [v.customer_name, v.site_name, v.technician_name, v.report_no].some((x) => (x || '').toLowerCase().includes(s)))
})
const counts = computed(() => {
  const c = {}
  for (const v of visits.value) c[v.status] = (c[v.status] || 0) + 1
  return c
})

function startNew() {
  const types = visitTypeOptions()
  form.value = { site_id: '', technician_id: '', visit_type: (types.find((t) => t.value === 'routine_monthly') || types[0])?.value || '', scheduled_date: todayISO(), notes: '' }
  error.value = ''
}
async function save() {
  error.value = ''
  busy.value = true
  try {
    const body = { ...form.value, technician_id: form.value.technician_id || null }
    await api('/visits', { method: 'POST', body })
    form.value = null
    toast('Kunjungan dijadwalkan')
    await load()
  } catch (e) { error.value = e.message } finally { busy.value = false }
}
function resetFilter() {
  Object.assign(filter, { from: '', to: '', status: '', technician_id: '', region_id: '' })
  load()
}
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div class="t"><h1>Jadwal kunjungan</h1><p>Atur penugasan teknisi dan pantau status laporan.</p></div>
      <div class="actions"><button class="btn primary" @click="startNew"><Icon name="plus" />Jadwalkan kunjungan</button></div>
    </div>

    <div class="tabs">
      <button :class="{ active: !filter.status }" @click="filter.status = ''; load()">Semua</button>
      <button v-for="(l, k) in visitStatus" :key="k" :class="{ active: filter.status === k }" @click="filter.status = k; load()">
        {{ l }}<span v-if="!filter.status && counts[k]" class="count">{{ counts[k] }}</span>
      </button>
    </div>

    <div class="toolbar">
      <div class="search-box"><Icon name="search" /><input v-model="q" placeholder="Cari pelanggan, lokasi, teknisi, no laporan…" /></div>
      <UiDate v-model="filter.from" size="sm" placeholder="Dari tanggal" clearable @change="load" />
      <UiDate v-model="filter.to" size="sm" placeholder="Sampai tanggal" clearable @change="load" />
      <UiSelect v-model="filter.technician_id" size="sm" icon="user" :options="[{ value: '', label: 'Semua teknisi' }, ...technicians.map((t) => ({ value: t.id, label: t.name }))]" @change="load" />
      <UiSelect v-if="regions.length" v-model="filter.region_id" size="sm" icon="map-pin" :options="[{ value: '', label: 'Semua wilayah' }, ...regions.map((r) => ({ value: r.id, label: r.name }))]" @change="load" />
      <button v-if="filter.from || filter.to || filter.technician_id || filter.region_id || filter.status" class="btn ghost sm" @click="resetFilter"><Icon name="x" />Reset</button>
    </div>

    <div class="table-wrap">
      <table class="table cards">
        <thead><tr><th>Tanggal</th><th>Pelanggan / lokasi</th><th>Tipe</th><th>Teknisi</th><th>Status</th><th>No laporan</th><th></th></tr></thead>
        <tbody>
          <tr v-for="v in shown" :key="v.id" class="click" @click="router.push('/visits/' + v.id)">
            <td data-label="Tanggal" class="nowrap"><b>{{ fmtDate(v.scheduled_date) }}</b></td>
            <td class="primary"><span class="cell-main">{{ v.customer_name }}</span><span class="cell-sub">{{ v.site_name }}{{ v.region_name ? ' · ' + v.region_name : '' }}</span></td>
            <td data-label="Tipe">{{ visitTypeName(v) }}</td>
            <td data-label="Teknisi">{{ v.technician_name || '—' }}</td>
            <td data-label="Status"><StatusBadge :status="v.status" /><span v-if="ciFlag(v)" class="ci-flag" :title="'Batas radius ' + radius + ' m'"><Icon name="map-pin" />{{ ciFlag(v) }}</span></td>
            <td data-label="No laporan">{{ v.report_no || '—' }}</td>
            <td class="actions hide-sm"><Icon name="chevron-right" /></td>
          </tr>
          <tr v-if="!shown.length && !loading" class="empty"><td colspan="7">
            <EmptyState icon="calendar" title="Tidak ada kunjungan" text="Ubah filter atau jadwalkan kunjungan baru." />
          </td></tr>
        </tbody>
      </table>
    </div>

    <Modal v-if="form" title="Jadwalkan kunjungan" @close="form = null">
      <form id="visit-form" class="form-grid" @submit.prevent="save">
        <label class="field full"><span>Lokasi <b>*</b></span>
          <UiSelect v-model="form.site_id" :options="siteOptions" placeholder="Pilih pelanggan & lokasi" icon="map-pin" required searchable /></label>
        <label class="field"><span>Tanggal <b>*</b></span><UiDate v-model="form.scheduled_date" required /></label>
        <label class="field"><span>Tipe <b>*</b></span>
          <UiSelect v-model="form.visit_type" :options="visitTypeOptions()" placeholder="Pilih tipe kunjungan" required /></label>
        <label class="field full"><span>Teknisi</span>
          <UiSelect v-model="form.technician_id" :options="[{ value: '', label: 'Belum ditugaskan' }, ...techOptions]" icon="user" /></label>
        <label class="field full"><span>Catatan untuk teknisi</span><textarea v-model="form.notes" rows="2" placeholder="Mis. fokus area gudang, bawa umpan tambahan" /></label>
        <p v-if="error" class="notice red full"><Icon name="alert" />{{ error }}</p>
      </form>
      <template #foot>
        <button type="button" class="btn" @click="form = null">Batal</button>
        <button form="visit-form" class="btn primary" :disabled="busy">Simpan jadwal</button>
      </template>
    </Modal>
  </div>
</template>
