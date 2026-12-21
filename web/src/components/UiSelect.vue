<script setup>
// Pengganti <select> bawaan browser: tampilan seragam di semua browser/HP,
// bisa dicari (otomatis bila pilihan banyak), dan bisa dipakai dengan keyboard.
// options: array { value, label, sub? } atau objek { value: label }.
import { ref, computed, nextTick, watch, onBeforeUnmount } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  modelValue: { default: null },
  options: { type: [Array, Object], default: () => [] },
  placeholder: { type: String, default: 'Pilih…' },
  disabled: Boolean,
  required: Boolean,
  searchable: { type: Boolean, default: null }, // null = otomatis bila > 7 pilihan
  icon: { type: String, default: '' },
  size: { type: String, default: '' }, // '' | 'sm'
})
const emit = defineEmits(['update:modelValue', 'change'])

const list = computed(() => Array.isArray(props.options)
  ? props.options
  : Object.entries(props.options).map(([value, label]) => ({ value, label })))
const selected = computed(() => list.value.find((o) => o.value === props.modelValue) ?? null)
const canSearch = computed(() => props.searchable ?? list.value.length > 7)

const open = ref(false)
const q = ref('')
const active = ref(0)
const trigger = ref(null)
const panel = ref(null)
const searchEl = ref(null)
const pos = ref({})

const shown = computed(() => {
  const s = q.value.trim().toLowerCase()
  if (!s) return list.value
  return list.value.filter((o) => `${o.label} ${o.sub || ''}`.toLowerCase().includes(s))
})
watch(q, () => { active.value = 0 })

function place() {
  const r = trigger.value?.getBoundingClientRect()
  if (!r) return
  const vh = window.innerHeight
  const below = vh - r.bottom
  const maxH = 320
  const up = below < Math.min(maxH, 220) && r.top > below
  pos.value = {
    left: Math.max(8, Math.min(r.left, window.innerWidth - Math.max(r.width, 220) - 8)) + 'px',
    width: Math.max(r.width, 220) + 'px',
    maxHeight: Math.min(maxH, (up ? r.top : below) - 16) + 'px',
    ...(up ? { bottom: vh - r.top + 6 + 'px' } : { top: r.bottom + 6 + 'px' }),
  }
}
async function show() {
  if (props.disabled || open.value) return
  q.value = ''
  open.value = true
  active.value = Math.max(0, shown.value.findIndex((o) => o.value === props.modelValue))
  place()
  await nextTick()
  if (canSearch.value) searchEl.value?.focus()
  else panel.value?.focus()
  scrollActive()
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
function onOutside(e) {
  if (!panel.value?.contains(e.target) && !trigger.value?.contains(e.target)) hide(false)
}
function pick(o) {
  if (o.disabled) return
  if (o.value !== props.modelValue) {
    emit('update:modelValue', o.value)
    nextTick(() => emit('change', o.value))
  }
  hide()
}
function scrollActive() {
  nextTick(() => panel.value?.querySelector('.ui-opt.active')?.scrollIntoView({ block: 'nearest' }))
}
function onKey(e) {
  if (!open.value) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); show() }
    return
  }
  if (e.key === 'ArrowDown') { e.preventDefault(); active.value = Math.min(shown.value.length - 1, active.value + 1); scrollActive() }
  else if (e.key === 'ArrowUp') { e.preventDefault(); active.value = Math.max(0, active.value - 1); scrollActive() }
  else if (e.key === 'Enter') { e.preventDefault(); const o = shown.value[active.value]; if (o) pick(o) }
  else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); hide() }
  else if (e.key === 'Tab') hide(false)
}
</script>

<template>
  <div class="ui-select" :class="[size, { open, disabled, empty: !selected }]">
    <button ref="trigger" type="button" class="ui-trigger" :disabled="disabled" :aria-expanded="open" aria-haspopup="listbox"
      @click="open ? hide() : show()" @keydown="onKey">
      <Icon v-if="icon" :name="icon" class="lead" />
      <span class="val">{{ selected ? selected.label : placeholder }}</span>
      <Icon name="chevron-down" class="chev" />
    </button>
    <!-- Input tersembunyi supaya validasi `required` form tetap jalan. -->
    <input v-if="required" class="ui-req" tabindex="-1" aria-hidden="true" :value="selected ? 'x' : ''" required
      @invalid.prevent="show" />
    <Teleport to="body">
      <div v-if="open" ref="panel" class="ui-pop" :style="pos" role="listbox" tabindex="-1" @keydown="onKey">
        <div v-if="canSearch" class="ui-search"><Icon name="search" /><input ref="searchEl" v-model="q" placeholder="Cari…" /></div>
        <div class="ui-opts">
          <button v-for="(o, i) in shown" :key="String(o.value)" type="button" role="option" class="ui-opt"
            :class="{ active: i === active, sel: o.value === modelValue, dis: o.disabled }" :aria-selected="o.value === modelValue"
            @mouseenter="active = i" @click="pick(o)">
            <span class="grow"><span class="l">{{ o.label }}</span><small v-if="o.sub">{{ o.sub }}</small></span>
            <Icon v-if="o.value === modelValue" name="check" class="tick" />
          </button>
          <p v-if="!shown.length" class="ui-none">Tidak ada pilihan{{ q ? ' yang cocok' : '' }}</p>
        </div>
      </div>
    </Teleport>
  </div>
</template>
