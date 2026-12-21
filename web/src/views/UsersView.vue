<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '../lib/api'
import { roles, initials } from '../lib/labels'
import { toast, confirmDialog } from '../lib/ui'
import { useAuth } from '../stores/auth'
import Icon from '../components/Icon.vue'
import Modal from '../components/Modal.vue'
import UiSelect from '../components/UiSelect.vue'
const auth = useAuth()
const users = ref([])
const form = ref(null)
const error = ref('')
const busy = ref(false)
const roleFilter = ref('')
const staffRoles = ['admin', 'supervisor', 'technician']
const regions = ref([])
async function load() { users.value = (await api('/users')).filter((u) => u.role !== 'customer') }
onMounted(async () => { await load(); regions.value = await api('/master/regions').catch(() => []) })
const regionNames = (u) => (u.region_ids || []).map((id) => regions.value.find((r) => r.id === id)?.name).filter(Boolean).join(', ')
function toggleRegion(id) {
  const l = form.value.region_ids || []
  form.value.region_ids = l.includes(id) ? l.filter((x) => x !== id) : [...l, id]
}
const shown = computed(() => users.value.filter((u) => !roleFilter.value || u.role === roleFilter.value))
function startNew() { form.value = { name: '', email: '', phone: '', role: 'technician', technician_code: '', password: '', region_ids: [] }; error.value = '' }
function startEdit(u) { form.value = { ...u, password: '', region_ids: [...(u.region_ids || [])] }; error.value = '' }
async function save() {
  error.value = ''
  const body = { ...form.value }
  if (!body.password) delete body.password
  if (!body.technician_code) delete body.technician_code
  busy.value = true
  try {
    await api('/users' + (body.id ? '/' + body.id : ''), { method: body.id ? 'PATCH' : 'POST', body })
    form.value = null
    toast('Pengguna disimpan')
    await load()
  } catch (e) { error.value = e.message } finally { busy.value = false }
}
// Super admin boleh menghapus siapa saja (termasuk super admin lain), admin hanya level di bawahnya.
// Akun sendiri tidak bisa dihapus. Aturan yang sama dicek ulang di server.
const rank = { super_admin: 4, admin: 3, supervisor: 2, technician: 1, customer: 1 }
const orig = (f) => users.value.find((x) => x.id === f.id) || f
const canDelete = (u) => u.id !== auth.user.id && (auth.user.role === 'super_admin' || rank[auth.user.role] > rank[u.role])
async function remove(u) {
  const details = [`${u.name} · ${u.email} · ${roles[u.role]}`, 'Akun langsung tidak bisa login dan hilang dari daftar']
  if (u.role === 'technician') details.push('Kunjungan yang belum selesai milik teknisi ini menjadi "belum ditugaskan"')
  details.push('Laporan lama tetap utuh dan tetap mencantumkan namanya')
  if (!(await confirmDialog({ title: 'Hapus pengguna ini?', danger: true, ok: 'Hapus pengguna', details,
    message: 'Penghapusan tidak bisa dibatalkan. Email ini bisa dipakai lagi untuk akun baru.' }))) return
  try {
    const r = await api('/users/' + u.id, { method: 'DELETE' })
    form.value = null
    toast(r?.unassigned_visits ? `Pengguna dihapus. ${r.unassigned_visits} kunjungan perlu ditugaskan ulang.` : 'Pengguna dihapus', 'ok', 5000)
    await load()
  } catch (e) { toast(e.message, 'error', 5000) }
}
</script>

<template>
  <div class="page">
    <div class="page-head">
      <div class="t"><h1>Pengguna internal</h1><p>Akun admin, supervisor, dan teknisi. Akun pelanggan dibuat dari halaman pelanggan.</p></div>
      <div class="actions"><button class="btn primary" @click="startNew"><Icon name="plus" />Tambah pengguna</button></div>
    </div>
    <div class="tabs">
      <button :class="{ active: !roleFilter }" @click="roleFilter = ''">Semua<span class="count">{{ users.length }}</span></button>
      <button v-for="r in ['super_admin', ...staffRoles]" :key="r" :class="{ active: roleFilter === r }" @click="roleFilter = r">
        {{ roles[r] }}<span class="count">{{ users.filter((u) => u.role === r).length }}</span></button>
    </div>
    <div class="table-wrap">
      <table class="table cards">
        <thead><tr><th>Nama</th><th>Peran</th><th>Kode / wilayah</th><th>No HP</th><th>Status</th><th></th></tr></thead>
        <tbody>
          <tr v-for="u in shown" :key="u.id" class="click" @click="startEdit(u)">
            <td class="primary"><div class="row"><span class="avatar">{{ initials(u.name) }}</span><div class="grow"><span class="cell-main">{{ u.name }}</span><span class="cell-sub">{{ u.email }}</span></div></div></td>
            <td data-label="Peran"><span class="badge plain" :class="u.role === 'technician' ? 'ok' : 'scheduled'">{{ roles[u.role] }}</span></td>
            <td data-label="Kode / wilayah">{{ u.role === 'supervisor' ? (regionNames(u) || 'Semua wilayah') : (u.technician_code || '—') }}</td>
            <td data-label="No HP">{{ u.phone || '—' }}</td>
            <td data-label="Status"><span class="badge" :class="u.active ? 'ok' : 'cancelled'">{{ u.active ? 'Aktif' : 'Nonaktif' }}</span></td>
            <td class="actions"><button class="btn ghost icon sm" title="Ubah" @click.stop="startEdit(u)"><Icon name="edit" /></button>
              <button v-if="canDelete(u)" class="btn ghost icon sm danger" title="Hapus" @click.stop="remove(u)"><Icon name="trash" /></button></td>
          </tr>
        </tbody>
      </table>
    </div>
    <Modal v-if="form" :title="form.id ? 'Ubah pengguna' : 'Tambah pengguna'" @close="form = null">
      <form id="user-form" class="form-grid" @submit.prevent="save">
        <label class="field"><span>Nama <b>*</b></span><input v-model="form.name" required /></label>
        <label class="field"><span>Email <b>*</b></span><input v-model="form.email" type="email" required /></label>
        <label class="field"><span>No HP</span><input v-model="form.phone" inputmode="tel" /></label>
        <label class="field"><span>Peran <b>*</b></span><UiSelect v-model="form.role"
          :options="(auth.user.role === 'super_admin' ? ['super_admin', ...staffRoles] : staffRoles).map((r) => ({ value: r, label: roles[r] }))" /></label>
        <div v-if="form.role === 'supervisor'" class="field full"><span>Wilayah supervisor</span>
          <div class="chips">
            <button type="button" :class="['chip', { on: !form.region_ids?.length }]" @click="form.region_ids = []"><Icon name="check" v-if="!form.region_ids?.length" :size="14" />Semua wilayah</button>
            <button v-for="r in regions" :key="r.id" type="button" :class="['chip', { on: form.region_ids?.includes(r.id) }]" @click="toggleRegion(r.id)">
              <Icon v-if="form.region_ids?.includes(r.id)" name="check" :size="14" />{{ r.name }}</button>
          </div>
          <small>{{ form.region_ids?.length ? 'Supervisor hanya melihat pelanggan, lokasi, dan kunjungan di wilayah yang dipilih.' : 'Tanpa wilayah: supervisor melihat semua data.' }}
            <template v-if="!regions.length"> Tambah wilayah dulu di Data master → Wilayah.</template></small>
        </div>
        <label v-if="form.role === 'technician'" class="field"><span>Kode teknisi</span><input v-model="form.technician_code" placeholder="P015" /></label>
        <label class="field"><span>{{ form.id ? 'Password baru' : 'Password' }}<b v-if="!form.id"> *</b></span><input v-model="form.password" :required="!form.id" minlength="8" :placeholder="form.id ? 'Kosongkan jika tidak diubah' : 'Minimal 8 karakter'" /></label>
        <label v-if="form.id" class="field check full"><input type="checkbox" class="switch" v-model="form.active" /><span>Akun aktif</span></label>
        <p v-if="error" class="notice red full"><Icon name="alert" />{{ error }}</p>
      </form>
      <template #foot><button v-if="form.id && canDelete(orig(form))" type="button" class="btn danger" style="margin-right: auto" @click="remove(orig(form))"><Icon name="trash" />Hapus</button>
        <button type="button" class="btn" @click="form = null">Batal</button><button form="user-form" class="btn primary" :disabled="busy">Simpan</button></template>
    </Modal>
  </div>
</template>
