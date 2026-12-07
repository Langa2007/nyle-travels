<script setup>
const route = useRoute()
const offers = {
  'early-bird-safari': { title: 'Early Bird Safari', description: 'Book 6 months in advance and save 20% on luxury safaris in Maasai Mara and Serengeti.', discount: 20 },
  'honeymoon-paradise': { title: 'Honeymoon Paradise', description: 'Special romance package with private bush dinners and spa treatments at Diani Beach.', discount: 15 },
  'family-adventure': { title: 'Family Adventure', description: "Kids stay and eat free on selected family tours across East Africa's premier parks.", discount: 25 },
}
const offer = computed(() => offers[String(route.params.id)])
</script>
<template><main><section v-if="offer" class="section-wrap"><div class="eyebrow">EXCLUSIVE OFFER · SAVE {{ offer.discount }}%</div><h1 class="page-title">{{ offer.title }}</h1><p class="detail-description">{{ offer.description }}</p><NuxtLink to="/contact" class="button button-dark">Ask about this offer</NuxtLink><NuxtLink to="/offers" class="button button-outline">View all offers</NuxtLink></section><section v-else class="section-wrap empty-state"><h1>Offer not found</h1><NuxtLink to="/offers" class="button button-dark">View current offers</NuxtLink></section></main></template>
