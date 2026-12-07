<script setup>
const api = useApi()
const email = ref('')
const message = ref('')
const busy = ref(false)
async function subscribe() {
  busy.value = true; message.value = ''
  try {
    const result = await api('/newsletter/subscribe', { method: 'POST', body: { email: email.value } })
    message.value = result.message || 'Thanks for subscribing.'
    email.value = ''
  } catch (error) { message.value = error?.data?.message || 'Unable to subscribe right now.' }
  finally { busy.value = false }
}
</script>
<template>
  <footer class="footer">
    <div><div class="footer-brand">NYLE TRAVEL &amp; TOURS</div><p>Meaningful journeys, thoughtfully designed across Africa and beyond.</p></div>
    <div class="footer-links">
      <NuxtLink to="/about">About</NuxtLink><NuxtLink to="/tours">Tours</NuxtLink><NuxtLink to="/destinations">Destinations</NuxtLink>
      <NuxtLink to="/hotels">Hotels</NuxtLink><NuxtLink to="/blog">Journal</NuxtLink><NuxtLink to="/contact">Contact</NuxtLink>
      <NuxtLink to="/travel-fund">Travel funds</NuxtLink><NuxtLink to="/faqs">FAQs</NuxtLink><NuxtLink to="/privacy">Privacy</NuxtLink>
    </div>
    <form class="footer-newsletter" @submit.prevent="subscribe"><label for="newsletter-email">Travel inspiration, occasionally.</label><div><input id="newsletter-email" v-model.trim="email" type="email" required placeholder="Email address"><button type="submit" :disabled="busy">{{ busy ? 'Joining…' : 'Subscribe' }}</button></div><small v-if="message" role="status">{{ message }}</small></form>
    <small>© {{ new Date().getFullYear() }} Nyle Travel &amp; Tours. All rights reserved.</small>
  </footer>
</template>
