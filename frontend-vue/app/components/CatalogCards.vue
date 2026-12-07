<script setup>
const props = defineProps({ items: { type: Array, default: () => [] }, type: { type: String, default: 'tours' } })
const { addToCart, addToWishlist } = useTravelState()
const fallback = '/images/hotel-placeholder.svg'
function onImageError(event) { (event.target).src = fallback }
function href(item) { return `/${props.type}/${item.slug || item.id}` }
function image(item) { return item.featured_image || fallback }
function price(item) {
  const amount = item.base_price ?? item.price_per_night
  return amount == null ? 'Enquire for pricing' : `${item.price_currency || 'KES'} ${Number(amount).toLocaleString()}`
}
</script>

<template>
  <div v-if="items.length" class="cards-grid">
    <article v-for="item in items" :key="item.id || item.slug" class="travel-card">
      <NuxtLink :to="href(item)">
        <div class="card-image"><img :src="image(item)" :alt="item.name" @error="onImageError"><span v-if="item.is_featured" class="featured-tag">FEATURED</span></div>
        <div class="card-body">
          <div class="eyebrow">{{ item.destination_name || item.country || item.hotel_type || 'NYLE COLLECTION' }}</div>
          <h3>{{ item.name }}</h3>
          <p>{{ item.short_description || item.description || 'Discover a remarkable experience, curated by our travel specialists.' }}</p>
          <div class="card-bottom"><strong>{{ price(item) }}</strong><span>Explore →</span></div>
        </div>
      </NuxtLink>
      <div class="card-actions">
        <button type="button" @click="addToWishlist(item, type === 'hotels' ? 'hotel' : type === 'destinations' ? 'destination' : 'tour')">♡ Save</button>
        <button type="button" @click="addToCart(item, type === 'hotels' ? 'hotel' : 'tour')">Add to cart</button>
      </div>
    </article>
  </div>
  <div v-else class="empty-state">No listings are available right now. Please check back soon.</div>
</template>
