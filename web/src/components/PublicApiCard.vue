<script setup>
// Integrasi situs utama (WordPress): kunci API + domain yang boleh memanggil API publik.
import { ref, onMounted } from 'vue'
import { api } from '../lib/api'
import { confirmDialog, promptDialog, toast } from '../lib/ui'
import Icon from './Icon.vue'

const data = ref(null)
const error = ref('')
const busy = ref(false)
const newKey = ref(null)
const origins = ref('')
const base = location.origin + '/api/public/v1'

async function load() {
  try {
    data.value = await api('/system/public-api')
    origins.value = (data.value.origins || []).join('\n')
    error.value = ''
  } catch (e) { error.value = e.message }
}
onMounted(load)

async function create() {
  const name = await promptDialog({ title: 'Buat kunci API', message: 'Beri nama supaya mudah dikenali, mis. nama situs yang memakainya.', label: 'Nama kunci', value: 'Situs utama WordPress', multiline: false, required: true, ok: 'Buat kunci' })
  if (!name) return
  busy.value = true
  try { newKey.value = await api('/system/public-api/keys', { method: 'POST', body: { name } }); await load() } catch (e) { error.value = e.message } finally { busy.value = false }
}
async function revoke(k) {
  if (!(await confirmDialog({ title: `Cabut kunci "${k.name}"?`, message: 'Situs yang memakai kunci ini langsung tidak bisa mengambil data lagi.', ok: 'Cabut kunci', danger: true }))) return
  busy.value = true
  try { await api('/system/public-api/keys/' + k.id, { method: 'DELETE' }); toast('Kunci dicabut'); await load() } catch (e) { error.value = e.message } finally { busy.value = false }
}
async function saveOrigins() {
  busy.value = true
  try {
    const r = await api('/system/public-api/origins', { method: 'PUT', body: { origins: origins.value.split(/[\n,]/) } })
    if (r?.origins) origins.value = r.origins.join('\n')
    toast('Domain disimpan')
  } catch (e) { error.value = e.message } finally { busy.value = false }
}
async function copy(t) {
  try { await navigator.clipboard.writeText(t); toast('Disalin') } catch { toast('Salin manual: pilih teks lalu Ctrl+C', 'err') }
}
const fmt = (d) => (d ? new Date(d).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }) : 'belum pernah')
</script>

<template>
  <div class="card">
    <div class="card-head"><span class="ic"><Icon name="globe" /></span><h3>Integrasi situs utama</h3></div>
    <div class="card-body stack">
      <p class="muted">Situs utama (mis. WordPress) bisa menampilkan statistik layanan dari sistem ini lewat API publik. Data yang dikirim hanya angka ringkasan dan aktivitas tanpa nama pelanggan; pelanggan hanya tampil jika diizinkan di data pelanggan.</p>
      <p v-if="error" class="notice red"><Icon name="alert" />{{ error }}</p>

      <div class="api-base"><span>Alamat API</span><code>{{ base }}</code><button type="button" class="btn sm" @click="copy(base)"><Icon name="copy" />Salin</button></div>

      <div v-if="newKey" class="notice gold-note">
        <Icon name="key" />
        <div class="grow">
          <p><b>Kunci untuk "{{ newKey.name }}"</b>. Salin sekarang, kunci ini tidak bisa ditampilkan lagi.</p>
          <div class="api-key"><code>{{ newKey.key }}</code><button type="button" class="btn sm primary" @click="copy(newKey.key)"><Icon name="copy" />Salin</button></div>
        </div>
      </div>

      <div v-if="data" class="keys">
        <div v-for="k in data.keys" :key="k.id" class="key-row">
          <span class="ic"><Icon name="key" /></span>
          <div class="grow"><b>{{ k.name }}</b><small><code>{{ k.prefix }}…</code> · dipakai terakhir {{ fmt(k.last_used_at) }}</small></div>
          <button type="button" class="btn sm danger" :disabled="busy" @click="revoke(k)">Cabut</button>
        </div>
        <p v-if="!data.keys.length" class="muted">Belum ada kunci API.</p>
      </div>
      <div><button type="button" class="btn primary" :disabled="busy" @click="create"><Icon name="plus" />Buat kunci API</button></div>

      <label class="field">
        <span>Domain yang boleh memanggil dari browser (CORS)</span>
        <textarea v-model="origins" rows="3" placeholder="https://propestindo.co.id&#10;https://www.propestindo.co.id" />
        <small class="muted">Satu domain per baris. Kosongkan untuk mengizinkan semua domain. Tidak perlu diisi kalau WordPress memanggil API dari server (PHP).</small>
      </label>
      <div><button type="button" class="btn" :disabled="busy" @click="saveOrigins"><Icon name="check" />Simpan domain</button></div>
      <p class="muted">Panduan endpoint dan contoh kode WordPress ada di <code>docs/API-SITUS-UTAMA.md</code>.</p>
    </div>
  </div>
</template>

<style scoped>
.api-base { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; background: var(--soft); border: 1px solid var(--line-2); border-radius: 12px; padding: 10px 12px; }
.api-base span { font-weight: 700; font-size: 13px; }
.api-base code, .api-key code { flex: 1; min-width: 0; word-break: break-all; font-size: 13px; }
.api-key { display: flex; gap: 10px; align-items: center; margin-top: 8px; background: #fff; border-radius: 10px; padding: 8px 10px; flex-wrap: wrap; }
.gold-note { background: #fff8e1; border-color: #f0d27a; color: var(--ink, #1a2b20); }
.keys { display: grid; gap: 8px; }
.key-row { display: flex; align-items: center; gap: 12px; border: 1px solid var(--line-2); border-radius: 12px; padding: 10px 12px; }
.key-row .ic { display: grid; place-items: center; width: 34px; height: 34px; border-radius: 10px; background: var(--green-50); color: var(--green-700); }
.key-row small { display: block; color: var(--muted); font-size: 12.5px; }
</style>
