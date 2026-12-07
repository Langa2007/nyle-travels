import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2026-12-07',
  devtools: { enabled: false },
  devServer: {
    port: Number(process.env.NUXT_PORT || process.env.PORT || 3001),
  },
  css: ['~/assets/css/main.css'],
  vite: {
    plugins: [tailwindcss()],
  },
  runtimeConfig: {
    goApiBase: '',
    public: {
      apiBase: '/api/proxy',
    },
  },
})
