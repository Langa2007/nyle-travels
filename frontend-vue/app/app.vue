<script setup>
useHead({
  script: import.meta.env.PROD ? [{ src: '/_vercel/insights/script.js', defer: true }] : [],
  link: [
    { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
    { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
    {
      rel: 'stylesheet',
      href: 'https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&family=Playfair+Display:wght@400;500;600;700&family=Montserrat:wght@400;500;600;700&family=Cormorant+Garamond:wght@300;400;500;600;700&display=swap',
    },
  ],
})
</script>

<template>
  <div class="site-shell font-sans antialiased bg-white text-gray-900">
    <SiteHeader />
    <NuxtPage />
    <SiteFooter />
  </div>
</template>
