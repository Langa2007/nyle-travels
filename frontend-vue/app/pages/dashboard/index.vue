<script setup>
const api = useApi()
const { user, loading: authLoading, signOut } = useAuth()
const bookings = ref([])
const loading = ref(true)
const error = ref('')
async function loadBookings() {
  if (!user.value) { loading.value = false; return }
  try {
    const response = await api('/bookings')
    const result = payloadData(response)
    bookings.value = result?.bookings || []
  } catch (failure) { error.value = failure?.data?.message || 'Unable to load your bookings.' }
  finally { loading.value = false }
}
watch(user, () => { void loadBookings() }, { immediate: true })
</script>
<template>
  <main class="section-wrap"><div v-if="authLoading" class="loading">Loading your account…</div><section v-else-if="!user" class="empty-state"><h1>Sign in to view your account</h1><NuxtLink to="/login?redirect=%2Fdashboard" class="button button-dark">Sign in</NuxtLink></section><template v-else>
    <section class="detail-hero"><div class="eyebrow light">NYLE INNER CIRCLE</div><h1>Welcome home,<br><em>{{ user.first_name || user.name || 'Traveler' }}.</em></h1><p>Your private concierge is ready to craft your next unforgettable experience.</p><NuxtLink to="/tours" class="button button-light">Explore new destinations</NuxtLink></section>
    <section class="section-wrap"><div class="section-heading"><div><div class="eyebrow">YOUR TRAVEL</div><h2>Your Luxury Itineraries</h2></div><NuxtLink to="/dashboard/bookings" class="under-link">View all bookings →</NuxtLink></div><p v-if="loading" class="loading">Loading bookings…</p><p v-else-if="error" class="error" role="alert">{{ error }}</p><section v-else-if="!bookings.length" class="empty-state"><h2>No active bookings yet</h2><p>Explore our collection of luxury safaris and retreats to start planning.</p><NuxtLink to="/tours" class="button button-outline">Browse tours</NuxtLink></section>
      <article v-for="booking in bookings.slice(0, 3)" :key="booking.id" class="booking-entry"><div class="eyebrow">{{ booking.status || 'Booking' }} · {{ booking.booking_number || '' }}</div><h3>{{ booking.tour_name || 'Nyle Travel booking' }}</h3><p>{{ booking.start_date ? new Date(booking.start_date).toLocaleDateString() : '' }} · {{ booking.guests || 1 }} traveller(s)</p></article>
    </section>
    <section class="editorial-grid"><NuxtLink to="/dashboard/profile" class="editorial-card"><h2>Profile &amp; settings</h2><p>Update your personal details and account information.</p></NuxtLink><NuxtLink to="/travel-fund" class="editorial-card"><h2>Travel funds</h2><p>View trip funds and contribution links.</p></NuxtLink><NuxtLink to="/wishlist" class="editorial-card"><h2>Saved journeys</h2><p>Return to the trips and stays you saved.</p></NuxtLink></section><button class="inline-button" @click="signOut">Sign out</button>
  </template></main>
</template>
