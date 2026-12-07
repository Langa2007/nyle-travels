<script setup>
const api = useApi()
const { t } = useTranslations()
const email = ref('')
const loading = ref(false)
const subscribed = ref(false)
const message = ref('')

const companyLinks = [
  { label: 'footer.aboutUs', href: '/about' },
  { label: 'footer.careers', href: '/careers' },
  { label: 'footer.blog', href: '/blog' },
  { label: 'footer.press', href: '/press' },
  { label: 'footer.sustainability', href: '/sustainability' },
]
const supportLinks = [
  { label: 'footer.contactUs', href: '/contact' },
  { label: 'footer.reportIssue', href: '/report' },
  { label: 'footer.faqs', href: '/faqs' },
  { label: 'footer.bookingGuide', href: '/guide' },
  { label: 'Lipa Pole Pole', href: '/travel-fund', direct: true },
  { label: 'footer.travelInsurance', href: '/insurance' },
  { label: 'footer.terms', href: '/terms' },
  { label: 'footer.privacy', href: '/privacy' },
]
const destinationLinks = [
  { label: 'Maasai Mara', href: '/destinations#maasai-mara' },
  { label: 'Diani Beach', href: '/destinations#diani-beach' },
  { label: 'Amboseli', href: '/destinations#amboseli' },
  { label: 'Tsavo', href: '/destinations#tsavo-east' },
  { label: 'Lake Nakuru', href: '/destinations#lake-nakuru' },
  { label: 'Samburu', href: '/destinations#samburu' },
]
const tourLinks = [
  { label: 'footer.safariAdventures', href: '/tours?type=safari' },
  { label: 'footer.beachHolidays', href: '/tours?type=beach' },
  { label: 'footer.mountainClimbing', href: '/tours?type=mountain' },
  { label: 'footer.culturalTours', href: '/tours?type=cultural' },
  { label: 'footer.honeymoonPackages', href: '/tours?type=honeymoon' },
  { label: 'footer.familySafaris', href: '/tours?type=family' },
]
const socialLinks = [
  { name: 'Facebook', url: 'https://facebook.com/nyletravel', icon: 'f' },
  { name: 'Twitter', url: 'https://twitter.com/nyletravel', icon: '𝕏' },
  { name: 'Instagram', url: 'https://instagram.com/nyletravel', icon: '◎' },
  { name: 'LinkedIn', url: 'https://linkedin.com/company/nyletravel', icon: 'in' },
  { name: 'YouTube', url: 'https://youtube.com/nyletravel', icon: '▶' },
  { name: 'TripAdvisor', url: 'https://tripadvisor.com/nyletravel', icon: 'T' },
]
const awards = [
  { name: 'World Travel Awards', image: 'https://picsum.photos/seed/logo_pi6hmk9/200/200', year: '2023' },
  { name: 'Luxury Travel Guide', image: 'https://picsum.photos/seed/logo_wsbe0d/200/200', year: '2023' },
  { name: 'African Travel Awards', image: 'https://picsum.photos/seed/logo_mf6v16/200/200', year: '2023' },
]

async function subscribe() {
  loading.value = true
  message.value = ''

  try {
    const result = await api('/newsletter/subscribe', {
      method: 'POST',
      body: { email: email.value },
    })
    subscribed.value = true
    message.value = result.message || 'Successfully subscribed to newsletter!'
    email.value = ''
  } catch (error) {
    message.value = error?.data?.message || 'Failed to subscribe. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <footer class="relative overflow-hidden bg-gray-900 text-white">
    <section class="relative overflow-hidden border-b border-gray-800 py-20">
      <img
        src="https://picsum.photos/seed/wmkm5b/800/600"
        alt="Newsletter Background"
        class="absolute inset-0 h-full w-full object-cover"
      >
      <div class="absolute inset-0 bg-gradient-to-r from-primary-900/90 to-secondary-900/90" />
      <div class="relative mx-auto max-w-3xl px-4 text-center">
        <div class="mb-7 inline-flex rounded-2xl bg-white/10 p-4 backdrop-blur-sm">
          <svg class="h-8 w-8 text-white" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path d="M3 5h18v14H3V5Z" stroke="currentColor" stroke-width="1.7" />
            <path d="m4 6 8 7 8-7" stroke="currentColor" stroke-width="1.7" />
          </svg>
        </div>
        <h2 class="mb-4 font-serif text-4xl font-bold text-white md:text-5xl">
          Join Our Luxury Travel Community
        </h2>
        <p class="mb-10 text-lg text-gray-300 md:text-xl">
          Subscribe to receive exclusive offers, travel inspiration, and insider tips from our luxury travel experts.
        </p>

        <form v-if="!subscribed" class="mx-auto max-w-xl" @submit.prevent="subscribe">
          <div class="flex flex-col gap-4 sm:flex-row">
            <input
              v-model.trim="email"
              type="email"
              placeholder="Enter your email"
              required
              class="min-w-0 flex-1 rounded-xl border border-white/20 bg-white/10 px-6 py-4 text-white placeholder-gray-400 backdrop-blur-sm focus:outline-none focus:ring-2 focus:ring-white/50"
            >
            <button
              type="submit"
              :disabled="loading"
              class="inline-flex items-center justify-center rounded-xl bg-primary-600 px-7 py-4 text-sm font-semibold text-white transition-colors hover:bg-primary-700 disabled:cursor-wait disabled:opacity-60"
            >{{ loading ? 'Subscribing...' : 'Subscribe' }}</button>
          </div>
          <p class="mt-4 text-sm text-gray-400">
            We respect your privacy. Unsubscribe at any time.
          </p>
        </form>

        <div v-else class="mx-auto max-w-md rounded-2xl bg-white/10 p-8 backdrop-blur-sm">
          <svg class="mx-auto mb-4 h-16 w-16 text-green-400" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path d="M9 12.5 11 14.5 15.5 9.5M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          <h3 class="mb-2 text-2xl font-semibold text-white">Thank You for Subscribing!</h3>
          <p class="text-gray-300">
            You're now part of our exclusive travel community. Check your inbox for a special welcome offer!
          </p>
        </div>
        <p v-if="message && !subscribed" role="status" class="mt-3 text-sm text-red-200">{{ message }}</p>
        <div class="mt-10 flex flex-wrap items-center justify-center gap-8 text-sm text-gray-400">
          <span>✦ 10,000+ Subscribers</span>
          <span>✦ No Spam Guarantee</span>
          <span>✦ Exclusive Offers</span>
        </div>
      </div>
    </section>

    <div class="relative mx-auto max-w-7xl px-4 py-16">
      <div class="grid grid-cols-1 gap-12 lg:grid-cols-5">
        <div>
          <NuxtLink to="/" class="mb-6 inline-flex items-center gap-3">
            <span class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-secondary-600 font-serif text-xl font-bold text-white">N</span>
            <span class="font-serif text-2xl font-bold">Nyle<span class="text-primary-400">Travel</span></span>
          </NuxtLink>
          <p class="mb-6 text-sm leading-6 text-gray-400">
            Curating extraordinary African experiences for discerning travelers since 2010.
          </p>

          <div class="mb-6 space-y-3 text-sm text-gray-300">
            <div class="flex items-start gap-3">
              <span class="mt-0.5 text-primary-400" aria-hidden="true">⌖</span>
              <span>Peponi Road, Nairobi<br>Kenya</span>
            </div>
            <a href="tel:+254704521408" class="flex items-center gap-3 transition-colors hover:text-primary-400">
              <span class="text-primary-400" aria-hidden="true">☎</span>+254 704521408
            </a>
            <a href="mailto:info@nyletravel.com" class="flex items-center gap-3 transition-colors hover:text-primary-400">
              <span class="text-primary-400" aria-hidden="true">✉</span>info@nyletravel.com
            </a>
          </div>

          <div class="flex gap-3">
            <a
              v-for="social in socialLinks"
              :key="social.name"
              :href="social.url"
              target="_blank"
              rel="noopener noreferrer"
              :aria-label="social.name"
              class="flex h-10 w-10 items-center justify-center rounded-full bg-gray-800 text-sm font-bold text-gray-400 transition-colors hover:bg-primary-600 hover:text-white"
            >{{ social.icon }}</a>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-8 md:grid-cols-4 lg:col-span-3">
          <div v-for="column in [
            { title: t('footer.company'), links: companyLinks },
            { title: t('footer.support'), links: supportLinks },
            { title: t('footer.topDestinations'), links: destinationLinks },
            { title: t('footer.popularTours'), links: tourLinks },
          ]" :key="column.title">
            <h3 class="mb-4 text-sm font-semibold uppercase tracking-wider text-gray-400">{{ column.title }}</h3>
            <ul class="space-y-2">
              <li v-for="link in column.links" :key="link.href">
                <NuxtLink
                  :to="link.href"
                  class="text-sm text-gray-300 transition-colors hover:text-primary-400"
                >{{ link.direct ? link.label : t(link.label) }}</NuxtLink>
              </li>
            </ul>
          </div>
        </div>

        <div>
          <h3 class="mb-4 text-sm font-semibold uppercase tracking-wider text-gray-400">{{ t('footer.awards') }}</h3>
          <div class="space-y-4">
            <div v-for="award in awards" :key="award.name" class="flex items-center gap-3">
              <span class="flex h-12 w-12 items-center justify-center overflow-hidden rounded-lg bg-gray-800">
                <img :src="award.image" :alt="award.name" class="h-full w-full object-contain p-2">
              </span>
              <span>
                <span class="block text-sm font-medium text-white">{{ award.name }}</span>
                <span class="block text-xs text-gray-500">{{ award.year }}</span>
              </span>
            </div>
          </div>

          <div class="mt-6 border-t border-gray-800 pt-6">
            <h3 class="mb-4 text-sm font-semibold uppercase tracking-wider text-gray-400">{{ t('footer.securePayments') }}</h3>
            <div class="flex gap-2">
              <span v-for="payment in ['Visa', 'Mpesa', 'Amex', 'PayPal']" :key="payment" class="flex h-8 w-12 items-center justify-center rounded bg-gray-800 text-[10px] text-gray-400">
                {{ payment }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="mt-16 flex flex-col items-center justify-between gap-4 border-t border-gray-800 pt-8 md:flex-row">
        <p class="text-sm text-gray-500">
          © {{ new Date().getFullYear() }} Nyle Travel &amp; Tours. {{ t('footer.allRightsReserved') }}
        </p>
        <div class="flex flex-wrap gap-6">
          <NuxtLink v-for="link in [
            { label: 'footer.terms', href: '/terms' },
            { label: 'footer.privacy', href: '/privacy' },
            { label: 'footer.cookies', href: '/cookies' },
            { label: 'footer.sitemap', href: '/sitemap' },
          ]" :key="link.href" :to="link.href" class="text-sm text-gray-500 transition-colors hover:text-primary-400">
            {{ t(link.label) }}
          </NuxtLink>
        </div>
      </div>
    </div>
  </footer>
</template>
