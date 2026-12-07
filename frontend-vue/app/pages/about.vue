<script setup>
const stats = [
  { label: 'Years of Experience', value: '14+' },
  { label: 'Happy Travelers', value: '50K+' },
  { label: 'Destinations', value: '12' },
  { label: 'Expert Guides', value: '200+' },
]

const values = [
  {
    title: 'Passion for Africa',
    description: 'We live and breathe the African wilderness, sharing its raw beauty with the world.',
  },
  {
    title: 'Excellence in Service',
    description: 'Every detail of your journey is curated to the highest standards of luxury.',
  },
  {
    title: 'Sustainable Tourism',
    description: 'We are committed to preserving the wildlife and empowering local communities.',
  },
  {
    title: 'Award Winning',
    description: 'Recognized globally for our commitment to luxury travel and safari excellence.',
  },
]

useSeoMeta({
  title: 'Our Story | Nyle Travel',
  description: 'Crafting extraordinary African journeys since 2010.',
})
</script>

<template>
  <main class="bg-white">
    <section class="relative flex min-h-[55vh] items-center justify-center overflow-hidden bg-gray-900 text-center text-white">
      <img src="https://picsum.photos/seed/nyle_about/1920/1080" alt="" class="absolute inset-0 h-full w-full object-cover opacity-60">
      <div class="absolute inset-0 bg-gradient-to-b from-gray-900/70 via-gray-900/50 to-gray-900/70" />
      <div class="relative z-10 px-4 py-24">
        <h1 class="mb-4 font-serif text-5xl font-bold md:text-7xl">Our Story</h1>
        <p class="text-lg text-gray-200 md:text-xl">Crafting extraordinary African journeys since 2010.</p>
      </div>
    </section>

    <section class="py-24">
      <div class="container mx-auto grid items-center gap-16 px-4 lg:grid-cols-2 lg:gap-20">
        <div class="space-y-8">
          <div class="inline-block rounded-full bg-primary-50 px-4 py-1.5 text-sm font-semibold uppercase tracking-wide text-primary-600">
            A Decade of Excellence
          </div>
          <h2 class="font-serif text-4xl leading-tight text-gray-900 md:text-5xl">
            Where Luxury Meets the <span class="text-primary-600">Untamed Wild</span>
          </h2>
          <p class="text-lg leading-relaxed text-gray-600">
            Founded in 2010 by a group of passionate naturalists and travel experts, Nyle Travel was born from a simple yet powerful vision: to provide discerning travelers with an unparalleled connection to Africa's majestic landscapes while ensuring the highest level of luxury and sophistication.
          </p>
          <p class="text-lg leading-relaxed text-gray-600">
            What started as a small specialist agency in Nairobi has grown into a premier luxury travel house, renowned for our deep local knowledge and our commitment to creating life-changing experiences that transcend the ordinary.
          </p>
          <div class="grid grid-cols-2 gap-8 pt-6">
            <div v-for="stat in stats" :key="stat.label">
              <div class="font-serif text-3xl text-primary-600">{{ stat.value }}</div>
              <div class="text-sm uppercase tracking-widest text-gray-500">{{ stat.label }}</div>
            </div>
          </div>
        </div>
        <div class="relative aspect-square overflow-hidden rounded-[40px] shadow-2xl">
          <img src="https://picsum.photos/seed/nyle_heritage/800/800" alt="Nyle Heritage" class="absolute inset-0 h-full w-full object-cover">
          <div class="absolute inset-0 bg-gradient-to-tr from-primary-500/10 to-transparent" />
        </div>
      </div>
    </section>

    <section class="bg-gray-50 py-24">
      <div class="container mx-auto px-4">
        <div class="mx-auto mb-16 max-w-3xl space-y-4 text-center">
          <h2 class="font-serif text-3xl text-gray-900 md:text-5xl">Our Core Values</h2>
          <p class="text-lg text-gray-600">
            These principles guide every itinerary we craft and every partnership we form.
          </p>
        </div>
        <div class="grid gap-10 md:grid-cols-2 lg:grid-cols-4">
          <article v-for="value in values" :key="value.title" class="group rounded-3xl border border-gray-100 bg-white p-8 shadow-sm transition-all duration-500 hover:shadow-xl">
            <div class="mb-6 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary-50 text-2xl text-primary-600 transition-all duration-500 group-hover:bg-primary-600 group-hover:text-white" aria-hidden="true">✦</div>
            <h3 class="mb-4 font-serif text-xl text-gray-900">{{ value.title }}</h3>
            <p class="text-sm leading-relaxed text-gray-600">{{ value.description }}</p>
          </article>
        </div>
      </div>
    </section>

    <section class="overflow-hidden py-24">
      <div class="container mx-auto px-4">
        <div class="relative overflow-hidden rounded-[50px] bg-gray-900 px-8 py-20 text-center md:p-20 md:text-left">
          <div class="absolute right-0 top-0 hidden h-full w-1/2 opacity-20 lg:block">
            <img src="https://picsum.photos/seed/safari_pattern/400/800" alt="Pattern" class="h-full w-full object-cover grayscale">
          </div>
          <div class="relative z-10 lg:max-w-xl">
            <h2 class="mb-8 font-serif text-3xl leading-tight text-white md:text-5xl">
              Our Commitment to <span class="text-primary-400">Africa</span>
            </h2>
            <p class="mb-10 text-lg leading-relaxed text-gray-300">
              At Nyle Travel, we believe that luxury and conservation must go hand in hand. Every booking contributes to community development projects and wildlife preservation initiatives across East Africa.
            </p>
            <ul class="mb-10 space-y-4 text-white/90">
              <li class="flex items-center"><span class="mr-3 text-primary-400" aria-hidden="true">✓</span>Carbon-neutral safari operations</li>
              <li class="flex items-center"><span class="mr-3 text-primary-400" aria-hidden="true">✓</span>Support for local Maasai and Samburu schools</li>
              <li class="flex items-center"><span class="mr-3 text-primary-400" aria-hidden="true">✓</span>Anti-poaching unit sponsorships</li>
            </ul>
            <div class="flex justify-center md:justify-start">
              <NuxtLink to="/sustainability" class="rounded-2xl bg-primary-500 px-8 py-4 font-semibold text-white shadow-lg transition-colors hover:bg-primary-600">
                Learn More About Sustainability
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>
    </section>
  </main>
</template>
