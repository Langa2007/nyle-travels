export default defineNuxtPlugin(() => {
  if ('serviceWorker' in navigator) {
    window.addEventListener('load', () => {
      void navigator.serviceWorker.register('/sw.js').catch((error) => {
        console.warn('PWA service worker registration failed.', error)
      })
    }, { once: true })
  }
})
