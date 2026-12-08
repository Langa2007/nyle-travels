<script setup>
const props = defineProps({
  items: { type: Array, default: () => [] },
  type: { type: String, default: 'tours' },
})
const { wishlist, addToWishlist, removeFromWishlist } = useTravelState()
const isHotel = computed(() => props.type === 'hotels')
const itemType = computed(() => props.type === 'destinations' ? 'destination' : isHotel.value ? 'hotel' : 'tour')

function href(item) {
  const section = itemType.value === 'destination' ? 'destinations' : isHotel.value ? 'hotels' : props.type === 'safaris' ? 'safaris' : 'tours'
  return `/${section}/${item.slug || item.id}`
}

function image(item) {
  const imagePath = item.featured_image || item.image || item.gallery_images?.[0]
  if (imagePath) return imagePath
  if (props.type === 'destinations') return '/images/destination-placeholder.svg'
  return isHotel.value ? '/images/stay-placeholder.svg' : ''
}

function destination(item) {
  return item.destination_name || item.destination?.name || item.destination || item.country || ''
}

function price(item) {
  const amount = isHotel.value
    ? item.price_per_night ?? item.price
    : item.base_price ?? item.price
  if (amount == null) return ''
  return `${item.price_currency || 'KES'} ${Number(amount).toLocaleString()}`
}

function isWishlisted(item) {
  return wishlist.value.some((entry) => entry.id === item.id && entry.type === itemType.value)
}

function toggleWishlist(item) {
  if (isWishlisted(item)) {
    removeFromWishlist(item.id, itemType.value)
  } else {
    addToWishlist(item, itemType.value)
  }
}
</script>

<template>
  <div v-if="items.length" class="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
    <article
      v-for="item in items"
      :key="item.id || item.slug"
      class="group overflow-hidden rounded-3xl bg-white shadow-lg transition-shadow duration-300 hover:shadow-2xl"
    >
      <div class="relative h-64 overflow-hidden bg-gradient-to-br from-gray-200 via-gray-100 to-gray-300">
        <img
          v-if="image(item)"
          :src="image(item)"
          :alt="item.name"
          loading="lazy"
          decoding="async"
          class="h-full w-full object-cover transition-transform duration-700 group-hover:scale-110"
        >
        <div class="absolute inset-0 bg-gradient-to-t from-black/60 via-transparent to-transparent" />
        <span class="absolute left-4 top-4 rounded-full bg-primary-500 px-3 py-1 text-xs font-semibold text-white">
          {{ item.badge || 'Popular' }}
        </span>
        <button
          type="button"
          class="absolute right-4 top-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/90 backdrop-blur-sm transition hover:bg-white"
          :aria-label="isWishlisted(item) ? 'Remove from Wishlist' : 'Add to Wishlist'"
          @click="toggleWishlist(item)"
        >
          <svg
            class="h-5 w-5 transition-colors"
            :class="isWishlisted(item) ? 'fill-red-500 text-red-500' : 'text-gray-600'"
            viewBox="0 0 24 24"
            :fill="isWishlisted(item) ? 'currentColor' : 'none'"
            aria-hidden="true"
          >
            <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
          </svg>
        </button>
        <div v-if="price(item)" class="absolute bottom-4 left-4 text-white">
          <span class="text-2xl font-bold">{{ price(item) }}</span>
          <span class="text-sm opacity-90">{{ isHotel ? '/night' : '/person' }}</span>
        </div>
      </div>

      <div class="p-6">
        <div class="mb-2 flex items-center text-sm text-gray-500">
          <span>{{ destination(item) }}</span>
          <span v-if="destination(item) && (item.duration_days || item.duration)" class="mx-2">•</span>
          <span v-if="item.duration_days || item.duration">
            {{ item.duration_days ? `${item.duration_days} Days` : item.duration }}
          </span>
          <template v-if="!isHotel && (item.max_group_size || item.maxGroupSize)">
            <span class="mx-2">•</span>
            <span>Max {{ item.max_group_size || item.maxGroupSize }}</span>
          </template>
        </div>

        <h3 class="mb-3 text-xl font-semibold text-gray-900 transition-colors group-hover:text-primary-600">
          <NuxtLink :to="href(item)">{{ item.name }}</NuxtLink>
        </h3>
        <p v-if="item.short_description || item.shortDescription || item.description" class="mb-4 line-clamp-2 text-sm text-gray-600">
          {{ item.short_description || item.shortDescription || item.description }}
        </p>

        <ul v-if="Array.isArray(item.highlights) && item.highlights.length" class="mb-4 space-y-2">
          <li v-for="highlight in item.highlights.slice(0, 2)" :key="highlight" class="flex items-center text-sm text-gray-600">
            <span class="mr-2 h-1.5 w-1.5 shrink-0 rounded-full bg-primary-500" />
            <span class="truncate">{{ highlight }}</span>
          </li>
        </ul>

        <div class="flex items-center justify-between border-t border-gray-100 pt-4">
          <div class="flex items-center">
            <svg class="h-5 w-5 fill-yellow-400 text-yellow-400" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path d="m12 2.5 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9L12 2.5Z" />
            </svg>
            <span class="ml-2 font-semibold text-gray-900">{{ item.average_rating || item.rating || item.star_rating || '4.9' }}</span>
            <span class="mx-2 text-gray-300">|</span>
            <span class="text-sm text-gray-500">{{ item.review_count || item.reviewCount || 10 }} reviews</span>
          </div>
          <NuxtLink :to="href(item)" class="rounded-lg border border-primary-600 px-4 py-2 text-sm font-medium text-primary-700 transition hover:bg-primary-50">
            View Details
          </NuxtLink>
        </div>
      </div>
    </article>
  </div>
</template>
