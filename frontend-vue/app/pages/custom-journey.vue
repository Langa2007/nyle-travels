<script setup>
const api = useApi()
const form = reactive({ name: '', email: '', phone: '', interest: 'Bespoke journey', destination: '', dates: '', travellers: 2, budget: '', message: '', website: '' })
const busy = ref(false)
const message = ref('')
const error = ref(false)
async function submit() {
  busy.value = true; error.value = false; message.value = ''
  try {
    const result = await api('/contact', {
      method: 'POST',
      body: { name: form.name, email: form.email, phone: form.phone, interest: form.interest, message: `Destination: ${form.destination}\nDates: ${form.dates}\nTravellers: ${form.travellers}\nBudget: ${form.budget}\n\n${form.message}`, website: form.website },
    })
    message.value = result.message || 'Your brief is on our desk.'
    Object.assign(form, { name: '', email: '', phone: '', destination: '', dates: '', travellers: 2, budget: '', message: '', website: '' })
  } catch (failure) { error.value = true; message.value = failure?.data?.message || 'We could not submit your travel brief.' }
  finally { busy.value = false }
}
</script>
<template>
  <main><section class="page-hero"><div class="eyebrow light">BESPOKE ROUTE DESIGN</div><h1>Your journey,<br><em>designed around you.</em></h1><p>Share your ideas with our travel specialists and we'll plan the details end to end.</p></section>
    <section class="section-wrap contact-layout"><div><div class="eyebrow">PERSONAL TRAVEL DESIGN</div><h2>Luxury without<br><em>guesswork.</em></h2><p>From the first idea to your return home, we combine local knowledge with thoughtful planning.</p><div class="editorial-card"><h3>Handled end to end</h3><p>Destination advice, tailored experiences, accommodation, and practical trip planning in one conversation.</p></div></div>
      <form class="contact-form" @submit.prevent="submit"><label>Your name<input v-model.trim="form.name" required autocomplete="name"></label><label>Email address<input v-model.trim="form.email" type="email" required autocomplete="email"></label><label>Phone<input v-model.trim="form.phone" autocomplete="tel"></label><label>Where would you like to go?<input v-model.trim="form.destination" required placeholder="Kenya, Zanzibar, Tanzania…"></label><div class="form-pair"><label>Travel dates<input v-model.trim="form.dates" placeholder="Flexible or preferred dates"></label><label>Travellers<input v-model.number="form.travellers" type="number" min="1" max="30"></label></div><label>Approximate budget<input v-model.trim="form.budget" placeholder="Optional"></label><label>Tell us about your ideal trip<textarea v-model.trim="form.message" rows="4" minlength="10" required></textarea></label><input v-model="form.website" class="honeypot" tabindex="-1" autocomplete="off"><p v-if="message" :class="error ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark" :disabled="busy">{{ busy ? 'Sending…' : 'Send my brief' }}</button></form>
    </section>
  </main>
</template>
