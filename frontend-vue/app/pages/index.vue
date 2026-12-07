<script setup>
const api = useApi()
const { data: tours } = await useAsyncData('home-tours', () => api('/tours/featured').then(payloadData))
const { data: destinations } = await useAsyncData('home-destinations', () => api('/destinations/featured').then(payloadData))
const { data: hotels } = await useAsyncData('home-hotels', () => api('/hotels/featured').then(payloadData))
const list = (value) => Array.isArray(value) ? value : []
</script>

<template>
  <main>
    <section class="hero"><div class="hero-overlay"></div><div class="hero-content"><div class="eyebrow light">THE ART OF TRAVEL</div><h1>Go beyond<br><em>the ordinary.</em></h1><p>Discover extraordinary places, authentic encounters and journeys designed around you.</p><div class="hero-actions"><NuxtLink to="/tours" class="button button-light">Explore journeys</NuxtLink><NuxtLink to="/custom-journey" class="text-link">Design your trip ↗</NuxtLink></div></div><div class="hero-note">AFRICA, WITH A DIFFERENT PERSPECTIVE</div></section>
    <section class="intro section-wrap"><div class="eyebrow">TRAVEL, REIMAGINED</div><h2>Every journey should<br><em>mean something.</em></h2><p>From iconic wildlife encounters to quiet coastal escapes, we bring together the places, people and details that make a journey unforgettable.</p></section>
    <section class="section-wrap collection"><div class="section-heading"><div><div class="eyebrow">HANDPICKED FOR YOU</div><h2>Featured journeys</h2></div><NuxtLink to="/tours" class="under-link">View all journeys ↗</NuxtLink></div><CatalogCards :items="list(tours)" type="tours" /></section>
    <section class="destination-band"><div><div class="eyebrow light">A CONTINENT OF POSSIBILITIES</div><h2>Find your own<br><em>Africa.</em></h2><p>Explore remarkable landscapes, vibrant cultures and destinations that stay with you.</p><NuxtLink to="/destinations" class="button button-light">Explore destinations</NuxtLink></div><div class="destination-list"><NuxtLink v-for="destination in list(destinations).slice(0, 5)" :key="destination.id" :to="`/destinations/${destination.slug}`"><span>{{ destination.country }}</span><strong>{{ destination.name }}</strong><b>↗</b></NuxtLink><p v-if="!list(destinations).length">Kenya · Tanzania · Rwanda · Zanzibar</p></div></section>
    <section class="section-wrap collection"><div class="section-heading"><div><div class="eyebrow">STAY SOMEWHERE SPECIAL</div><h2>Exceptional stays</h2></div><NuxtLink to="/hotels" class="under-link">Discover hotels ↗</NuxtLink></div><CatalogCards :items="list(hotels)" type="hotels" /></section>
    <section class="closing-cta"><div class="eyebrow light">YOUR NEXT CHAPTER STARTS HERE</div><h2>Let's make it<br><em>unforgettable.</em></h2><NuxtLink to="/contact" class="button button-light">Talk to a travel specialist</NuxtLink></section>
  </main>
</template>
