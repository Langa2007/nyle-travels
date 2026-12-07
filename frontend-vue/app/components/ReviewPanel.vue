<script setup>
const props = defineProps({ tourId: [String, Number] })
const api = useApi()
const { user } = useAuth()
const reviews = ref([])
const loading = ref(true)
const message = ref('')
const form = reactive({ rating: 5, title: '', review_text: '' })
const images = ref([])
const previews = ref([])
async function load() {
  loading.value = true
  try {
    const response = await api(`/reviews/tour/${encodeURIComponent(String(props.tourId))}`)
    const data = payloadData(response)
    reviews.value = Array.isArray(data) ? data : data?.reviews || []
  } catch { reviews.value = [] } finally { loading.value = false }
}
async function submit() {
  if (!user.value) { await navigateTo('/login'); return }
  try {
    const body = new FormData()
    body.append('tour_package_id', String(props.tourId))
    body.append('rating', String(form.rating))
    body.append('title', form.title)
    body.append('review_text', form.review_text)
    images.value.forEach(file => body.append('images', file))
    await api('/reviews', { method: 'POST', body })
    message.value = 'Thank you. Your review has been submitted for moderation.'
    form.title = ''; form.review_text = ''; form.rating = 5
    previews.value.forEach(preview => URL.revokeObjectURL(preview.url))
    previews.value = []; images.value = []
    await load()
  } catch (error) { message.value = error?.data?.message || 'We could not submit your review.' }
}
function chooseImages(event) {
  const selected = Array.from((event.target).files || [])
  if (images.value.length + selected.length > 5) { message.value = 'Maximum 5 review images are allowed.'; return }
  const invalid = selected.find(file => !file.type.startsWith('image/') || file.size > 5 * 1024 * 1024)
  if (invalid) { message.value = 'Choose image files no larger than 5 MB each.'; return }
  images.value = [...images.value, ...selected]
  previews.value = [...previews.value, ...selected.map(file => ({ name: file.name, url: URL.createObjectURL(file) }))]
  message.value = ''
}
function removeImage(index) {
  const [preview] = previews.value.splice(index, 1)
  if (preview) URL.revokeObjectURL(preview.url)
  images.value.splice(index, 1)
}
onMounted(load)
</script>

<template>
  <div class="review-layout">
    <div><p v-if="loading" class="loading">Loading reviews…</p><p v-else-if="!reviews.length" class="empty-state">No approved reviews yet. Be the first to share your experience.</p>
      <article v-for="review in reviews" :key="review.id" class="review-card"><strong>{{ review.title || 'Guest review' }}</strong><div class="review-stars" :aria-label="`${review.rating} out of 5 stars`">{{ '★'.repeat(Number(review.rating || 0)) }}{{ '☆'.repeat(5 - Number(review.rating || 0)) }}</div><p>{{ review.review_text || review.comment || review.review }}</p><div v-if="review.images?.length" class="review-images"><img v-for="image in review.images" :key="image" :src="image" alt="Guest review image"></div><small>{{ review.user_name || review.author || 'Nyle traveller' }}</small></article>
    </div>
    <form class="contact-form review-form" @submit.prevent="submit"><h3>Share your experience</h3><label>Rating<select v-model.number="form.rating"><option v-for="rating in 5" :key="rating" :value="rating">{{ rating }} star{{ rating > 1 ? 's' : '' }}</option></select></label><label>Title<input v-model.trim="form.title" required minlength="5" maxlength="100"></label><label>Your review<textarea v-model.trim="form.review_text" required minlength="20" maxlength="2000" rows="4"></textarea></label><label>Photos<input type="file" accept="image/*" multiple @change="chooseImages"></label><div v-if="previews.length" class="review-images"><figure v-for="(preview, index) in previews" :key="preview.name"><img :src="preview.url" :alt="preview.name"><button type="button" class="inline-button" @click="removeImage(index)">Remove</button></figure></div><p v-if="message" class="notice" role="status">{{ message }}</p><button class="button button-dark" type="submit">Submit review</button></form>
  </div>
</template>
