const goApiBase = process.env.NUXT_GO_API_BASE
  || (process.env.NODE_ENV === 'production' ? 'https://nyle-travels.onrender.com/api' : '')

export default defineNuxtConfig({
  compatibilityDate: '2026-12-07',
  srcDir: 'app/',
  devtools: { enabled: false },
  postcss: {
    plugins: {
      tailwindcss: {},
      autoprefixer: {},
    },
  },
  css: [
    '~/assets/css/original-globals.css',
    '~/assets/css/main.css',
    '~/assets/css/components.css',
  ],
  runtimeConfig: {
    goApiBase,
    public: {
      googleClientId: '',
    },
  },
  app: {
    head: {
      title: 'Nyle Travel & Tours - Luxury African Safaris',
      meta: [
        { name: 'description', content: 'Experience the ultimate luxury African safari with Nyle Travel. Exclusive tours, premium accommodations, and personalized service.' },
        { name: 'theme-color', content: '#0ea5e9' },
      ],
      link: [
        { rel: 'icon', href: '/images/logo.svg', type: 'image/svg+xml' },
        { rel: 'manifest', href: '/site.webmanifest' },
      ],
    },
  },
  nitro: {
    routeRules: {
      '/api/proxy/**': { cors: false },
    },
  },
})
