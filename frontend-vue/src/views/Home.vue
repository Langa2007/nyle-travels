<script setup>
import { onMounted, ref } from 'vue'
import { getList } from '../api'
import CatalogCards from '../components/CatalogCards.vue'
const tours=ref([]), destinations=ref([]), hotels=ref([]), loading=ref(true)
onMounted(async()=>{ try { [tours.value,destinations.value,hotels.value]=await Promise.all([getList('/tours/featured'),getList('/destinations/featured'),getList('/hotels/featured')]) } catch(e) { console.error('Could not load catalogue',e) } finally { loading.value=false } })
</script>
<template>
  <main>
    <section class="hero"><div class="hero-overlay"></div><div class="hero-content"><div class="eyebrow light">THE ART OF TRAVEL</div><h1>Go beyond<br/><em>the ordinary.</em></h1><p>Discover extraordinary places, authentic encounters and journeys designed around you.</p><div class="hero-actions"><RouterLink to="/tours" class="button button-light">Explore journeys</RouterLink><RouterLink to="/contact" class="text-link">Design your trip ↗</RouterLink></div></div><div class="hero-note">AFRICA, WITH A DIFFERENT PERSPECTIVE</div></section>
    <section class="intro section-wrap"><div class="eyebrow">TRAVEL, REIMAGINED</div><h2>Every journey should<br/><em>mean something.</em></h2><p>From iconic wildlife encounters to quiet coastal escapes, we bring together the places, people and details that make a journey unforgettable.</p></section>
    <section class="section-wrap collection"><div class="section-heading"><div><div class="eyebrow">HANDPICKED FOR YOU</div><h2>Featured journeys</h2></div><RouterLink to="/tours" class="under-link">View all journeys ↗</RouterLink></div><p v-if="loading" class="loading">Discovering journeys…</p><CatalogCards v-else :items="tours" type="tours"/></section>
    <section class="destination-band"><div><div class="eyebrow light">A CONTINENT OF POSSIBILITIES</div><h2>Find your own<br/><em>Africa.</em></h2><p>Explore remarkable landscapes, vibrant cultures and destinations that stay with you.</p><RouterLink to="/destinations" class="button button-light">Explore destinations</RouterLink></div><div class="destination-list"><RouterLink v-for="d in destinations.slice(0,5)" :key="d.id" :to="`/destinations/${d.slug}`"><span>{{ d.country }}</span><strong>{{ d.name }}</strong><b>↗</b></RouterLink><p v-if="!destinations.length">Kenya · Tanzania · Rwanda · Zanzibar</p></div></section>
    <section class="section-wrap collection"><div class="section-heading"><div><div class="eyebrow">STAY SOMEWHERE SPECIAL</div><h2>Exceptional stays</h2></div><RouterLink to="/hotels" class="under-link">Discover hotels ↗</RouterLink></div><CatalogCards :items="hotels" type="hotels"/></section>
    <section class="closing-cta"><div class="eyebrow light">YOUR NEXT CHAPTER STARTS HERE</div><h2>Let's make it<br/><em>unforgettable.</em></h2><RouterLink to="/contact" class="button button-light">Talk to a travel specialist</RouterLink></section>
  </main>
</template>
