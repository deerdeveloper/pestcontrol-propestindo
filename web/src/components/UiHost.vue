<script setup>
// Wadah toast dan dialog global (lihat lib/ui.js).
import { ref, computed, watch } from 'vue'
import { ui, closeDialog } from '../lib/ui'
import Modal from './Modal.vue'
import Icon from './Icon.vue'
const text = ref('')
watch(() => ui.dialog, (d) => { text.value = d?.value || '' })
/** Isian prompt sudah memenuhi syarat (wajib diisi, panjang minimal, atau harus sama persis). */
const valid = computed(() => {
  const d = ui.dialog
  if (!d || d.kind !== 'prompt') return true
  const t = text.value.trim()
  if (d.match != null) return t === d.match
  if (d.required && !t) return false
  return t.length >= (d.minLength || 0)
})
function submit() {
  const d = ui.dialog
  if (d.kind === 'prompt') {
    if (!valid.value) return
    closeDialog(text.value.trim())
  } else closeDialog(true)
}
function cancel() { closeDialog(ui.dialog?.kind === 'prompt' ? null : false) }
</script>

<template>
  <div class="toasts" aria-live="polite">
    <div v-for="t in ui.toasts" :key="t.id" class="toast" :class="t.type">
      <Icon :name="t.type === 'error' ? 'alert' : 'check-circle'" />{{ t.message }}
    </div>
  </div>
  <Modal v-if="ui.dialog" :title="ui.dialog.title" @close="cancel">
    <form id="ui-dialog" class="stack" @submit.prevent="submit">
      <p v-if="ui.dialog.message" class="muted">{{ ui.dialog.message }}</p>
      <ul v-if="ui.dialog.details?.length" class="dlg-details" :class="{ danger: ui.dialog.danger }">
        <li v-for="(l, i) in ui.dialog.details" :key="i"><Icon :name="ui.dialog.danger ? 'alert' : 'info'" :size="15" />{{ l }}</li>
      </ul>
      <label v-if="ui.dialog.kind === 'prompt'" class="field">
        <span v-if="ui.dialog.label">{{ ui.dialog.label }}</span>
        <textarea v-if="ui.dialog.multiline" v-model="text" rows="3" :placeholder="ui.dialog.placeholder" autofocus />
        <input v-else v-model="text" :placeholder="ui.dialog.placeholder" autocomplete="off" autofocus />
        <small v-if="ui.dialog.minLength && !ui.dialog.match">Minimal {{ ui.dialog.minLength }} karakter.</small>
      </label>
    </form>
    <template #foot>
      <button type="button" class="btn" @click="cancel">{{ ui.dialog.cancel }}</button>
      <button form="ui-dialog" class="btn" :class="ui.dialog.danger ? 'danger-solid' : 'primary'" :disabled="!valid">{{ ui.dialog.ok }}</button>
    </template>
  </Modal>
</template>
