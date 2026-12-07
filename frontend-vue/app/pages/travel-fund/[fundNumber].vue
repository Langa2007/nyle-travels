<script setup>
const route = useRoute()
const api = useApi()
const form = reactive({ amount: 0, phone: '' })
const busy = ref(false)
const message = ref('')
const error = ref(false)
const fundNumber = computed(() => String(route.params.fundNumber))
async function contribute() {
  busy.value = true; error.value = false; message.value = ''
  try {
    const result = await api(`/travel-funds/${encodeURIComponent(fundNumber.value)}/contributions`, { method: 'POST', body: form })
    message.value = result.message || 'Contribution request submitted.'
  } catch (failure) { error.value = true; message.value = failure?.data?.message || 'We could not start this contribution.' }
  finally { busy.value = false }
}
</script>
<template><main class="section-wrap"><section class="page-hero"><div class="eyebrow light">SHARED TRAVEL FUND</div><h1>Contribute to {{ fundNumber }}</h1><p>Make a secure contribution toward this journey using M-Pesa.</p></section><div class="detail-content"><section><h2>Make a contribution</h2><p class="detail-description">Your contribution is recorded against the fund ledger and treated as customer funds until booking confirmation.</p><form class="contact-form" @submit.prevent="contribute"><label>Contribution amount (KES)<input v-model.number="form.amount" type="number" min="10" step="1" required></label><label>M-Pesa phone number<input v-model.trim="form.phone" placeholder="2547…" required></label><p v-if="message" :class="error ? 'error' : 'success'" role="status">{{ message }}</p><button class="button button-dark" :disabled="busy">{{ busy ? 'Requesting…' : 'Contribute with M-Pesa' }}</button></form></section><aside class="detail-aside"><div class="eyebrow">FUND CUSTODY</div><h2>Customer funds held separately</h2><p>Contributions are not booked as Nyle revenue immediately. The ledger keeps the contributor balance, supplier payables, and Nyle commission separate until milestones are met.</p><p>Payment availability depends on the M-Pesa provider configuration. If it is unavailable, contact the fund organizer or our travel team.</p><NuxtLink to="/contact" class="button button-outline full-width">Contact Nyle Travel</NuxtLink></aside></div></main></template>
