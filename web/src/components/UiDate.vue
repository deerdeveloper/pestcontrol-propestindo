<script setup>
// Pemilih tanggal dengan tampilan sendiri (pengganti <input type="date"> bawaan browser).
// Nilai tetap string "YYYY-MM-DD" seperti input date biasa.
import { ref, computed, nextTick, onBeforeUnmount } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: 'Pilih tanggal' },
  disabled: Boolean,
  required: Boolean,
  clearable: { type: Boolean, default: false },
  size: { type: String, default: '' },
})
const emit = defineEmits(['update:modelValue', 'change'])

const MONTHS = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember']
const DAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min']
const iso = (y, m, d) => `${y}-${String(m + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`
const today = (() => { const d = new Date(); return iso(d.getFullYear(), d.getMonth(), d.getDate()) })()

const label = computed(() => {
  if (!props.modelValue) return ''
  const [y, m, d] = props.modelValue.split('-').map(Number)
  return `${d} ${MONTHS[m - 1].slice(0, 3)} ${y}`
})

const open = ref(false)
const view = ref({ y: 2026, m: 0 })
const trigger = ref(null)
const panel = ref(null)
const pos = ref({})

const cells = computed(() => {
  const { y, m } = view.value
  const first = (new Date(y, m, 1).getDay() + 6) % 7 // Senin = 0
  const days = new Date(y, m + 1, 0).getDate()
  const out = []
  for (let i = 0; i < first; i++) out.push(null)
  for (let d = 1; d <= days; d++) out.push(iso(y, m, d))
  return out
})

function place() {
  const r = trigger.value?.getBoundingClientRect()
  if (!r) return
  const w = 292, h = 340
  const vh = window.innerHeight
  const up = vh - r.bottom < h && r.top > vh - r.bottom
  pos.value = {
    left: Math.max(8, Math.min(r.left, window.innerWidth - w - 8)) + 'px',
    ...(up ? { bottom: vh - r.top + 6 + 'px' } : { top: r.bottom + 6 + 'px' }),
  }
}
function show() {
  if (props.disabled || open.value) return
  const base = props.modelValue || today
  const [y, m] = base.split('-').map(Number)
  view.value = { y, m: m - 1 }
  open.value = true
  place()
  nextTick(() => panel.value?.focus())
  window.addEventListener('resize', place)
  window.addEventListener('scroll', onScroll, true)
  document.addEventListener('pointerdown', onOutside, true)
}
function hide(focus = true) {
  if (!open.value) return
  open.value = false
  window.removeEventListener('resize', place)
  window.removeEventListener('scroll', onScroll, true)
  document.removeEventListener('pointerdown', onOutside, true)
  if (focus) trigger.value?.focus()
}
onBeforeUnmount(() => hide(false))
function onScroll(e) { if (!panel.value?.contains(e.target)) place() }
function onOutside(e) { if (!panel.value?.contains(e.target) && !trigger.value?.contains(e.target)) hide(false) }
function move(n) {
  let { y, m } = view.value
  m += n
  if (m < 0) { m = 11; y-- } else if (m > 11) { m = 0; y++ }
  view.value = { y, m }
}
function set(v) {
  emit('update:modelValue', v)
  nextTick(() => emit('change', v))
  hide()
}
function onKey(e) {
  if (e.key === 'Escape' && open.value) { e.preventDefault(); e.stopPropagation(); hide() }
  else if (!open.value && ['Enter', ' ', 'ArrowDown'].includes(e.key)) { e.preventDefault(); show() }
}
</script>

<template>
  <div class="ui-select ui-date" :class="[size, { open, disabled, empty: !modelValue }]">
    <button ref="trigger" type="button" class="ui-trigger" :disabled="disabled" @click="open ? hide() : show()" @keydown="onKey">
      <Icon name="calendar" class="lead" />
      <span class="val">{{ label || placeholder }}</span>
      <span v-if="clearable && modelValue" class="clear" role="button" aria-label="Kosongkan" @click.stop="set('')"><Icon name="x" /></span>
      <Icon v-else name="chevron-down" class="chev" />
    </button>
    <input v-if="required" class="ui-req" tabindex="-1" aria-hidden="true" :value="modelValue" required @invalid.prevent="show" />
    <Teleport to="body">
      <div v-if="open" ref="panel" class="ui-pop ui-cal" :style="pos" tabindex="-1" @keydown="onKey">
        <div class="cal-head">
          <button type="button" class="btn ghost icon sm" aria-label="Bulan sebelumnya" @click="move(-1)"><Icon name="chevron-left" /></button>
          <b>{{ MONTHS[view.m] }} {{ view.y }}</b>
          <button type="button" class="btn ghost icon sm" aria-label="Bulan berikutnya" @click="move(1)"><Icon name="chevron-right" /></button>
        </div>
        <div class="cal-grid">
          <span v-for="d in DAYS" :key="d" class="dow">{{ d }}</span>
          <template v-for="(c, i) in cells" :key="i">
            <span v-if="!c" />
            <button v-else type="button" class="day" :class="{ sel: c === modelValue, today: c === today }" @click="set(c)">{{ Number(c.slice(8)) }}</button>
          </template>
        </div>
        <div class="cal-foot">
          <button type="button" class="link-btn" @click="set(today)">Hari ini</button>
          <button v-if="clearable && modelValue" type="button" class="link-btn danger" @click="set('')">Kosongkan</button>
        </div>
      </div>
    </Teleport>
  </div>
</template>
