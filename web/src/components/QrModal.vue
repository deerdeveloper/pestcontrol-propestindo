<script setup>
// Pratinjau stiker QR satu stasiun + unduh PNG/SVG, cetak, dan salin isi QR.
import { ref, onMounted } from 'vue'
import { stickerCanvas, downloadPNG, downloadSVG, printStickers } from '../lib/qr'
import { toast } from '../lib/ui'
import Modal from './Modal.vue'
import Icon from './Icon.vue'

const props = defineProps({ item: { type: Object, required: true } }) // { value, code, lines }
defineEmits(['close'])
const src = ref('')
const busy = ref(false)
onMounted(async () => { src.value = (await stickerCanvas(props.item)).toDataURL('image/png') })

async function run(fn) {
  busy.value = true
  try { await fn() } catch (e) { toast(e.message || String(e), 'error') } finally { busy.value = false }
}
async function copy() {
  try { await navigator.clipboard.writeText(props.item.value); toast('Isi QR disalin') } catch { toast('Tidak bisa menyalin otomatis', 'error') }
}
</script>

<template>
  <Modal :title="'QR ' + item.code" @close="$emit('close')">
    <div class="qr-prev">
      <img v-if="src" :src="src" :alt="'QR ' + item.code" />
      <div v-else class="qr-wait">Membuat QR…</div>
    </div>
    <p class="qr-val">Isi QR: <code>{{ item.value }}</code></p>
    <template #foot>
      <div class="qr-actions">
        <button class="btn primary" :disabled="busy" @click="run(() => downloadPNG(item))"><Icon name="download" />Unduh PNG</button>
        <button class="btn" :disabled="busy" @click="run(() => printStickers([item], 'QR ' + item.code))"><Icon name="printer" />Cetak</button>
        <button class="btn" :disabled="busy" @click="run(() => downloadSVG(item))"><Icon name="download" />SVG</button>
        <button class="btn ghost" @click="copy"><Icon name="copy" />Salin isi</button>
      </div>
    </template>
  </Modal>
</template>

<style scoped>
.qr-prev { display: grid; place-items: center; background: var(--soft); border-radius: 16px; padding: 16px; }
.qr-prev img { width: min(300px, 100%); height: auto; display: block; filter: drop-shadow(0 4px 14px rgba(6, 38, 22, .12)); }
.qr-wait { height: 300px; display: grid; place-items: center; color: var(--muted); }
.qr-val { margin-top: 12px; font-size: 13px; color: var(--muted); text-align: center; word-break: break-all; }
.qr-actions { display: flex; flex-wrap: wrap; gap: 8px; width: 100%; justify-content: flex-end; }
@media (max-width: 640px) { .qr-actions .btn { flex: 1 1 calc(50% - 8px); justify-content: center; } }
</style>
