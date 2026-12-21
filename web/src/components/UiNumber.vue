<script setup>
// Isian angka dengan tombol - / + (mudah dipakai di HP). Nilai kosong = null.
import Icon from './Icon.vue'
const props = defineProps({
  modelValue: { type: Number, default: null },
  min: { type: Number, default: 0 },
  max: { type: Number, default: 999999 },
  step: { type: Number, default: 1 },
  placeholder: { type: String, default: '0' },
  disabled: Boolean,
})
const emit = defineEmits(['update:modelValue'])
const clamp = (n) => Math.min(props.max, Math.max(props.min, n))
function onInput(e) {
  const raw = e.target.value.replace(/[^\d]/g, '')
  if (raw !== e.target.value) e.target.value = raw
  emit('update:modelValue', raw === '' ? null : clamp(parseInt(raw, 10)))
}
function bump(d) { emit('update:modelValue', clamp((props.modelValue ?? 0) + d * props.step)) }
</script>

<template>
  <div class="ui-number" :class="{ disabled }">
    <button type="button" aria-label="Kurangi" :disabled="disabled || (modelValue ?? 0) <= min" @click="bump(-1)"><Icon name="minus" /></button>
    <input :value="modelValue ?? ''" inputmode="numeric" pattern="[0-9]*" :placeholder="placeholder" :disabled="disabled" @input="onInput" />
    <button type="button" aria-label="Tambah" :disabled="disabled || (modelValue ?? 0) >= max" @click="bump(1)"><Icon name="plus" /></button>
  </div>
</template>
