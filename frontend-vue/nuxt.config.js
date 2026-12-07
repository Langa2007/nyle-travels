export default defineNuxtConfig({
  compatibilityDate: '2026-12-07',
  srcDir: 'app/',
  devtools: { enabled: false },
  css: ['~/assets/css/main.css', '~/assets/css/components.css'],
  runtimeConfig: {
    goApiBase: '',
    public: {
      googleClientId: '',
    },
  },
  app: {
    head: {
      title: 'Nyle Travel & Tours',
      meta: [
        { name: 'description', content: 'Thoughtfully curated journeys and unforgettable African experiences.' },
        { name: 'theme-color', content: '#173b30' },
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
