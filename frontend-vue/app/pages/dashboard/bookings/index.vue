<script setup>
const api = useApi()
const { user, loading: authLoading } = useAuth()
const bookings = ref([])
const loading = ref(true)
const error = ref('')
async function load() {
  if (!user.value) { loading.value = false; return }
  try { const result = payloadData(await api('/bookings')); bookings.value = result?.bookings || [] }
  catch (failure) { error.value = failure?.data?.message || 'Unable to load bookings.' }
  finally { loading.value = false }
}
watch(user, () => { void load() }, { immediate: true })
async function cancel(booking) {
  const reason = window.prompt('Please tell us why you would like to cancel this booking:')
  if (!reason) return
  try { await api(`/bookings/${booking.id}/cancel`, { method: 'PATCH', body: { reason } }); await load() }
  catch (failure) { error.value = failure?.data?.message || 'Unable to cancel this booking.' }
}
</script>
<template><main class="section-wrap"><div class="eyebrow">YOUR ACCOUNT</div><h1 class="page-title">My bookings</h1><section v-if="authLoading || loading" class="loading">Loading bookings…</section><section v-else-if="!user" class="empty-state"><h2>Sign in to view bookings</h2><NuxtLink to="/login?redirect=%2Fdashboard%2Fbookings" class="button button-dark">Sign in</NuxtLink></section><p v-else-if="error" class="error" role="alert">{{ error }}</p><section v-else-if="!bookings.length" class="empty-state"><h2>No bookings yet</h2><p>When you book a trip, your itinerary will appear here.</p><NuxtLink to="/tours" class="button button-dark">Browse tours</NuxtLink></section><article v-for="booking in bookings" :key="booking.id" class="booking-entry"><div class="eyebrow">{{ booking.booking_number || booking.id }} · {{ booking.status }}</div><h2>{{ booking.tour_name || 'Nyle Travel booking' }}</h2><p>{{ booking.start_date ? new Date(booking.start_date).toLocaleDateString() : '' }} · {{ booking.guests || 1 }} traveller(s)</p><p>{{ booking.destination_name || '' }}</p><button v-if="['pending','confirmed'].includes(booking.status)" class="button button-outline" @click="cancel(booking)">Request cancellation</button></article></main></template>
