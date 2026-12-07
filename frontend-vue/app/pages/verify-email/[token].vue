<script setup>
const route = useRoute()
const api = useApi()
const message = ref('Verifying your email address…')
const failed = ref(false)
onMounted(async () => {
  try {
    const result = await api(`/auth/verify-email/${encodeURIComponent(String(route.params.token))}`)
    message.value = result.message || 'Your email address has been verified.'
  } catch (error) { failed.value = true; message.value = error?.data?.message || 'This verification link is invalid or expired.' }
})
</script>
<template><main class="auth-page"><section class="auth-card"><h1>Email verification</h1><p :class="failed ? 'error' : ''" role="status">{{ message }}</p><NuxtLink to="/login" class="button button-dark">Continue to sign in</NuxtLink></section></main></template>
