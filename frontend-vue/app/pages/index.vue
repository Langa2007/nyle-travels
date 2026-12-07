<script setup>
const api = useApi()
const { t } = useTranslations()
const searchQuery = ref('')
const searchOpen = ref(false)
const searchError = ref('')
const selectedItem = ref(null)
const bestTimeToVisit = ref('')
const searchParams = reactive({ date: '', guests: 2 })
const currentSlide = ref(0)
const copiedCode = ref('')
const video = ref(null)
const isPlaying = ref(false)
const isMuted = ref(true)
const showThumbnail = ref(true)
const videoUrl = '/videos/showcase.mp4'
let slideTimer
const searchContainer = ref(null)

const { data: tours } = await useAsyncData('home-tours', () => api('/tours/featured').then(payloadData))
const { data: destinations } = await useAsyncData('home-destinations', () => api('/destinations/featured').then(payloadData))
const { data: hotels } = await useAsyncData('home-hotels', () => api('/hotels/featured').then(payloadData))

const heroSlides = [
  {
    image: 'https://picsum.photos/seed/bj6tly/800/600',
    title: 'Luxury Safari Experience',
    subtitle: 'Witness the Great Migration',
    description: 'Experience the untamed beauty of Africa in unparalleled luxury',
  },
  {
    image: 'https://picsum.photos/seed/7dt4ou/800/600',
    title: 'Pristine Beach Retreats',
    subtitle: 'Indian Ocean Paradise',
    description: 'Relax on white sandy beaches with world-class amenities',
  },
  {
    image: 'https://picsum.photos/seed/f92ta9/800/600',
    title: 'Mountain Majesty',
    subtitle: 'Climb Kilimanjaro',
    description: "Conquer Africa's highest peak in style",
  },
  {
    image: 'https://picsum.photos/seed/7gup6o/800/600',
    title: 'Cultural Immersion',
    subtitle: 'Meet Local Tribes',
    description: 'Discover the rich heritage and traditions of East Africa',
  },
  {
    image: 'https://picsum.photos/seed/60xk0t/800/600',
    title: 'Majestic Waterfalls',
    subtitle: 'Victoria Falls & Beyond',
    description: 'Witness the breathtaking power of nature firsthand',
  },
]

const stats = [
  { value: '10,000+', label: 'Happy Travelers', icon: 'users', color: 'from-blue-500 to-cyan-500' },
  { value: '150+', label: 'Destinations', icon: 'map', color: 'from-green-500 to-emerald-500' },
  { value: '4.9/5', label: 'Customer Rating', icon: 'star', color: 'from-yellow-500 to-orange-500' },
  { value: '25+', label: 'Awards Won', icon: 'award', color: 'from-purple-500 to-pink-500' },
  { value: '50+', label: 'Partner Hotels', icon: 'globe', color: 'from-red-500 to-rose-500' },
  { value: '98%', label: 'Satisfaction Rate', icon: 'heart', color: 'from-indigo-500 to-blue-500' },
]

const tripSteps = ['Pick a trip', 'Choose solo or group', 'Split equally', 'Track securely']
const tripBenefits = [
  {
    title: 'Equal member contributions',
    text: 'Split the trip cost across friends, family, or chama members so everyone pays their agreed share directly.',
  },
  {
    title: 'M-Pesa friendly installments',
    text: 'Start with a deposit, then contribute over time through simple payment links built for Kenyan travellers.',
  },
  {
    title: 'Secure fund tracking',
    text: 'Every payment is recorded against the trip fund before supplier payouts or Nyle commission are released.',
  },
]
const whyChooseUs = [
  {
    title: 'Safety First',
    description: 'Your safety is our top priority with 24/7 support and emergency protocols.',
    color: 'from-blue-500 to-cyan-500',
  },
  {
    title: 'Luxury Experiences',
    description: 'Hand-picked premium accommodations and exclusive experiences.',
    color: 'from-yellow-500 to-orange-500',
  },
  {
    title: 'Expert Guides',
    description: 'Knowledgeable local guides with years of experience.',
    color: 'from-green-500 to-emerald-500',
  },
  {
    title: '24/7 Concierge',
    description: 'Round-the-clock personal assistance throughout your journey.',
    color: 'from-purple-500 to-pink-500',
  },
]
const defaultDestinations = [
  {
    name: 'Maasai Mara',
    country: 'Kenya',
    slug: 'maasai-mara',
    image: 'https://picsum.photos/seed/dest1/800/600',
    description: "Witness the Great Migration and the Big Five in Africa's most famous reserve.",
    tours: 24,
    hotels: 18,
    rating: 4.9,
  },
  {
    name: 'Diani Beach',
    country: 'Kenya',
    slug: 'diani-beach',
    image: 'https://picsum.photos/seed/dest2/800/600',
    description: 'Pristine white sands and crystal-clear waters of the Indian Ocean.',
    tours: 15,
    hotels: 32,
    rating: 4.8,
  },
  {
    name: 'Amboseli',
    country: 'Kenya',
    slug: 'amboseli',
    image: 'https://picsum.photos/seed/dest3/800/600',
    description: 'Iconic views of Mount Kilimanjaro and large elephant herds.',
    tours: 18,
    hotels: 12,
    rating: 4.7,
  },
  {
    name: 'Tsavo',
    country: 'Kenya',
    slug: 'tsavo',
    image: 'https://picsum.photos/seed/dest4/800/600',
    description: "Kenya's largest national park with diverse landscapes and wildlife.",
    tours: 20,
    hotels: 15,
    rating: 4.6,
  },
  {
    name: 'Lake Nakuru',
    country: 'Kenya',
    slug: 'lake-nakuru',
    image: 'https://picsum.photos/seed/dest5/800/600',
    description: 'Famous for flamingos and rhino sanctuary.',
    tours: 12,
    hotels: 8,
    rating: 4.5,
  },
  {
    name: 'Samburu',
    country: 'Kenya',
    slug: 'samburu',
    image: 'https://picsum.photos/seed/dest6/800/600',
    description: 'Unique wildlife species and rich Samburu culture.',
    tours: 14,
    hotels: 10,
    rating: 4.7,
  },
]
const offers = [
  {
    id: 1,
    title: 'Early Bird Safari',
    description: 'Book 6 months in advance and save big on luxury safaris',
    discount: 20,
    code: 'EARLYBIRD20',
    validUntil: '2024-06-30',
    type: 'Early Bird',
    image: 'https://picsum.photos/seed/dnanf/800/600',
  },
  {
    id: 2,
    title: 'Honeymoon Paradise',
    description: 'Special romance package with spa treatments and champagne',
    discount: 15,
    code: 'HONEYMOON15',
    validUntil: '2024-12-31',
    type: 'Romance',
    image: 'https://picsum.photos/seed/qii2pf/800/600',
  },
  {
    id: 3,
    title: 'Family Adventure',
    description: 'Kids stay and eat free on selected family tours',
    discount: 25,
    code: 'FAMILY25',
    validUntil: '2024-08-31',
    type: 'Family',
    image: 'https://picsum.photos/seed/o4lgl9/800/600',
  },
]
const testimonials = [
  {
    name: 'Sarah Johnson',
    location: 'United Kingdom',
    tour: 'Great Migration Safari',
    text: 'Absolutely incredible experience! The team at Nyle Travel curated the perfect safari for us. From the luxury accommodations to the expert guides, every detail was perfect. Seeing the wildebeest migration was a dream come true.',
    date: 'March 2024',
  },
  {
    name: 'Michael Chen',
    location: 'Singapore',
    tour: 'Luxury Beach Retreat',
    text: 'The beach villa in Diani was paradise on earth. The attention to detail and personalized service made our honeymoon unforgettable. Already planning our next trip with Nyle!',
    date: 'February 2024',
  },
  {
    name: 'Emma Williams',
    location: 'Australia',
    tour: 'Kilimanjaro Climb',
    text: "Conquering Kilimanjaro was challenging but the support from Nyle's team was outstanding. The guides were professional, the equipment was top-notch, and the celebration at the summit was magical.",
    date: 'January 2024',
  },
]
const blogPosts = [
  {
    title: 'Ultimate Guide to the Great Migration',
    excerpt: "Everything you need to know about witnessing one of nature's greatest spectacles.",
    image: 'https://picsum.photos/seed/xbuiz9/800/600',
    author: 'Faith Njeri',
    date: 'March 15, 2024',
    category: 'Safari Guide',
    slug: 'great-migration-guide',
  },
  {
    title: 'Top 10 Luxury Beach Resorts in Diani',
    excerpt: "Discover the most exclusive beachfront properties along Kenya's coast.",
    image: 'https://picsum.photos/seed/qsmzqu/800/600',
    author: 'David Otieno',
    date: 'March 10, 2024',
    category: 'Hotels',
    slug: 'luxury-diani-resorts',
  },
  {
    title: 'Photography Tips for Safari',
    excerpt: 'Expert advice on capturing stunning wildlife photos during your safari.',
    image: 'https://picsum.photos/seed/3vr8iq/800/600',
    author: 'Thomas Wright',
    date: 'March 5, 2024',
    category: 'Photography',
    slug: 'safari-photography-tips',
  },
  {
    title: 'Sustainable Luxury Travel in Africa',
    excerpt: "How we're preserving nature while providing unforgettable experiences.",
    image: 'https://picsum.photos/seed/ack89b/800/600',
    author: 'Mwangi Kamau',
    date: 'February 28, 2024',
    category: 'Sustainability',
    slug: 'sustainable-luxury-travel',
  },
]
const instagramImages = [
  'https://picsum.photos/seed/efr52f/800/600',
  'https://picsum.photos/seed/syv2td/800/600',
  'https://picsum.photos/seed/xvue2/800/600',
  'https://picsum.photos/seed/30nl4f/800/600',
  'https://picsum.photos/seed/5pjwia/800/600',
  'https://picsum.photos/seed/22q29q/800/600',
]
const partners = [
  { name: 'Kenya Airways', logo: '/brands/kenya-airways.svg' },
  { name: 'KWS', logo: '/brands/kws.svg' },
  { name: 'Jambojet', logo: '/brands/jambojet.svg' },
  { name: 'Sarova Hotels', logo: 'https://www.sarovahotels.com/assets/images/logo.png' },
  { name: 'Serena Hotels', logo: '/brands/serena-hotels.svg' },
  { name: 'Safarilink', logo: '/brands/safarilink.svg' },
  { name: 'IATA', logo: '/brands/iata-svgrepo-com.svg' },
]

const tourList = computed(() => Array.isArray(tours.value) ? tours.value : [])
const destinationList = computed(() =>
  Array.isArray(destinations.value) && destinations.value.length
    ? destinations.value.slice(0, 6)
    : defaultDestinations,
)
const hotelList = computed(() => Array.isArray(hotels.value) ? hotels.value : [])
const currentHero = computed(() => heroSlides[currentSlide.value])
const searchableItems = computed(() => [
  ...destinationList.value.map((destination) => ({
    id: `dest-${destination.id || destination.slug}`,
    name: destination.name,
    slug: destination.slug,
    type: 'destination',
    subtitle: `${destination.region ? `${destination.region}, ` : ''}${destination.country || 'Kenya'}`,
    bestTimeToVisit: destination.best_time_to_visit || destination.bestTimeToVisit || '',
  })),
  ...hotelList.value.map((hotel) => ({
    id: `hotel-${hotel.id || hotel.slug}`,
    name: hotel.name,
    slug: hotel.slug,
    type: 'hotel',
    subtitle: `Hotel in ${hotel.destination || 'Kenya'}`,
    bestTimeToVisit: '',
  })),
  ...tourList.value.map((tour) => {
    const isSafari = tour.type === 'safari'
    const destination = tour.destination?.name || tour.destination_name || tour.destination || 'Kenya'
    const duration = tour.duration_days ? `${tour.duration_days} days` : tour.duration || ''

    return {
      id: `tour-${tour.id || tour.slug}`,
      name: tour.name,
      slug: tour.slug,
      type: isSafari ? 'safari' : 'tour',
      subtitle: `${isSafari ? 'Safari' : 'Tour'}${destination ? ` in ${destination}` : ''}${duration ? ` - ${duration}` : ''}`,
      bestTimeToVisit: '',
    }
  }),
])
const filteredItems = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return []

  return searchableItems.value
    .filter((item) => item.name.toLowerCase().includes(query) || item.subtitle.toLowerCase().includes(query))
    .sort((a, b) => Number(b.name.toLowerCase().startsWith(query)) - Number(a.name.toLowerCase().startsWith(query)) || a.name.localeCompare(b.name))
})

function selectSearchItem(item) {
  selectedItem.value = item
  searchQuery.value = item.name
  searchOpen.value = false
  searchError.value = ''
  bestTimeToVisit.value = item.type === 'destination' ? item.bestTimeToVisit : ''
}

function showDatePicker(event) {
  event.target.type = 'date'
}

function hideDatePicker(event) {
  if (!searchParams.date) event.target.type = 'text'
}

async function toggleVideo() {
  if (isPlaying.value) {
    video.value?.pause()
    return
  }
  if (showThumbnail.value) {
    showThumbnail.value = false
    await nextTick()
  }
  await video.value?.play()
}

function toggleMute() {
  if (!video.value) return
  video.value.muted = !isMuted.value
  isMuted.value = !isMuted.value
}

async function copyCode(code) {
  await navigator.clipboard.writeText(code)
  copiedCode.value = code
}

function search() {
  let item = selectedItem.value
  if (!item && filteredItems.value.length) {
    item = filteredItems.value[0]
    selectSearchItem(item)
  }
  if (!item) {
    searchError.value = 'Please type and select a destination, hotel, tour, or safari!'
    return
  }

  const dateQuery = searchParams.date
    ? `?date=${encodeURIComponent(new Date(searchParams.date).toISOString())}`
    : ''
  if (item.type === 'destination') {
    navigateTo(`/destinations${dateQuery}#${item.slug}`)
  } else if (item.type === 'hotel') {
    navigateTo(`/hotels/${item.slug}${dateQuery}`)
  } else {
    const section = item.type === 'safari' ? 'safaris' : 'tours'
    navigateTo(`/${section}/${item.slug}${dateQuery}`)
  }
}

onMounted(() => {
  slideTimer = window.setInterval(() => {
    currentSlide.value = (currentSlide.value + 1) % heroSlides.length
  }, 30000)
  document.addEventListener('click', closeSearchDropdown)
})

function closeSearchDropdown(event) {
  if (!searchContainer.value?.contains(event.target)) searchOpen.value = false
}

onBeforeUnmount(() => {
  window.clearInterval(slideTimer)
  document.removeEventListener('click', closeSearchDropdown)
})
</script>

<template>
  <main class="overflow-hidden">
    <section class="relative z-10 flex min-h-screen items-center justify-center bg-gray-900 text-center text-white">
      <img
        :key="currentHero.image"
        :src="currentHero.image"
        :alt="currentHero.title"
        class="absolute inset-0 h-full w-full object-cover transition-opacity duration-1000"
      >
      <div class="absolute inset-0 bg-gradient-to-b from-black/60 via-black/35 to-black/65" />
      <div class="relative z-10 mx-auto w-full max-w-5xl px-4 pb-20 pt-32">
        <div class="mx-auto max-w-4xl">
          <span class="mb-6 inline-block rounded-full border border-white/30 px-4 py-2 text-sm backdrop-blur-sm">
            {{ currentHero.subtitle }}
          </span>
          <h1 class="mb-6 font-serif text-5xl font-bold drop-shadow-lg md:text-7xl">{{ currentHero.title }}</h1>
          <p class="mx-auto mb-10 max-w-2xl text-xl text-gray-200 drop-shadow-md md:text-2xl">
            {{ currentHero.description }}
          </p>
        </div>

        <form ref="searchContainer" class="relative z-30 mx-auto max-w-5xl rounded-2xl border border-white/20 bg-white/10 p-4 backdrop-blur-xl md:p-6" @submit.prevent="search">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-12">
            <div class="relative md:col-span-5">
              <svg class="absolute left-3 top-1/2 z-10 h-5 w-5 -translate-y-1/2 text-white/60" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="M20 10c0 5-8 12-8 12S4 15 4 10a8 8 0 1 1 16 0Z" stroke="currentColor" stroke-width="1.7" />
                <circle cx="12" cy="10" r="2.5" stroke="currentColor" stroke-width="1.7" />
              </svg>
              <input
                v-model="searchQuery"
                type="search"
                :placeholder="t('hero.searchPlaceholder')"
                class="w-full rounded-xl border border-white/30 bg-white/20 py-3 pl-10 pr-4 text-white placeholder-white/70 focus:outline-none focus:ring-2 focus:ring-white/50"
                @input="selectedItem = null; searchOpen = true; searchError = ''"
                @focus="searchOpen = true"
              >
              <div v-if="searchOpen" class="absolute left-0 right-0 top-full z-50 mt-2 max-h-72 overflow-y-auto rounded-xl border border-gray-100 bg-white p-2 text-left text-gray-900 shadow-2xl">
                <p v-if="!searchQuery.trim()" class="p-4 text-center text-sm italic text-gray-400">
                  Type to search destinations, hotels, tours, or safaris...
                </p>
                <template v-else-if="filteredItems.length">
                  <button
                    v-for="item in filteredItems"
                    :key="item.id"
                    type="button"
                    class="flex w-full items-center gap-3 rounded-lg px-4 py-3 text-left transition-colors hover:bg-gray-50"
                    @click="selectSearchItem(item)"
                  >
                    <span
                      class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl"
                      :class="item.type === 'destination' ? 'bg-emerald-50 text-emerald-600' : item.type === 'hotel' ? 'bg-amber-50 text-amber-600' : 'bg-sky-50 text-sky-600'"
                      aria-hidden="true"
                    >{{ item.type === 'destination' ? '⌖' : item.type === 'hotel' ? '⌂' : '◇' }}</span>
                    <span class="min-w-0 flex-1">
                      <span class="block truncate text-sm font-semibold text-gray-900">{{ item.name }}</span>
                      <span class="block truncate text-xs text-gray-400">{{ item.subtitle }}</span>
                    </span>
                    <span class="rounded-full border px-2.5 py-1 text-[10px] font-bold uppercase tracking-widest"
                      :class="item.type === 'destination' ? 'border-emerald-200/50 bg-emerald-50/50 text-emerald-700' : item.type === 'hotel' ? 'border-amber-200/50 bg-amber-50/50 text-amber-700' : 'border-sky-200/50 bg-sky-50/50 text-sky-700'"
                    >{{ item.type }}</span>
                  </button>
                </template>
                <div v-else class="p-5 text-center text-sm text-gray-500">
                  <p class="mb-1 font-medium text-gray-700">{{ t('hero.noMatchTitle') }}</p>
                  <p class="text-xs text-gray-400">{{ t('hero.noMatchSubtitle') }}</p>
                </div>
              </div>
            </div>
            <label class="relative block md:col-span-3">
              <span class="sr-only">{{ bestTimeToVisit ? `Best time: ${bestTimeToVisit}` : 'Select Date' }}</span>
              <svg class="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-white/60" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <rect x="3" y="5" width="18" height="16" rx="2" stroke="currentColor" stroke-width="1.7" />
                <path d="M7 3v4M17 3v4M3 10h18" stroke="currentColor" stroke-width="1.7" />
              </svg>
              <input
                v-model="searchParams.date"
                type="text"
                :min="new Date().toISOString().slice(0, 10)"
                :placeholder="bestTimeToVisit ? `Best time: ${bestTimeToVisit}` : 'Select Date'"
                class="w-full rounded-xl border border-white/30 bg-white/20 py-3 pl-10 pr-3 text-white placeholder-white/70 focus:outline-none focus:ring-2 focus:ring-white/50"
                @focus="showDatePicker"
                @blur="hideDatePicker"
              >
            </label>
            <label class="relative md:col-span-2">
              <span class="sr-only">{{ t('hero.guests') }}</span>
              <svg class="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-white/60" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <circle cx="9" cy="8" r="3" stroke="currentColor" stroke-width="1.7" />
                <path d="M3 20a6 6 0 0 1 12 0M16 5.5a3 3 0 0 1 0 5.8M18 14a5 5 0 0 1 3 4.5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
              </svg>
              <input
                v-model.number="searchParams.guests"
                type="number"
                min="1"
                max="20"
                :placeholder="t('hero.guests')"
                class="w-full rounded-xl border border-white/30 bg-white/20 py-3 pl-10 pr-2 text-white placeholder-white/70 focus:outline-none focus:ring-2 focus:ring-white/50"
              >
            </label>
            <button type="submit" class="rounded-xl bg-primary-600 px-5 py-3 font-semibold text-white transition-colors hover:bg-primary-700 md:col-span-2">
              {{ t('hero.search') }}
            </button>
          </div>
          <p v-if="searchError" role="alert" class="mt-3 text-sm text-white">{{ searchError }}</p>
        </form>

        <div class="mt-8 flex justify-center gap-2">
          <button
            v-for="(slide, index) in heroSlides"
            :key="slide.title"
            type="button"
            :aria-label="slide.title"
            class="h-2 rounded-full transition-all"
            :class="currentSlide === index ? 'w-8 bg-white' : 'w-2 bg-white/50'"
            @click="currentSlide = index"
          />
        </div>
      </div>
      <div class="absolute bottom-8 right-10 hidden md:block" aria-hidden="true">
        <div class="flex h-16 w-10 justify-center rounded-full border-2 border-white/30">
          <span class="mt-2 h-3 w-1 rounded-full bg-white" />
        </div>
      </div>
    </section>

    <section class="relative z-20 -mt-16 px-4">
      <div class="mx-auto grid max-w-7xl grid-cols-2 gap-6 rounded-3xl bg-white p-6 shadow-2xl md:grid-cols-3 md:p-8 lg:grid-cols-6">
        <div v-for="stat in stats" :key="stat.label" class="text-center">
          <div class="mb-3 inline-flex rounded-2xl bg-gradient-to-r p-3" :class="stat.color">
              <svg class="h-6 w-6 text-white" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <template v-if="stat.icon === 'users'">
                  <circle cx="9" cy="8" r="3" stroke="currentColor" stroke-width="1.7" />
                  <path d="M3 20a6 6 0 0 1 12 0m1-12a3 3 0 1 0 0 6m2 1a5 5 0 0 1 3 5" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
                </template>
                <path v-else-if="stat.icon === 'map'" d="m3 6 6-2 6 2 6-2v14l-6 2-6-2-6 2V6Zm6-2v14m6-12v14" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
                <path v-else-if="stat.icon === 'star'" d="m12 2.5 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9L12 2.5Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
                <template v-else-if="stat.icon === 'award'">
                  <circle cx="12" cy="8" r="5" stroke="currentColor" stroke-width="1.7" />
                  <path d="m8.5 12-1 9 4.5-2.5 4.5 2.5-1-9" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
                </template>
                <template v-else-if="stat.icon === 'globe'">
                  <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="1.7" />
                  <path d="M3 12h18M12 3a15 15 0 0 1 0 18M12 3a15 15 0 0 0 0 18" stroke="currentColor" stroke-width="1.5" />
                </template>
                <path v-else d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
              </svg>
          </div>
          <div class="text-2xl font-bold text-gray-900">{{ stat.value }}</div>
          <div class="mt-1 text-sm text-gray-600">{{ stat.label }}</div>
        </div>
      </div>
    </section>

    <section class="bg-white py-20">
      <div class="container mx-auto grid gap-10 px-4 lg:grid-cols-[1fr_420px] lg:items-center">
        <div>
          <span class="inline-flex items-center gap-2 rounded-full bg-primary-50 px-4 py-2 text-sm font-bold uppercase tracking-wider text-primary-700">
            <span aria-hidden="true">✓</span> Group trips made easier
          </span>
          <h2 class="mt-6 font-serif text-4xl font-bold leading-tight text-gray-900 md:text-5xl">
            Travel together, pay together, without chasing anyone.
          </h2>
          <p class="mt-5 max-w-2xl text-lg leading-8 text-gray-600">
            Nyle Travel now supports group trips with secure installment payments. Open any tour, safari, destination,
            or hotel, choose solo or group, then let the cart build the right payment flow. For groups, every member is
            assigned the same contribution amount before the trip fund is shared.
          </p>
          <div class="mt-7 grid gap-3 sm:grid-cols-4">
            <div v-for="(step, index) in tripSteps" :key="step" class="rounded-xl border border-gray-100 bg-gray-50 p-3">
              <div class="flex items-center gap-2 text-sm font-bold text-gray-900">
                <span class="flex h-7 w-7 items-center justify-center rounded-full bg-primary-50 text-xs text-primary-700">{{ index + 1 }}</span>
                <span aria-hidden="true" class="text-primary-600">✓</span>
              </div>
              <p class="mt-2 text-xs font-semibold text-gray-600">{{ step }}</p>
            </div>
          </div>
          <div class="mt-8 flex flex-col gap-3 sm:flex-row">
            <NuxtLink to="/travel-fund" class="rounded-xl bg-primary-600 px-6 py-3 text-center font-semibold text-white hover:bg-primary-700">See how it works</NuxtLink>
            <NuxtLink to="/tours" class="rounded-xl border border-primary-600 px-6 py-3 text-center font-semibold text-primary-700 hover:bg-primary-50">Plan a group trip</NuxtLink>
          </div>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-gray-50 p-5 shadow-sm">
          <div class="rounded-xl bg-white p-5 shadow-sm">
            <div class="flex items-center justify-between border-b border-gray-100 pb-4">
              <div>
                <p class="text-xs font-bold uppercase tracking-widest text-gray-500">Sample group pool</p>
                <h3 class="mt-1 font-serif text-2xl font-bold text-gray-900">Naivasha weekend escape</h3>
              </div>
              <span class="rounded-full bg-green-50 px-3 py-1 text-xs font-bold text-green-700">Collecting</span>
            </div>
            <div class="mt-5 grid gap-3">
              <div v-for="benefit in tripBenefits" :key="benefit.title" class="flex gap-3 rounded-xl border border-gray-100 bg-white p-4">
                <span class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-primary-50 text-primary-600" aria-hidden="true">✓</span>
                <div>
                  <p class="font-bold text-gray-900">{{ benefit.title }}</p>
                  <p class="mt-1 text-sm leading-6 text-gray-600">{{ benefit.text }}</p>
                </div>
              </div>
            </div>
            <div class="mt-5 rounded-xl bg-primary-900 p-4 text-white">
              <div class="flex justify-between text-sm text-white/70"><span>8 members</span><span>KES 12,500 each</span></div>
              <div class="mt-3 h-2 rounded-full bg-white/20"><div class="h-2 w-2/3 rounded-full bg-primary-400" /></div>
              <div class="mt-3 flex justify-between text-sm font-bold"><span>KES 75,000 collected</span><span>KES 100,000 goal</span></div>
            </div>
            <p class="mt-4 text-center text-xs font-semibold uppercase tracking-widest text-gray-500">
              Same amount per member, one shared payment trail
            </p>
          </div>
        </div>
      </div>
    </section>

    <section class="bg-gradient-to-b from-white to-gray-50 py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-600">Why Choose Nyle</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            Experience <span class="text-primary-600">Luxury</span> Redefined
          </h2>
          <p class="text-lg text-gray-600">
            We curate extraordinary experiences that combine luxury, authenticity, and sustainability.
          </p>
        </div>
        <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          <article v-for="feature in whyChooseUs" :key="feature.title" class="rounded-2xl bg-white p-8 shadow-lg transition hover:-translate-y-2 hover:shadow-2xl">
            <span class="mb-6 inline-flex rounded-xl bg-gradient-to-r p-4 shadow-lg" :class="feature.color" aria-hidden="true">
              <svg class="h-6 w-6 text-white" viewBox="0 0 24 24" fill="none"><path d="M12 3 4 6v5c0 5 3.5 8.5 8 10 4.5-1.5 8-5 8-10V6l-8-3Z" stroke="currentColor" stroke-width="1.7" /><path d="m9 12 2 2 4-4" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" /></svg>
            </span>
            <h3 class="mb-3 text-xl font-semibold uppercase tracking-tight text-gray-900">{{ feature.title }}</h3>
            <p class="font-medium leading-relaxed text-gray-600">{{ feature.description }}</p>
          </article>
        </div>
      </div>
    </section>

    <section class="py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-600">Curated Experiences</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            Featured <span class="text-primary-600">Safaris</span>
          </h2>
          <p class="text-lg text-gray-600">
            Discover our most exclusive safari experiences, meticulously crafted for discerning travelers.
          </p>
        </div>
        <CatalogCards :items="tourList" type="safaris" />
      </div>
    </section>

    <section class="relative flex min-h-[80vh] items-center justify-center overflow-hidden bg-black text-center text-white">
      <img v-if="showThumbnail" src="https://picsum.photos/seed/33oywj/800/600" alt="Video Thumbnail" class="absolute inset-0 h-full w-full object-cover opacity-80">
      <video v-else ref="video" class="absolute inset-0 h-full w-full object-cover" loop :muted="isMuted" playsinline @play="isPlaying = true" @pause="isPlaying = false">
        <source :src="videoUrl" type="video/mp4">
      </video>
      <div class="absolute inset-0 bg-gradient-to-r from-black/70 via-black/50 to-black/70" />
      <div class="relative mx-auto max-w-4xl px-4 py-20">
        <span class="mb-6 inline-block rounded-full border border-white/30 px-4 py-2 text-sm backdrop-blur-sm">Experience the Magic</span>
        <h2 class="mb-6 font-serif text-5xl font-bold drop-shadow-lg md:text-7xl">
          Discover Your <span class="text-primary-400">African</span> Dream
        </h2>
        <p class="mx-auto mb-10 max-w-2xl text-xl text-gray-300 drop-shadow-md">
          Watch our story and see why discerning travelers choose Nyle for unforgettable African adventures.
        </p>
        <div class="flex items-center justify-center gap-4">
          <button type="button" class="flex h-20 w-20 items-center justify-center rounded-full bg-primary-600 text-white transition hover:bg-primary-700" :aria-label="isPlaying ? 'Pause' : 'Play'" @click="toggleVideo">
            <svg v-if="!isPlaying" class="ml-1 h-8 w-8" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M7 4.5v15l12-7.5-12-7.5Z" /></svg>
            <svg v-else class="h-8 w-8" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M6 5h4v14H6zM14 5h4v14h-4z" /></svg>
          </button>
          <button type="button" class="flex h-12 w-12 items-center justify-center rounded-full bg-white/20 text-white backdrop-blur-sm transition hover:bg-white/30" :aria-label="isMuted ? 'Unmute' : 'Mute'" @click="toggleMute">
            <svg v-if="isMuted" class="h-5 w-5" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5ZM16 9l5 6m0-6-5 6" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" /></svg>
            <svg v-else class="h-5 w-5" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M11 5 6 9H3v6h3l5 4V5ZM15.5 8.5a5 5 0 0 1 0 7m3-10a9 9 0 0 1 0 13" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" /></svg>
          </button>
        </div>
        <div class="mx-auto flex max-w-lg justify-around">
          <div><div class="text-3xl font-bold text-primary-400">10K+</div><div class="text-sm text-gray-300">Happy Travelers</div></div>
          <div><div class="text-3xl font-bold text-primary-400">150+</div><div class="text-sm text-gray-300">Destinations</div></div>
          <div><div class="text-3xl font-bold text-primary-400">4.9</div><div class="text-sm text-gray-300">Rating</div></div>
        </div>
      </div>
      <button type="button" class="absolute left-1/2 top-1/2 flex h-20 w-20 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full bg-primary-600 text-white transition hover:bg-primary-700" aria-label="Play">
        <svg class="ml-1 h-8 w-8" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M7 4.5v15l12-7.5-12-7.5Z" /></svg>
      </button>
    </section>

    <section class="bg-gray-50 py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-600">Explore</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            Breathtaking <span class="text-primary-600">Destinations</span>
          </h2>
          <p class="text-lg text-gray-600">
            From the savannahs of Maasai Mara to the pristine beaches of Diani.
          </p>
        </div>
        <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          <NuxtLink
            v-for="destination in destinationList"
            :key="destination.id || destination.slug"
            :to="`/destinations#${destination.slug}`"
            class="group relative h-80 overflow-hidden rounded-3xl"
          >
            <img :src="destination.image || destination.featured_image || 'https://picsum.photos/seed/dest1/800/600'" :alt="destination.name" class="absolute inset-0 h-full w-full object-cover transition-transform duration-700 group-hover:scale-110">
            <div class="absolute inset-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent" />
            <div class="absolute bottom-0 left-0 right-0 p-6 text-white">
              <div class="mb-2 text-sm">{{ destination.country || 'Kenya' }}</div>
              <h3 class="mb-2 font-serif text-2xl font-bold">{{ destination.name }}</h3>
              <p class="mb-4 line-clamp-2 text-sm text-gray-200">{{ destination.description || destination.short_description }}</p>
              <div class="flex items-center gap-4 text-sm">
                <span>{{ destination.tours || 0 }} Tours</span><span>•</span><span>{{ destination.hotels || 0 }} Hotels</span><span>•</span><span>★ {{ destination.rating || 4.9 }}</span>
              </div>
            </div>
            <span class="absolute left-6 top-6 rounded-full bg-white/90 px-3 py-1 text-sm font-semibold text-gray-900">★ {{ destination.rating || 4.9 }}</span>
          </NuxtLink>
        </div>
        <div class="mt-12 text-center">
          <NuxtLink to="/destinations" class="inline-flex rounded-xl border border-primary-600 px-7 py-4 font-semibold text-primary-700 transition hover:bg-primary-50">Explore All Destinations</NuxtLink>
        </div>
      </div>
    </section>

    <section class="py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-600">Accommodations</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            <span class="text-primary-600">Luxury</span> Stays
          </h2>
          <p class="text-lg text-gray-600">
            Hand-picked luxury lodges and camps that redefine comfort in the wild.
          </p>
        </div>
        <CatalogCards :items="hotelList" type="hotels" />
      </div>
    </section>

    <section class="bg-gradient-to-b from-gray-50 to-white py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-12 max-w-3xl text-center">
          <span class="mb-4 inline-flex rounded-2xl bg-primary-100 p-3 text-primary-600" aria-hidden="true">%</span>
          <h2 class="mb-4 font-serif text-4xl font-bold md:text-5xl">
            Exclusive <span class="text-primary-600">Offers</span>
          </h2>
          <p class="text-lg text-gray-600">
            Limited-time deals on luxury experiences. Book now to secure your savings.
          </p>
        </div>
        <div class="grid gap-8 md:grid-cols-2 lg:grid-cols-3">
          <article v-for="offer in offers" :key="offer.code" class="overflow-hidden rounded-3xl bg-white shadow-xl">
            <div class="relative h-48">
              <img :src="offer.image" :alt="offer.title" class="h-full w-full object-cover">
              <span class="absolute right-4 top-4 rounded-full bg-primary-600 px-4 py-2 text-2xl font-bold text-white">{{ offer.discount }}% OFF</span>
              <span class="absolute bottom-4 left-4 rounded-full bg-white/90 px-3 py-1 text-xs font-semibold text-gray-900">{{ offer.type }}</span>
            </div>
            <div class="p-6">
              <h3 class="mb-2 text-xl font-semibold">{{ offer.title }}</h3>
              <p class="mb-4 text-sm text-gray-600">{{ offer.description }}</p>
              <div class="mb-4 rounded-xl bg-gray-50 p-4">
                <div class="mb-2 text-sm text-gray-500">Offer ends in:</div>
                <span v-if="new Date(offer.validUntil).getTime() < Date.now()" class="text-red-500">Expired</span>
                <span v-else class="text-primary-600">{{ offer.validUntil }}</span>
              </div>
              <div class="mb-4 flex items-center justify-between rounded-xl bg-primary-50 p-3">
                <span class="font-mono font-bold text-primary-700">{{ offer.code }}</span>
                <button type="button" class="text-sm font-medium text-primary-600 hover:text-primary-700" @click="copyCode(offer.code)">
                  {{ copiedCode === offer.code ? 'Copied!' : 'Copy Code' }}
                </button>
              </div>
              <NuxtLink :to="`/offers/${offer.id}`" class="inline-flex items-center font-medium text-primary-600">View Offer <span class="ml-2">›</span></NuxtLink>
            </div>
          </article>
        </div>
        <div class="mt-12 text-center">
          <NuxtLink to="/offers" class="inline-flex rounded-xl border border-primary-600 px-7 py-4 font-semibold text-primary-700 transition hover:bg-primary-50">View All Offers</NuxtLink>
        </div>
      </div>
    </section>

    <section class="relative overflow-hidden bg-gradient-to-b from-white via-primary-50/60 to-white py-20">
      <div class="container mx-auto grid items-center gap-10 px-4 lg:grid-cols-2">
        <div class="relative min-h-[360px] overflow-hidden rounded-[2rem] shadow-2xl lg:min-h-[500px]">
          <img src="https://images.unsplash.com/photo-1516426122078-c23e76319801?auto=format&fit=crop&w=1400&q=85" alt="Luxury safari vehicle crossing golden African plains" class="absolute inset-0 h-full w-full object-cover">
          <div class="absolute inset-0 bg-gradient-to-t from-primary-950/90 via-secondary-900/35 to-transparent" />
          <div class="absolute bottom-0 p-8 text-white">
            <p class="mb-3 text-xs font-semibold uppercase tracking-[0.28em] text-primary-200">Bespoke Travel Desk</p>
            <h3 class="max-w-md font-serif text-3xl font-bold leading-tight md:text-4xl">
              When the trip in your head is better than anything on the menu.
            </h3>
          </div>
        </div>
        <div>
          <span class="text-sm font-semibold uppercase tracking-[0.28em] text-primary-700">Do Not See It Listed?</span>
          <h2 class="mt-4 max-w-2xl font-serif text-4xl font-bold leading-tight text-gray-950 md:text-5xl">
            Ask for the place. We will design the journey around you.
          </h2>
          <p class="mt-5 max-w-2xl text-lg leading-8 text-gray-700">
            Some dream trips do not fit neatly into a package. Share where you want to go, how you want it to feel, and who is coming. Nyle will shape the route, stays, pace, and signature moments into a private proposal.
          </p>
          <div class="mt-9 flex flex-col gap-3 sm:flex-row">
            <NuxtLink to="/custom-journey" class="rounded-xl bg-primary-600 px-6 py-4 text-center font-semibold text-white hover:bg-primary-700">Design My Private Journey</NuxtLink>
            <NuxtLink to="/contact" class="rounded-xl border border-gray-300 px-6 py-4 text-center font-medium text-gray-800 hover:border-primary-500 hover:text-primary-700">Speak to a Consultant</NuxtLink>
          </div>
        </div>
      </div>
    </section>

    <section class="bg-gray-900 py-24 text-white">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-400">Guest Experiences</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            What Our <span class="text-primary-400">Guests Say</span>
          </h2>
          <p class="text-lg text-gray-300">
            Real stories from travelers who experienced the Nyle difference.
          </p>
        </div>
        <div class="grid gap-6 md:grid-cols-3">
          <article v-for="testimonial in testimonials" :key="testimonial.name" class="rounded-3xl border border-white/20 bg-white/10 p-8 backdrop-blur-md">
            <div class="mb-4 text-xl text-yellow-400">★★★★★</div>
            <p class="mb-6 line-clamp-4 text-gray-300">"{{ testimonial.text }}"</p>
            <h3 class="font-semibold text-white">{{ testimonial.name }}</h3>
            <p class="text-sm text-gray-400">{{ testimonial.location }}</p>
            <p class="mt-1 text-xs text-gray-500">{{ testimonial.tour }}</p>
            <p class="mt-4 text-xs text-gray-500">{{ testimonial.date }}</p>
          </article>
        </div>
      </div>
    </section>

    <section class="py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl text-center">
          <span class="text-sm font-semibold uppercase tracking-wider text-primary-600">Journal</span>
          <h2 class="mb-6 mt-4 font-serif text-4xl font-bold md:text-5xl">
            From Our <span class="text-primary-600">Blog</span>
          </h2>
          <p class="text-lg text-gray-600">Stories, guides, and insights from the world of luxury travel.</p>
        </div>
        <div class="grid gap-8 md:grid-cols-2">
          <NuxtLink v-for="post in blogPosts" :key="post.slug" :to="`/blog/${post.slug}`" class="group overflow-hidden rounded-3xl bg-white shadow-lg transition hover:shadow-2xl">
            <div class="grid md:grid-cols-5">
              <div class="relative h-48 overflow-hidden md:col-span-2 md:h-full">
                <img :src="post.image" :alt="post.title" class="absolute inset-0 h-full w-full object-cover transition-transform duration-700 group-hover:scale-110">
                <span class="absolute left-4 top-4 rounded-full bg-primary-600 px-3 py-1 text-xs font-semibold text-white">{{ post.category }}</span>
              </div>
              <div class="p-6 md:col-span-3">
                <div class="mb-3 flex flex-wrap gap-4 text-sm text-gray-500"><span>{{ post.date }}</span><span>{{ post.author }}</span></div>
                <h3 class="mb-3 line-clamp-2 text-xl font-semibold group-hover:text-primary-600">{{ post.title }}</h3>
                <p class="mb-4 line-clamp-2 text-gray-600">{{ post.excerpt }}</p>
                <span class="inline-flex items-center font-medium text-primary-600">Continue the Journey <span class="ml-2">›</span></span>
              </div>
            </div>
          </NuxtLink>
        </div>
        <div class="mt-12 text-center">
          <NuxtLink to="/blog" class="inline-flex rounded-xl border border-primary-600 px-7 py-4 font-semibold text-primary-700 transition hover:bg-primary-50">View All Articles</NuxtLink>
        </div>
      </div>
    </section>

    <section class="bg-gray-50 py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-12 max-w-3xl text-center">
          <div class="mb-4 inline-flex items-center justify-center gap-2 text-primary-600">
            <span aria-hidden="true">◎</span><span class="text-sm font-semibold uppercase tracking-wider">@nyle_travel</span>
          </div>
          <h2 class="mb-4 font-serif text-4xl font-bold md:text-5xl">Follow Us on <span class="text-primary-600">Instagram</span></h2>
          <p class="text-lg text-gray-600">Get inspired by our daily adventures and tag us in your photos for a chance to be featured.</p>
        </div>
        <div class="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-6">
          <a v-for="(image, index) in instagramImages" :key="image" href="https://instagram.com/nyle_travel" target="_blank" rel="noopener noreferrer" class="group relative aspect-square overflow-hidden rounded-2xl">
            <img :src="image" :alt="[
              'Sunset views in Maasai Mara',
              'Luxury tented camp under the stars',
              'Pristine beaches of Diani',
              'Summit day on Kilimanjaro',
              'Elephant family in Amboseli',
              'Rare leopard sighting in Samburu',
            ][index]" class="h-full w-full object-cover transition-transform duration-700 group-hover:scale-110">
            <span class="absolute inset-0 flex items-end justify-center bg-gradient-to-t from-black/80 via-black/40 to-transparent p-4 text-sm text-white opacity-0 transition-opacity group-hover:opacity-100">
              {{ ['Sunset views in Maasai Mara 🦁🌅', 'Luxury tented camp under the stars ✨', 'Pristine beaches of Diani 🏖️', 'Summit day on Kilimanjaro 🏔️', 'Elephant family in Amboseli 🐘', 'Rare leopard sighting in Samburu 🐆'][index] }}
            </span>
          </a>
        </div>
        <div class="mt-12 text-center">
          <a href="https://instagram.com/nyle_travel" target="_blank" rel="noopener noreferrer" class="inline-flex rounded-xl border border-primary-600 px-7 py-4 font-semibold text-primary-700 transition hover:bg-primary-50">Follow @nyle_travel</a>
        </div>
      </div>
    </section>

    <section class="border-t border-gray-100 bg-white py-16">
      <div class="container mx-auto px-4">
        <h3 class="mb-10 text-center text-sm font-semibold uppercase tracking-wider text-gray-500">Trusted by Leading Brands</h3>
        <div class="flex flex-wrap items-center justify-center gap-x-12 gap-y-8">
          <div v-for="partner in partners" :key="partner.name" class="flex h-20 w-40 items-center justify-center">
            <img :src="partner.logo" :alt="partner.name" class="h-10 w-auto object-contain">
          </div>
        </div>
      </div>
    </section>

    <section class="relative overflow-hidden py-24">
      <img src="https://picsum.photos/seed/sezh9d/800/600" alt="Explore Abroad Background" class="absolute inset-0 h-full w-full object-cover">
      <div class="absolute inset-0 bg-gradient-to-r from-gray-900/95 to-gray-900/80" />
      <div class="relative mx-auto max-w-4xl px-4 text-center">
        <span class="mb-8 inline-flex rounded-2xl border border-primary-500/30 bg-primary-600/20 p-4 text-3xl text-primary-400" aria-hidden="true">◎</span>
        <h2 class="mb-6 font-serif text-4xl font-bold leading-tight text-white md:text-6xl">
          Want to explore <span class="text-primary-400">abroad?</span>
        </h2>
        <p class="mx-auto mb-10 max-w-2xl text-xl leading-relaxed text-gray-300">
          Step beyond the ordinary. Let us craft a bespoke international journey tailored perfectly to your tastes, with the same signature luxury and attention to detail you expect from Nyle.
        </p>
        <div class="flex flex-col items-center justify-center gap-4 sm:flex-row">
          <NuxtLink to="/contact" class="rounded-xl bg-primary-600 px-8 py-4 font-semibold text-white transition hover:bg-primary-700">Speak to an Advisor</NuxtLink>
          <NuxtLink to="/destinations" class="rounded-xl border border-white/30 px-8 py-4 font-semibold text-white transition hover:bg-white/10">View Destinations</NuxtLink>
        </div>
      </div>
    </section>
  </main>
</template>
