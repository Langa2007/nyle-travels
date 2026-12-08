export function useTranslations() {
  const locale = useCookie('NEXT_LOCALE', { default: () => 'en', maxAge: 60 * 60 * 24 * 365 })
  const translationKey = computed(() => `translations-${locale.value}`)
  const { data } = useAsyncData(
    translationKey,
    () => $fetch(`/locales/${locale.value}/common.json`).catch(() => ({})),
    { watch: [locale] },
  )
  useHead({ htmlAttrs: { lang: computed(() => locale.value || 'en') } })
  onMounted(() => {
    if (locale.value !== 'en') return
    const browserLanguage = navigator.language.split('-')[0] || 'en'
    if (['de', 'fr', 'hi', 'it', 'zh'].includes(browserLanguage)) locale.value = browserLanguage
  })
  function t(path, fallback = path.split('.').at(-1)) {
    const value = path.split('.').reduce((entry, key) => entry?.[key], data.value)
    return typeof value === 'string' ? value : fallback
  }
  return { locale, t }
}
