<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { masters } from '../lib/masters'
import MasterTable from '../components/MasterTable.vue'
import Icon from '../components/Icon.vue'
import CheckinSettings from '../components/CheckinSettings.vue'
const route = useRoute()
const resource = computed(() => route.params.resource)
const tabs = [
  ['pest-types', 'bug'], ['treatment-methods', 'spray'], ['chemicals', 'flask'], ['chemical-doses', 'tag'],
  ['visit-types', 'calendar'], ['regions', 'map-pin'], ['equipment-types', 'radar'], ['building-types', 'building'], ['checkin', 'map-pin'],
]
const title = (t) => (t === 'checkin' ? 'Radius check-in' : masters[t].title)
</script>

<template>
  <div class="page">
    <div class="page-head"><div class="t"><h1>Data master</h1><p>Daftar pilihan yang dipakai teknisi saat mengisi laporan.</p></div></div>
    <nav class="tabs">
      <router-link v-for="[t, ic] in tabs" :key="t" :to="'/master/' + t"><Icon :name="ic" />{{ title(t) }}</router-link>
    </nav>
    <CheckinSettings v-if="resource === 'checkin'" />
    <MasterTable v-else :resource="resource" :key="resource" />
  </div>
</template>
