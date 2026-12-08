<script setup>
import { catalogRows, mergeCatalogImages } from '~/utils/catalog-data'

const props = defineProps({ title: String, description: String, type: String, endpoint: String })
const api = useApi()
useSeoMeta({ title: () => `${props.title} | Nyle Travel`, description: () => props.description || `Explore ${props.title.toLowerCase()} curated by Nyle Travel.` })
const search = ref('')
const filters = ref({})
const key = computed(() => `catalog-${props.endpoint}`)
const { data: settingsResponse } = await useAsyncData(
  'catalog-settings',
  () => api('/settings').then(payloadData).catch(() => null),
)
const settings = computed(() => payloadData(settingsResponse.value))
const { data: response, status, error, refresh } = await useAsyncData(
  key,
  () => api(props.endpoint, { query: { search: search.value || undefined, ...filters.value } }),
  { watch: [search, filters] },
)
function searchCatalog() { void refresh() }
function retryCatalog() { void refresh() }
const settingsItems = computed(() => {
  const key = props.type === 'destinations'
    ? 'destinations_catalog'
    : props.type === 'hotels'
      ? 'hotels_catalog'
      : ''
  return key ? catalogRows(settings.value, key) : []
})
const imageSources = computed(() => [
  ...settingsItems.value,
  ...catalogRows(settings.value, props.type === 'destinations' ? 'destinations_sections' : 'luxury_stays_sections'),
])
const items = computed(() => {
  const rows = catalogRows(response.value, props.type)
  const fallbackRows = settingsItems.value.filter((item) => {
    const query = search.value.toLowerCase()
    const matchesSearch = !query || [
      item.name,
      item.destination,
      item.description,
      item.short_description,
      item.hotel_type,
    ].some((value) => String(value || '').toLowerCase().includes(query))
    const matchesType = !filters.value.type || item.hotel_type === filters.value.type
    return matchesSearch && matchesType
  })
  if (!rows.length) return fallbackRows
  return props.type === 'destinations' || props.type === 'hotels'
    ? mergeCatalogImages(rows, imageSources.value)
    : rows
})
const route = useRoute()
watch(() => route.query, () => { void refresh() })
</script>

<template>
  <main>
    <section class="page-hero"><div class="eyebrow light">THE NYLE COLLECTION</div><h1>{{ title }}</h1><p>{{ description || 'Thoughtfully selected experiences for curious travellers.' }}</p></section>
    <section class="section-wrap catalog-page">
      <form class="catalog-search" @submit.prevent="searchCatalog">
        <label><span class="sr-only">Search {{ title.toLowerCase() }}</span><input v-model.trim="search" type="search" :placeholder="`Search ${title.toLowerCase()}…`"></label>
        <select v-if="type === 'hotels'" v-model="filters.type" aria-label="Filter by stay type"><option value="">All stay types</option><option value="lodge">Lodge</option><option value="hotel">Hotel</option><option value="resort">Resort</option></select>
        <button class="button button-dark" type="submit">Search</button>
      </form>
      <p v-if="status === 'pending'" class="loading" role="status">Loading collection…</p>
      <div v-else-if="error && !items.length" class="empty-state" role="alert">We could not load this collection. <button class="inline-button" @click="retryCatalog">Try again</button></div>
      <CatalogCards v-else :items="items" :type="type" />
    </section>
  </main>
</template>
