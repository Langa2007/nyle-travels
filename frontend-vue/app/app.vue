<script setup>
useHead({
  script: import.meta.env.PROD ? [{ src: '/_vercel/insights/script.js', defer: true }] : [],
})
</script>

<template>
  <div class="site-shell">
    <SiteHeader />
    <NuxtPage />
    <SiteFooter />
  </div>
</template>
