<script setup>
const menuOpen = ref(false)
const { cart, wishlist, initialize } = useTravelState()
const { locale, t } = useTranslations()
const languageOptions = ['en', 'de', 'fr', 'hi', 'it', 'zh']
const { user } = useAuth()
onMounted(initialize)
</script>

<template>
  <div class="topline">Thoughtfully curated journeys. Unforgettable African experiences.</div>
  <header class="header">
    <NuxtLink to="/" class="brand"><img src="/images/logo.svg" alt="Nyle Travel"><span>NYLE <small>TRAVEL &amp; TOURS</small></span></NuxtLink>
    <button class="menu-toggle" type="button" aria-label="Toggle navigation" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">☰</button>
    <nav :class="{ open: menuOpen }" @click="menuOpen = false">
      <NuxtLink to="/">{{ t('nav.home', 'Home') }}</NuxtLink><NuxtLink to="/tours">{{ t('nav.tours', 'Tours') }}</NuxtLink><NuxtLink to="/safaris">{{ t('nav.safaris', 'Safaris') }}</NuxtLink><NuxtLink to="/destinations">{{ t('nav.destinations', 'Destinations') }}</NuxtLink><NuxtLink to="/hotels">{{ t('nav.hotels', 'Hotels') }}</NuxtLink>
      <NuxtLink to="/wishlist">Saved ({{ wishlist.length }})</NuxtLink><NuxtLink to="/cart">Cart ({{ cart.reduce((total, item) => total + Number(item.quantity || 1), 0) }})</NuxtLink>
      <NuxtLink :to="user ? '/dashboard' : '/login'">{{ user ? t('nav.dashboard', 'My account') : t('nav.signIn', 'Sign in') }}</NuxtLink>
      <NuxtLink to="/contact" class="nav-cta">Plan your trip</NuxtLink>
      <label class="language-switch"><span class="sr-only">Language</span><select v-model="locale" aria-label="Language"><option v-for="code in languageOptions" :key="code" :value="code">{{ code.toUpperCase() }}</option></select></label>
    </nav>
  </header>
</template>
