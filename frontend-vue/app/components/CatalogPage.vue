<script setup>
const props = defineProps({ title: String, description: String, type: String, endpoint: String })
const api = useApi()
useSeoMeta({ title: () => `${props.title} | Nyle Travel`, description: () => props.description || `Explore ${props.title.toLowerCase()} curated by Nyle Travel.` })
const search = ref('')
const filters = ref({})
const key = computed(() => `catalog-${props.endpoint}`)
const { data: response, status, error, refresh } = await useAsyncData(
  key,
  () => api(props.endpoint, { query: { search: search.value || undefined, ...filters.value } }),
  { watch: [search, filters] },
)
function searchCatalog() { void refresh() }
function retryCatalog() { void refresh() }
const items = computed(() => {
  const data = payloadData(response.value)
  if (Array.isArray(data)) return data
  for (const key of ['tours', 'hotels', 'destinations']) if (Array.isArray(data?.[key])) return data[key]
  return []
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
      <div v-else-if="error" class="empty-state" role="alert">We could not load this collection. <button class="inline-button" @click="retryCatalog">Try again</button></div>
      <CatalogCards v-else :items="items" :type="type" />
    </section>
  </main>
</template>
