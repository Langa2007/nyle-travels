<script setup>
const route = useRoute()
const articles = {
  'great-migration-guide': { title: "The Great Migration: A Photographer's Guide", sections: [{ title: 'When to Go', text: 'Plan around seasonal movement and allow time for patient, respectful wildlife viewing.' }, { title: 'Essential Gear', text: 'Bring versatile lenses, extra batteries, and protective equipment for dust and changing light.' }, { title: 'Composing the Shot', text: 'Look for natural light, strong composition, and the wider story of the landscape.' }] },
  'luxury-diani-resorts': { title: 'Top 5 Luxury Beach Resorts in Diani', sections: [{ title: 'Almanara Luxury Resort', text: 'A private villa experience close to Diani’s white-sand coastline.' }, { title: 'Alfajiri Villas', text: 'Intimate, personalized stays with beautiful Indian Ocean views.' }, { title: 'The Sands at Nomad', text: 'A relaxed beach retreat with a strong sense of place.' }] },
  'sustainable-luxury-travel': { title: 'Sustainable Luxury: Our Commitment to Africa', sections: [{ title: 'Conservation First', text: 'Support tourism partners who protect wildlife and natural habitats.' }, { title: 'Empowering Communities', text: 'Choose experiences that create lasting opportunities for local communities.' }] },
}
const article = computed(() => articles[String(route.params.slug)])
useSeoMeta({ title: () => article.value ? `${article.value.title} | Nyle Journal` : 'Story not found | Nyle Travel' })
</script>
<template><main><section v-if="article"><section class="page-hero"><div class="eyebrow light">THE NYLE JOURNAL</div><h1>{{ article.title }}</h1></section><article class="page-copy"><section v-for="section in article.sections" :key="section.title"><h2>{{ section.title }}</h2><p>{{ section.text }}</p></section><NuxtLink to="/blog" class="button button-dark">Back to journal</NuxtLink></article></section><section v-else class="section-wrap empty-state"><h1>Story not found</h1><p>This article is no longer available.</p><NuxtLink to="/blog" class="button button-dark">Browse stories</NuxtLink></section></main></template>
