<script setup>
// Grafik jumlah temuan per kunjungan (Kunjungan 1, 2, 3, ...) untuk satu lokasi.
// Data dari GET /trend (staf) atau /portal/trend (pelanggan). Tanpa library chart: SVG biasa.
import { ref, computed, watch, onMounted } from 'vue'
import { api } from '../lib/api'
import { fmtDate } from '../lib/labels'
import Icon from './Icon.vue'
import EmptyState from './EmptyState.vue'

const props = defineProps({ siteId: { type: String, required: true }, portal: Boolean })
const data = ref(null)
const mode = ref('pest') // pest | catch
const error = ref('')
const hover = ref(-1)

async function load() {
  error.value = ''
  try { data.value = await api(`${props.portal ? '/portal' : ''}/trend?site_id=${props.siteId}`) } catch (e) { error.value = e.message }
}
onMounted(load)
watch(() => props.siteId, load)

const COLORS = ['#14632f', '#e2b22b', '#1d4f91', '#c81e1e', '#b45309', '#0e7490', '#7c3aed', '#6b7a71']
const visits = computed(() => (data.value?.visits || []).slice(-12)) // 12 kunjungan terakhir
const pests = computed(() => {
  const tot = {}
  for (const v of visits.value) for (const [k, n] of Object.entries(v.by_pest || {})) tot[k] = (tot[k] || 0) + n
  return Object.entries(tot).filter(([, n]) => n > 0).sort((a, b) => b[1] - a[1]).map(([k]) => k)
})
const color = (k) => COLORS[Math.min(pests.value.indexOf(k), COLORS.length - 1)]
const series = computed(() => visits.value.map((v) => mode.value === 'pest'
  ? { total: v.findings_total, parts: pests.value.map((k) => ({ k, n: v.by_pest?.[k] || 0 })).filter((p) => p.n > 0) }
  : { total: v.catch_total, parts: [{ k: 'Tangkapan', n: v.catch_total }] }))
const hasData = computed(() => series.value.some((s) => s.total > 0))

// Skala sumbu Y yang "bulat"
const W = 640, H = 260, PL = 40, PR = 12, PT = 16, PB = 46
const yMax = computed(() => {
  const m = Math.max(1, ...series.value.map((s) => s.total))
  const step = Math.pow(10, Math.floor(Math.log10(m)))
  for (const f of [1, 2, 2.5, 5, 10]) if (f * step >= m) return f * step
  return 10 * step
})
const ticks = computed(() => [0, 0.25, 0.5, 0.75, 1].map((f) => Math.round(f * yMax.value * 100) / 100))
const y = (n) => PT + (H - PT - PB) * (1 - n / yMax.value)
const slot = computed(() => (W - PL - PR) / Math.max(1, visits.value.length))
const barW = computed(() => Math.min(46, slot.value * 0.6))
const x = (i) => PL + slot.value * i + (slot.value - barW.value) / 2
function stack(s) {
  let acc = 0
  return s.parts.map((p) => { const r = { ...p, y0: acc, y1: acc + p.n }; acc += p.n; return r })
}
</script>

<template>
  <section class="card trend">
    <div class="card-head">
      <span class="ic"><Icon name="chart" /></span>
      <h3>Grafik temuan per kunjungan</h3>
      <div class="seg">
        <button type="button" :class="{ on: mode === 'pest' }" @click="mode = 'pest'">Temuan hama</button>
        <button type="button" :class="{ on: mode === 'catch' }" @click="mode = 'catch'">Tangkapan alat</button>
      </div>
    </div>
    <div class="card-body">
      <p v-if="error" class="notice red"><Icon name="alert" />{{ error }}</p>
      <EmptyState v-else-if="data && !hasData" icon="chart" title="Belum ada angka temuan"
        :text="mode === 'pest' ? 'Grafik muncul setelah teknisi mengisi kolom Jumlah pada temuan hama.' : 'Grafik muncul setelah teknisi mengisi jumlah tangkapan pada stasiun monitoring.'" />
      <template v-else-if="data">
        <svg :viewBox="`0 0 ${W} ${H}`" class="chart" role="img" aria-label="Grafik jumlah temuan per kunjungan">
          <g v-for="t in ticks" :key="t">
            <line :x1="PL" :x2="W - PR" :y1="y(t)" :y2="y(t)" class="grid" />
            <text :x="PL - 8" :y="y(t) + 4" class="ylab">{{ t }}</text>
          </g>
          <g v-for="(s, i) in series" :key="i" @mouseenter="hover = i" @mouseleave="hover = -1">
            <rect :x="PL + slot * i" :y="PT" :width="slot" :height="H - PT - PB" :class="['hit', { on: hover === i }]" />
            <rect v-for="p in stack(s)" :key="p.k" :x="x(i)" :y="y(p.y1)" :width="barW" :height="Math.max(0, y(p.y0) - y(p.y1))"
              :fill="mode === 'pest' ? color(p.k) : '#1d4f91'" rx="3" />
            <text v-if="s.total" :x="x(i) + barW / 2" :y="y(s.total) - 6" class="val">{{ s.total }}</text>
            <text :x="x(i) + barW / 2" :y="H - PB + 18" class="xlab">Ke-{{ visits[i].seq }}</text>
            <text :x="x(i) + barW / 2" :y="H - PB + 33" class="xsub">{{ fmtDate(visits[i].date).replace(/ \d{4}$/, '') }}</text>
          </g>
        </svg>
        <div v-if="mode === 'pest'" class="legend">
          <span v-for="k in pests" :key="k"><i :style="{ background: color(k) }" />{{ k }}</span>
        </div>
        <p v-if="hover >= 0" class="small muted hover-info">
          Kunjungan ke-{{ visits[hover].seq }} · {{ fmtDate(visits[hover].date) }}{{ visits[hover].report_no ? ' · ' + visits[hover].report_no : '' }}:
          <b>{{ series[hover].total }}</b> {{ mode === 'pest' ? 'temuan' : 'tangkapan' }}
          <template v-if="mode === 'pest' && series[hover].parts.length">({{ series[hover].parts.map((p) => `${p.k} ${p.n}`).join(', ') }})</template>
        </p>
        <p v-else class="small muted hover-info">{{ visits.length }} kunjungan terakhir yang laporannya sudah dikirim. Arahkan kursor ke batang untuk rincian.</p>
      </template>
    </div>
  </section>
</template>

<style scoped>
.trend .card-head { flex-wrap: wrap; }
.chart { width: 100%; height: auto; display: block; font-family: inherit; }
.grid { stroke: var(--line); stroke-dasharray: 3 4; }
.ylab { font-size: 11px; fill: var(--muted); text-anchor: end; }
.xlab { font-size: 11.5px; font-weight: 700; fill: var(--ink-2); text-anchor: middle; }
.xsub { font-size: 10.5px; fill: var(--muted); text-anchor: middle; }
.val { font-size: 11.5px; font-weight: 800; fill: var(--ink); text-anchor: middle; }
.hit { fill: transparent; }
.hit.on { fill: var(--green-50); }
.legend { display: flex; flex-wrap: wrap; gap: 6px 14px; margin-top: 8px; font-size: 12.5px; font-weight: 600; color: var(--ink-2); }
.legend i { display: inline-block; width: 10px; height: 10px; border-radius: 3px; margin-right: 6px; vertical-align: -1px; }
.hover-info { margin-top: 10px; min-height: 20px; }
</style>
