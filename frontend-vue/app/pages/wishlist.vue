<script setup>
const { wishlist, initialize, removeFromWishlist, addToCart } = useTravelState()
onMounted(initialize)
function clearWishlist() { wishlist.value = []; if (import.meta.client) localStorage.setItem('wishlist', '[]') }
function title(item) { return item.title || item.name || item.tour_name || item.hotel_name || 'Saved trip' }
function href(item) { return `/${item.type === 'hotel' ? 'hotels' : item.type === 'destination' ? 'destinations' : 'tours'}/${item.slug || item.id}` }
</script>
<template>
  <main class="section-wrap"><div class="section-heading"><div><h1>Wishlist</h1><p>Your saved tours and stays.</p></div><button v-if="wishlist.length" class="inline-button" @click="clearWishlist">Clear wishlist</button></div>
    <section v-if="!wishlist.length" class="empty-state"><h2>No saved items yet</h2><p>Save tours and hotels while browsing, then return here when you are ready to plan.</p><NuxtLink to="/tours" class="button button-dark">Explore tours</NuxtLink></section>
    <div v-else class="wishlist-grid"><article v-for="item in wishlist" :key="`${item.type}-${item.id}`" class="travel-card"><NuxtLink :to="href(item)"><div class="card-image"><img :src="item.featured_image || item.image || '/images/hotel-placeholder.svg'" :alt="title(item)"></div><div class="card-body"><div class="eyebrow">{{ item.type || 'tour' }}</div><h2>{{ title(item) }}</h2><p>{{ item.description || item.location || 'Saved for your next Nyle Travel itinerary.' }}</p></div></NuxtLink><div class="card-actions"><NuxtLink :to="href(item)" class="button button-dark">View details</NuxtLink><button class="button button-outline" @click="addToCart(item, item.type || 'tour')">Add to cart</button><button class="inline-button" @click="removeFromWishlist(item.id, item.type)">Remove</button></div></article></div>
  </main>
</template>
