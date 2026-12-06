<script setup>
import { ref } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
const menuOpen = ref(false)
</script>
<template>
  <div class="site-shell">
    <div class="topline">Thoughtfully curated journeys. Unforgettable African experiences.</div>
    <header class="header">
      <RouterLink to="/" class="brand"><img src="/images/logo.svg" alt="Nyle Travel"/><span>NYLE <small>TRAVEL & TOURS</small></span></RouterLink>
      <button class="menu-toggle" @click="menuOpen=!menuOpen" aria-label="Toggle navigation">☰</button>
      <nav :class="{open:menuOpen}">
        <RouterLink to="/">Home</RouterLink><RouterLink to="/tours">Tours</RouterLink><RouterLink to="/safaris">Safaris</RouterLink><RouterLink to="/destinations">Destinations</RouterLink><RouterLink to="/hotels">Hotels</RouterLink><RouterLink to="/contact" class="nav-cta">Plan your trip</RouterLink>
      </nav>
    </header>
    <RouterView />
    <footer class="footer"><div><div class="footer-brand">NYLE TRAVEL & TOURS</div><p>Meaningful journeys, thoughtfully designed across Africa and beyond.</p></div><div class="footer-links"><RouterLink to="/tours">Tours</RouterLink><RouterLink to="/destinations">Destinations</RouterLink><RouterLink to="/hotels">Hotels</RouterLink><RouterLink to="/contact">Contact</RouterLink></div><small>© {{ new Date().getFullYear() }} Nyle Travel & Tours. All rights reserved.</small></footer>
  </div>
</template>
