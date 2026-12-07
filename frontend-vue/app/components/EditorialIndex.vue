<script setup>
const props = defineProps({ kind: String })
const api = useApi()
const fallbackBlog = [
  { title: "The Great Migration: A Photographer's Guide", excerpt: "Discover the best tips and locations for capturing the world's most spectacular wildlife migration.", slug: 'great-migration-guide', category: 'Safari Guide' },
  { title: 'Top 5 Luxury Beach Resorts in Diani', excerpt: 'Unwind in paradise with a curated list of exclusive and secluded beach getaways.', slug: 'luxury-diani-resorts', category: 'Hotels' },
  { title: 'Sustainable Luxury: Our Commitment to Africa', excerpt: "Learn how we are preserving Africa's natural beauty while providing unforgettable experiences.", slug: 'sustainable-luxury-travel', category: 'Sustainability' },
  { title: 'Hidden Gems of the Northern Frontier', excerpt: "Explore the rugged beauty and unique cultures of Kenya's northern regions.", slug: 'northern-frontier-gems', category: 'Adventure' },
  { title: 'The Art of Slow Travel in the Serengeti', excerpt: 'Why taking your time in the vast plains leads to more meaningful wildlife encounters.', slug: 'slow-travel-serengeti', category: 'Safari' },
  { title: 'Taste of East Africa: A Culinary Journey', excerpt: 'Discover the rich flavors and traditions that make East African cuisine so unique.', slug: 'culinary-journey-east-africa', category: 'Cuisine' },
]
const fallbackOffers = [
  { id: 'early-bird-safari', title: 'Early Bird Safari', discount: 20, description: 'Book 6 months in advance and save 20% on luxury safaris in Maasai Mara and Serengeti.' },
  { id: 'honeymoon-paradise', title: 'Honeymoon Paradise', discount: 15, description: 'Special romance package with private bush dinners and spa treatments at Diani Beach.' },
  { id: 'family-adventure', title: 'Family Adventure', discount: 25, description: "Kids stay and eat free on selected family tours across East Africa's premier parks." },
]
const { data } = await useAsyncData(`editorial-${props.kind}`, () => api(`/settings/${props.kind}`).then(payloadData).catch(() => null))
const items = computed(() => {
  const result = data.value
  const list = Array.isArray(result) ? result : result?.posts || result?.offers || result?.items
  return Array.isArray(list) && list.length ? list : props.kind === 'blog' ? fallbackBlog : fallbackOffers
})
</script>
<template>
  <main><section class="page-hero"><div class="eyebrow light">{{ kind === 'blog' ? 'THE NYLE JOURNAL' : 'CURRENT OFFERS' }}</div><h1>{{ kind === 'blog' ? 'Stories for the curious traveller.' : 'Travel beautifully, for less.' }}</h1><p>{{ kind === 'blog' ? 'Ideas, guides, and inspiration for your next journey.' : 'Explore seasonal offers on thoughtfully curated African journeys.' }}</p></section><section class="section-wrap"><div class="editorial-grid"><article v-for="item in items" :key="item.id || item.slug" class="editorial-card"><div class="eyebrow">{{ item.category || item.date || 'NYLE TRAVEL' }}</div><h2>{{ item.title || item.name }}</h2><p>{{ item.excerpt || item.description }}</p><div v-if="kind === 'offers'" class="offer-discount">Save {{ item.discount || item.discount_percentage || '' }}%</div><NuxtLink class="under-link" :to="`/${kind}/${item.slug || item.id}`">Read more ↗</NuxtLink></article></div></section></main>
</template>
