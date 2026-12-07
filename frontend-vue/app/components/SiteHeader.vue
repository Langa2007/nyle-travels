<script setup>
const menuOpen = ref(false)
const activeMenu = ref('')
const isScrolled = ref(false)
const route = useRoute()
const { cart, wishlist, initialize } = useTravelState()
const { locale, t } = useTranslations()
const { user, signOut } = useAuth()
const languageOptions = ['en', 'de', 'fr', 'hi', 'it', 'zh']

const navLinks = computed(() => [
  { href: '/', label: t('nav.home') },
  {
    href: '/hotels',
    label: t('nav.hotels'),
    megaMenu: [
      {
        title: t('nav.byCategory'),
        links: [
          { href: '/hotels?type=luxury', label: t('nav.luxuryResorts') },
          { href: '/hotels?type=boutique', label: t('nav.boutiqueHotels') },
          { href: '/hotels?type=beach', label: t('nav.beachResorts') },
          { href: '/hotels?type=safari', label: t('nav.safariLodges') },
          { href: '/hotels?type=wellness', label: t('nav.wellnessRetreats') },
        ],
      },
      {
        title: t('nav.byRating'),
        links: [
          { href: '/hotels?rating=5', label: t('nav.fiveStar') },
          { href: '/hotels?rating=4', label: t('nav.fourStarUp') },
          { href: '/hotels?rating=3', label: t('nav.threeStarUp') },
        ],
      },
      {
        title: t('nav.amenities'),
        links: [
          { href: '/hotels?amenity=spa', label: t('nav.spaWellness') },
          { href: '/hotels?amenity=pool', label: t('nav.infinityPools') },
          { href: '/hotels?amenity=fine-dining', label: t('nav.fineDining') },
          { href: '/hotels?amenity=game-drives', label: t('nav.gameDrives') },
          { href: '/hotels?amenity=beach-access', label: t('nav.beachAccess') },
        ],
      },
      {
        title: t('nav.popularDestinations'),
        links: [
          { href: '/hotels?destination=Maasai%20Mara', label: 'Maasai Mara' },
          { href: '/hotels?destination=Diani%20Beach', label: 'Diani Beach' },
          { href: '/hotels?destination=Nairobi', label: 'Nairobi' },
          { href: '/hotels?destination=Watamu', label: 'Watamu' },
          { href: '/hotels?destination=Naivasha', label: 'Naivasha' },
        ],
      },
    ],
  },
  {
    href: '/tours',
    label: t('nav.tours'),
    megaMenu: [
      {
        title: t('nav.byStyle'),
        links: [
          { href: '/tours?difficulty=easy', label: t('nav.familyExpeditions') },
          { href: '/tours?difficulty=moderate', label: t('nav.culturalDiscoveries') },
          { href: '/tours?difficulty=challenging', label: t('nav.wildernessTreks') },
          { href: '/tours?difficulty=difficult', label: t('nav.extremeAdventures') },
        ],
      },
      {
        title: t('nav.byDuration'),
        links: [
          { href: '/tours?minDuration=1&maxDuration=5', label: t('nav.quickEscapes') },
          { href: '/tours?minDuration=6&maxDuration=10', label: t('nav.standardVoyages') },
          { href: '/tours?minDuration=11', label: t('nav.grandExpeditions') },
        ],
      },
      {
        title: t('nav.specialty'),
        links: [
          { href: '/tours?isFeatured=true', label: t('nav.signatureSeries') },
          { href: '/tours?sort=views_count', label: t('nav.trendingJourneys') },
          { href: '/tours?sort=base_price&order=ASC', label: t('nav.valueCollections') },
        ],
      },
      {
        title: t('nav.topRegions'),
        links: [
          { href: '/tours?destination=maasai-mara', label: 'The Mara' },
          { href: '/tours?destination=diani-beach', label: 'Coastal Luxury' },
          { href: '/tours?destination=amboseli', label: 'Kilimanjaro Views' },
        ],
      },
    ],
  },
  { href: '/safaris', label: t('nav.safaris') },
  { href: '/destinations', label: t('nav.destinations') },
  { href: '/about', label: t('nav.about') },
  { href: '/contact', label: t('nav.contact') },
])

const cartCount = computed(() =>
  cart.value.reduce((total, item) => total + Number(item.quantity || 1), 0),
)

function updateScrollState() {
  isScrolled.value = window.scrollY > 50
}

function closeMenu() {
  menuOpen.value = false
  activeMenu.value = ''
}

onMounted(() => {
  initialize()
  updateScrollState()
  window.addEventListener('scroll', updateScrollState, { passive: true })
})

onBeforeUnmount(() => window.removeEventListener('scroll', updateScrollState))
watch(() => route.fullPath, closeMenu)
</script>

<template>
  <header
    class="fixed inset-x-0 top-0 z-50 px-4 transition-all duration-500"
    :class="isScrolled ? 'pt-4' : 'pt-0'"
    @mouseleave="activeMenu = ''"
  >
    <div
      class="mx-auto flex items-center justify-between transition-all duration-500"
      :class="isScrolled
        ? 'max-w-5xl rounded-[2rem] border border-white/20 bg-white/90 px-6 py-3 shadow-xl backdrop-blur-xl md:px-8'
        : 'max-w-full bg-transparent px-4 py-5 md:px-8 md:py-6'"
    >
      <NuxtLink to="/" class="relative z-10 flex items-center gap-3" @click="closeMenu">
        <span class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-secondary-600 p-0.5">
          <span class="flex h-full w-full items-center justify-center rounded-[10px] bg-white">
            <img src="/images/logo.svg" alt="Nyle Travel" class="h-7 w-7 object-contain">
          </span>
        </span>
        <span class="flex flex-col">
          <span
            class="font-serif text-xl font-bold leading-none tracking-tight"
            :class="isScrolled ? 'text-gray-900' : 'text-white'"
          >
            Nyle<span class="text-primary-500">Travel</span>
          </span>
          <span
            class="mt-1 text-[10px] font-medium uppercase tracking-[0.3em]"
            :class="isScrolled ? 'text-gray-500' : 'text-white/70'"
          >&amp; Tours</span>
        </span>
      </NuxtLink>

      <nav class="relative hidden items-center gap-1 lg:flex">
        <div
          v-for="link in navLinks"
          :key="link.href"
          class="relative px-3 py-2 xl:px-4"
          @mouseenter="activeMenu = link.megaMenu ? link.label : ''"
        >
          <NuxtLink
            :to="link.href"
            class="relative z-10 flex items-center gap-1 text-sm font-semibold transition-colors"
            :class="activeMenu === link.label || route.path === link.href
              ? 'text-primary-500'
              : isScrolled ? 'text-gray-700' : 'text-white/90'"
          >
            {{ link.label }}
            <svg v-if="link.megaMenu" class="h-3 w-3" viewBox="0 0 16 16" fill="none" aria-hidden="true">
              <path d="m3 6 5 5 5-5" stroke="currentColor" stroke-width="1.5" />
            </svg>
          </NuxtLink>

          <div
            v-if="link.megaMenu && activeMenu === link.label"
            class="absolute left-1/2 top-full mt-4 w-[min(1000px,90vw)] -translate-x-1/2 rounded-[2rem] border border-white/20 bg-white/95 p-8 shadow-2xl backdrop-blur-2xl"
          >
            <div class="grid grid-cols-4 gap-8">
              <div v-for="column in link.megaMenu" :key="column.title">
                <h3 class="mb-4 text-[10px] font-bold uppercase tracking-[0.2em] text-gray-400">
                  {{ column.title }}
                </h3>
                <ul class="space-y-3">
                  <li v-for="item in column.links" :key="item.href">
                    <NuxtLink
                      :to="item.href"
                      class="text-sm font-medium text-gray-700 transition-colors hover:text-primary-600"
                    >{{ item.label }}</NuxtLink>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </nav>

      <div class="hidden items-center gap-3 lg:flex">
        <label class="sr-only" for="site-language">Language</label>
        <select
          id="site-language"
          v-model="locale"
          class="border-0 bg-transparent py-2 text-xs font-semibold focus:ring-0"
          :class="isScrolled ? 'text-gray-700' : 'text-white'"
        >
          <option v-for="code in languageOptions" :key="code" :value="code" class="text-gray-900">
            {{ code.toUpperCase() }}
          </option>
        </select>

        <div
          class="flex items-center rounded-full p-1"
          :class="isScrolled ? 'bg-gray-100' : 'bg-white/10 backdrop-blur-sm'"
        >
          <NuxtLink
            to="/wishlist"
            class="relative rounded-full p-2.5 transition hover:bg-white/20"
            :class="isScrolled ? 'text-gray-700' : 'text-white'"
            :aria-label="t('nav.wishlist', 'Wishlist')"
          >
            <svg class="h-[18px] w-[18px]" viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
            </svg>
            <span v-if="wishlist.length" class="absolute right-1 top-1 flex h-4 w-4 items-center justify-center rounded-full border-2 border-white bg-red-500 text-[9px] font-bold text-white">
              {{ wishlist.length }}
            </span>
          </NuxtLink>
          <NuxtLink
            to="/cart"
            class="relative rounded-full p-2.5 transition hover:bg-white/20"
            :class="isScrolled ? 'text-gray-700' : 'text-white'"
            :aria-label="t('nav.cart', 'Cart')"
          >
            <svg class="h-[18px] w-[18px]" viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <path d="M5 8h14l1 13H4L5 8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" />
              <path d="M9 9V6a3 3 0 0 1 6 0v3" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
            </svg>
            <span v-if="cartCount" class="absolute right-1 top-1 flex h-4 w-4 items-center justify-center rounded-full border-2 border-white bg-primary-500 text-[9px] font-bold text-white">
              {{ cartCount }}
            </span>
          </NuxtLink>
        </div>

        <span class="h-8 w-px bg-gray-200/50" />

        <div v-if="user" class="relative group">
          <button
            type="button"
            class="flex h-10 w-10 items-center justify-center rounded-full bg-gradient-to-r from-primary-500 to-secondary-500 font-semibold text-white"
          >{{ (user.name || user.email || 'N').slice(0, 1).toUpperCase() }}</button>
          <div class="invisible absolute right-0 mt-2 w-48 rounded-xl bg-white py-2 opacity-0 shadow-2xl transition group-hover:visible group-hover:opacity-100">
            <NuxtLink to="/dashboard" class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">{{ t('nav.dashboard') }}</NuxtLink>
            <NuxtLink to="/dashboard/bookings" class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">{{ t('nav.myBookings') }}</NuxtLink>
            <NuxtLink to="/dashboard/profile" class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">{{ t('nav.profile') }}</NuxtLink>
            <hr class="my-2">
            <button type="button" class="block w-full px-4 py-2 text-left text-sm text-red-600 hover:bg-gray-100" @click="signOut">
              {{ t('nav.signOut') }}
            </button>
          </div>
        </div>
        <NuxtLink
          v-else
          to="/login"
          class="rounded-full px-6 py-2.5 text-sm font-semibold transition-colors"
          :class="isScrolled ? 'bg-primary-600 text-white hover:bg-primary-700' : 'border border-white/40 text-white hover:bg-white/10'"
        >{{ t('nav.signIn') }}</NuxtLink>
      </div>

      <button
        type="button"
        class="rounded-lg p-2 lg:hidden"
        :class="isScrolled ? 'text-gray-700' : 'text-white'"
        :aria-expanded="menuOpen"
        aria-label="Toggle navigation"
        @click="menuOpen = !menuOpen"
      >
        <svg v-if="!menuOpen" class="h-6 w-6" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M4 6h16M4 12h16M4 18h16" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
        <svg v-else class="h-6 w-6" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="m6 6 12 12M18 6 6 18" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <div v-if="menuOpen" class="fixed inset-0 z-0 bg-gray-950/40 backdrop-blur-xl lg:hidden">
      <div class="relative z-10 flex h-full flex-col overflow-y-auto bg-white/95 p-8 pt-24">
        <nav class="flex-1 space-y-4">
          <div v-for="link in navLinks" :key="link.href">
            <NuxtLink
              :to="link.href"
              class="block font-serif text-4xl font-bold tracking-tight text-gray-900"
              @click="closeMenu"
            >{{ link.label }}</NuxtLink>
            <div v-if="link.megaMenu" class="mt-4 flex flex-wrap gap-2">
              <NuxtLink
                v-for="item in link.megaMenu.flatMap((column) => column.links).slice(0, 4)"
                :key="item.href"
                :to="item.href"
                class="rounded-full border border-gray-200 px-4 py-2 text-xs font-bold uppercase tracking-widest text-gray-500"
                @click="closeMenu"
              >{{ item.label }}</NuxtLink>
            </div>
          </div>
        </nav>
        <div class="mt-8 flex items-center justify-between border-t border-gray-100 py-6">
          <div class="flex gap-4">
            <NuxtLink to="/wishlist" class="p-2" @click="closeMenu" :aria-label="t('nav.wishlist', 'Wishlist')">
              <svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" /></svg>
            </NuxtLink>
            <NuxtLink to="/cart" class="p-2" @click="closeMenu" :aria-label="t('nav.cart', 'Cart')">
              <svg class="h-6 w-6" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M5 8h14l1 13H4L5 8Z" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" /><path d="M9 9V6a3 3 0 0 1 6 0v3" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" /></svg>
            </NuxtLink>
          </div>
          <NuxtLink v-if="!user" to="/login" class="text-sm font-bold uppercase tracking-widest text-primary-500" @click="closeMenu">
            {{ t('nav.signIn') }}
          </NuxtLink>
          <NuxtLink v-else to="/dashboard" class="text-sm font-bold uppercase tracking-widest text-primary-500" @click="closeMenu">
            {{ t('nav.dashboard') }}
          </NuxtLink>
        </div>
        <NuxtLink to="/contact" class="rounded-2xl bg-primary-600 px-6 py-5 text-center text-sm font-bold uppercase tracking-[0.2em] text-white" @click="closeMenu">
          {{ t('nav.bookConsult') }}
        </NuxtLink>
      </div>
    </div>
  </header>
</template>
