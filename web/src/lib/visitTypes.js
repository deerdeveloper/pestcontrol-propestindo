// Tipe kunjungan dari data master (bisa ditambah admin, mis. "Rutin Harian").
import { ref } from 'vue'
import { api } from './api'
import { visitTypes as fallback } from './labels'

const list = ref([])
let loading = null

/** Memuat daftar tipe kunjungan sekali (dipakai ulang di semua halaman). */
export function loadVisitTypes(force = false) {
  if (!loading || force) loading = api('/master/visit-types').then((r) => { list.value = r; return r }).catch(() => { loading = null; return [] })
  return loading
}

export const visitTypeList = list

/** Pilihan untuk UiSelect: tipe aktif, ditambah tipe yang sedang dipakai (walau sudah nonaktif). */
export function visitTypeOptions(current = null) {
  return list.value
    .filter((t) => t.active || t.code === current)
    .map((t) => ({ value: t.code, label: t.name_id, sub: t.active ? t.name_en : 'Nonaktif' }))
}

/** Nama tipe kunjungan: dari API (visit_type_name), master, atau label bawaan. */
export function visitTypeName(v) {
  if (!v) return '-'
  if (v.visit_type_name) return v.visit_type_name
  return list.value.find((t) => t.code === v.visit_type)?.name_id || fallback[v.visit_type] || v.visit_type
}
