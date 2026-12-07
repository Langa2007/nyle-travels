<script setup>
const props = defineProps({ title: String, intro: String, sections: { type: Array, default: () => [] } })
useSeoMeta({ title: () => `${props.title} | Nyle Travel`, description: () => props.intro })
</script>
<template>
  <main><section class="page-hero"><div class="eyebrow light">NYLE TRAVEL &amp; TOURS</div><h1>{{ title }}</h1><p>{{ intro }}</p></section><article class="page-copy"><p>{{ intro }}</p><section v-for="section in sections || []" :key="section.title"><h2>{{ section.title }}</h2><p>{{ section.text }}</p><ul v-if="section.items?.length"><li v-for="item in section.items" :key="item">{{ item }}</li></ul></section><p>For more information, please <NuxtLink to="/contact">contact our team</NuxtLink>.</p></article></main>
</template>
