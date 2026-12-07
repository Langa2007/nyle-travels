<script setup>
const api = useApi()
const form = reactive({ name: '', email: '', phone: '', interest: '', message: '', website: '' })
const busy = ref(false)
const message = ref('')
const failed = ref(false)
async function submit() {
  busy.value = true; failed.value = false; message.value = ''
  try {
    const result = await api('/contact', { method: 'POST', body: form })
    message.value = result.message || 'Your inquiry has been received.'
    Object.assign(form, { name: '', email: '', phone: '', interest: '', message: '', website: '' })
  } catch (error) {
    failed.value = true
    message.value = error?.data?.message || 'We could not send your inquiry. Please try again.'
  } finally { busy.value = false }
}
</script>

<template>
  <main><section class="page-hero"><div class="eyebrow light">LET'S TALK TRAVEL</div><h1>Where would you<br><em>like to go?</em></h1><p>Tell us what you have in mind. We'll help you make it happen.</p></section>
    <section class="section-wrap contact-layout"><div><div class="eyebrow">START A CONVERSATION</div><h2>Good journeys<br><em>start here.</em></h2><p>Share a little about the experience you're looking for and a member of our team will be in touch.</p><div class="contact-details"><p><strong>Email</strong><br><a href="mailto:hello@nyletravel.com">hello@nyletravel.com</a></p><p><strong>Phone</strong><br><a href="tel:+254700000000">+254 700 000 000</a></p></div></div>
      <form class="contact-form" @submit.prevent="submit"><label>Your name<input v-model.trim="form.name" required minlength="2" maxlength="120" autocomplete="name" placeholder="Full name"></label><label>Email address<input v-model.trim="form.email" required type="email" autocomplete="email" placeholder="you@example.com"></label><label>Phone number <span>(optional)</span><input v-model.trim="form.phone" autocomplete="tel" placeholder="+254…"></label><label>What are you interested in?<input v-model.trim="form.interest" required minlength="2" placeholder="Safari, beach escape, custom journey…"></label><label>Your message<textarea v-model.trim="form.message" required minlength="10" rows="5" placeholder="Tell us about your ideal trip…"></textarea></label><input v-model="form.website" class="honeypot" tabindex="-1" autocomplete="off"><p v-if="message" :class="failed ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark" :disabled="busy">{{ busy ? 'Sending…' : 'Send enquiry' }}</button></form>
    </section>
  </main>
</template>
