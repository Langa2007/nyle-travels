<script setup>
import { catalogRows } from '~/utils/catalog-data'

const props = defineProps({ type: String, slug: String })
const api = useApi()
const { addToCart, addToWishlist } = useTravelState()
const { user } = useAuth()
const route = useRoute()
const booking = reactive({ start_date: '', guests: 2, emergency_contact_name: '', emergency_contact_phone: '' })
const notice = ref('')
const busy = ref(false)
const endpoint = computed(() => `/${props.type}/${encodeURIComponent(props.slug)}`)
const dataKey = computed(() => `listing-${props.type}-${props.slug}`)
const { data: response, status } = await useAsyncData(dataKey, () => api(endpoint.value))
const { data: settingsResponse } = await useAsyncData(
  'listing-settings',
  () => api('/settings').then(payloadData).catch(() => null),
)
const payload = computed(() => payloadData(response.value) || {})
const settings = computed(() => payloadData(settingsResponse.value))
const settingsItem = computed(() => {
  const keys = props.type === 'hotels'
    ? ['luxury_stays_sections', 'hotels_catalog']
    : props.type === 'destinations'
      ? ['destinations_sections', 'destinations_catalog']
      : []
  for (const key of keys) {
    const item = catalogRows(settings.value, key).find((entry) => entry.slug === props.slug)
    if (item) return item
  }
  return null
})
const item = computed(() => {
  const value = payload.value
  const record = value?.tour || value?.hotel || value?.destination
    || (value && Object.keys(value).length ? value : null)
  return record || settingsItem.value
})
const itemsType = computed(() => props.type === 'hotels' ? 'hotel' : props.type === 'destinations' ? 'destination' : 'tour')
const price = computed(() => Number(item.value?.base_price || item.value?.price_per_night || item.value?.price || 0))
const title = computed(() => item.value?.name || 'Travel experience')
const image = computed(() => item.value?.featured_image || item.value?.image || item.value?.gallery_images?.[0] || (
  props.type === 'destinations'
    ? '/images/destination-placeholder.svg'
    : props.type === 'hotels'
      ? '/images/stay-placeholder.svg'
      : '/images/hotel-placeholder.svg'
))
useSeoMeta({ title: () => `${title.value} | Nyle Travel`, description: () => item.value?.short_description || item.value?.description || 'Discover a Nyle Travel experience.' })

async function createBooking() {
  if (!user.value) {
    await navigateTo(`/login?redirect=${encodeURIComponent(route.fullPath)}`)
    return
  }
  if (!booking.start_date || !booking.emergency_contact_name || !booking.emergency_contact_phone) {
    notice.value = 'Add a departure date and emergency contact to request this booking.'
    return
  }
  busy.value = true
  notice.value = ''
  try {
    const result = await api('/bookings', { method: 'POST', body: { tour_package_id: item.value.id, ...booking } })
    notice.value = `Booking request received${result.data?.booking?.booking_number ? `: ${result.data.booking.booking_number}` : '.'}`
  } catch (failure) {
    notice.value = failure?.data?.message || 'We could not submit this booking. Please check your details and try again.'
  } finally { busy.value = false }
}
</script>

<template>
  <main>
    <div v-if="status === 'pending'" class="loading detail-loading">Loading details…</div>
    <section v-else-if="!item" class="empty-state detail-loading">This listing could not be found. <NuxtLink to="/tours">Browse journeys</NuxtLink></section>
    <template v-else>
      <section class="detail-hero" :style="{ '--detail-image': `url('${image}')` }"><div class="eyebrow light">NYLE TRAVEL COLLECTION</div><h1>{{ title }}</h1><p>{{ item.destination_name || item.country || item.hotel_type || item.region }}</p></section>
      <section class="section-wrap detail-content">
        <div><div class="eyebrow">THE EXPERIENCE</div><h2>{{ item.short_description || title }}</h2><p class="detail-description">{{ item.description || 'Speak with our travel specialists to learn more about this experience.' }}</p>
          <div v-if="item.highlights?.length"><h3>Highlights</h3><ul><li v-for="highlight in item.highlights" :key="highlight">{{ highlight }}</li></ul></div>
          <div v-if="payload?.itinerary?.length"><h3>Itinerary</h3><ol class="itinerary-list"><li v-for="day in payload.itinerary" :key="day.id || day.day_number"><strong>Day {{ day.day_number }} · {{ day.title }}</strong><p>{{ day.description }}</p></li></ol></div>
          <div v-if="item.amenities?.length"><h3>Amenities</h3><ul><li v-for="amenity in item.amenities" :key="amenity">{{ amenity }}</li></ul></div>
          <div v-if="payload?.tours?.length"><h3>Explore this destination</h3><CatalogCards :items="payload.tours" type="tours" /></div>
        </div>
        <aside class="detail-aside"><div class="eyebrow">START PLANNING</div><h3>{{ price ? `${item.price_currency || 'KES'} ${price.toLocaleString()}` : 'Tailor-made pricing' }}</h3><p>Our team can help tailor this experience to your dates and preferences.</p>
          <label v-if="type === 'tours'" class="form-field">Departure date<input v-model="booking.start_date" type="date" required></label>
          <label v-if="type === 'tours'" class="form-field">Travellers<input v-model.number="booking.guests" type="number" min="1" max="30" required></label>
          <template v-if="type === 'tours'"><label class="form-field">Emergency contact<input v-model.trim="booking.emergency_contact_name" autocomplete="name" placeholder="Contact name"></label><label class="form-field">Emergency phone<input v-model.trim="booking.emergency_contact_phone" autocomplete="tel" placeholder="+254…"></label></template>
          <p v-if="notice" class="notice" role="status">{{ notice }}</p><button class="button button-dark full-width" type="button" :disabled="busy" @click="type === 'tours' ? createBooking() : addToCart(item, itemsType)">{{ busy ? 'Sending…' : type === 'tours' ? 'Request booking' : 'Add to cart' }}</button>
          <button class="button button-outline full-width" type="button" @click="addToWishlist(item, itemsType)">♡ Save to wishlist</button><NuxtLink to="/contact" class="button button-outline full-width">Enquire with an advisor</NuxtLink>
        </aside>
      </section>
      <section v-if="type === 'tours'" class="section-wrap reviews-section"><h2>Guest reviews</h2><ReviewPanel :tour-id="item.id" /></section>
    </template>
  </main>
</template>
