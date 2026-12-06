<script setup>
defineProps({ items: { type: Array, default: () => [] }, type: { type: String, default: 'tours' } })
const fallback = '/images/hotel-placeholder.svg'
function image(item) { return item.featured_image || fallback }
function price(item) { const amount = item.base_price ?? item.price_per_night; return amount == null ? 'Enquire for pricing' : `${item.price_currency || 'KES'} ${Number(amount).toLocaleString()}` }
</script>
<template>
  <div v-if="items.length" class="cards-grid">
    <RouterLink v-for="item in items" :key="item.id" class="travel-card" :to="`/${type}/${item.slug}`">
      <div class="card-image"><img :src="image(item)" :alt="item.name" @error="$event.target.src=fallback"/><span v-if="item.is_featured" class="featured-tag">FEATURED</span></div>
      <div class="card-body"><div class="eyebrow">{{ item.destination_name || item.country || item.hotel_type || 'NYLE COLLECTION' }}</div><h3>{{ item.name }}</h3><p>{{ item.short_description || item.description || 'Discover a remarkable experience, curated by our travel specialists.' }}</p><div class="card-bottom"><strong>{{ price(item) }}</strong><span>Explore →</span></div></div>
    </RouterLink>
  </div>
  <div v-else class="empty-state">No listings are available right now. Please check back soon.</div>
</template>
